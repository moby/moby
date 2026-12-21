package aws

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	internalcontext "github.com/aws/aws-sdk-go-v2/internal/context"
	"github.com/aws/aws-sdk-go-v2/internal/credentials/nonrecoverable"
	sdkrand "github.com/aws/aws-sdk-go-v2/internal/rand"
	"github.com/aws/aws-sdk-go-v2/internal/sdk"
	"github.com/aws/aws-sdk-go-v2/internal/sync/singleflight"
	"github.com/aws/smithy-go/logging"
	"github.com/aws/smithy-go/middleware"
)

// CredentialsCacheOptions are the options
type CredentialsCacheOptions struct {

	// ExpiryWindow will allow the credentials to trigger refreshing prior to
	// the credentials actually expiring. This is beneficial so race conditions
	// with expiring credentials do not cause request to fail unexpectedly
	// due to ExpiredTokenException exceptions.
	//
	// An ExpiryWindow of 10s would cause calls to IsExpired() to return true
	// 10 seconds before the credentials are actually expired. This can cause an
	// increased number of requests to refresh the credentials to occur.
	//
	// If ExpiryWindow is 0 or less it will be ignored.
	ExpiryWindow time.Duration

	// ExpiryWindowJitterFrac provides a mechanism for randomizing the
	// expiration of credentials within the configured ExpiryWindow by a random
	// percentage. Valid values are between 0.0 and 1.0.
	//
	// As an example if ExpiryWindow is 60 seconds and ExpiryWindowJitterFrac
	// is 0.5 then credentials will be set to expire between 30 to 60 seconds
	// prior to their actual expiration time.
	//
	// If ExpiryWindow is 0 or less then ExpiryWindowJitterFrac is ignored.
	// If ExpiryWindowJitterFrac is 0 then no randomization will be applied to the window.
	// If ExpiryWindowJitterFrac < 0 the value will be treated as 0.
	// If ExpiryWindowJitterFrac > 1 the value will be treated as 1.
	ExpiryWindowJitterFrac float64
}

// CredentialsCache provides caching and concurrency safe credentials retrieval
// via the provider's retrieve method.
//
// CredentialsCache will look for optional interfaces on the Provider to adjust
// how the credential cache handles credentials caching.
//
//   - HandleFailRefreshCredentialsCacheStrategy - Allows provider to handle
//     credential refresh failures. This could return an updated Credentials
//     value, or attempt another means of retrieving credentials.
//
//   - AdjustExpiresByCredentialsCacheStrategy - Allows provider to adjust how
//     credentials Expires is modified. This could modify how the Credentials
//     Expires is adjusted based on the CredentialsCache ExpiryWindow option.
//     Such as providing a floor not to reduce the Expires below.
type CredentialsCache struct {
	provider  CredentialsProvider
	refresher refresher
}

// refresher is the refresh strategy NewCredentialsCache picks for the provider.
type refresher interface {
	retrieve(ctx context.Context) (Credentials, error)
	invalidate()
	invalidateCredentials(rejected Credentials)
}

// lifecycleRefresher refreshes providers that use the credential refresh lifecycle with advisory and mandatory windows, a refresh backoff, and a cached non-recoverable error.
type lifecycleRefresher struct {
	provider CredentialsProvider
	options  CredentialsCacheOptions
	creds    atomic.Pointer[cacheEntry]
	sf       singleflight.Group

	// mu serializes the credential-state mutations - the store/backoff decision in the tail of
	// singleRetrieve and the whole of invalidate/invalidateCredentials - so an Invalidate cannot
	// interleave with a refresh. It also guards invalidatedAccessKeyIDs, the set of access key IDs a
	// service rejected: a refresh that returns one of these is a failed refresh, never a success, and
	// the set is cleared on a successful refresh. Hot-path reads (retrieve, and the pre-retrieve
	// checks in singleRetrieve) use the atomic creds pointer without taking this lock.
	mu                      sync.Mutex
	invalidatedAccessKeyIDs map[string]struct{}
}

type cacheEntry struct {
	creds                Credentials
	advisoryWindow       time.Duration
	nextRefreshAllowedAt time.Time

	// obtainedWithoutExpiration records whether the credential source returned these credentials
	// without an expiration. It reflects what the source returned, is set on every successful fetch and
	// refresh, and invalidation never changes it. A refresh response without an expiration is a failed
	// refresh only when the cached credentials were obtained with an expiration, so this is decided from
	// obtainedWithoutExpiration rather than the expiration invalidation may have set.
	obtainedWithoutExpiration bool

	err          error
	errExpiresAt time.Time
}

// legacyRefresher keeps the existing caching behavior, including the provider's cache strategy hooks, for providers that do not use the credential refresh lifecycle, like process and custom providers.
type legacyRefresher struct {
	provider CredentialsProvider
	options  CredentialsCacheOptions
	creds    atomic.Value
	sf       singleflight.Group
}

// NewCredentialsCache returns a CredentialsCache that wraps provider. Provider
// is expected to not be nil. A variadic list of one or more functions can be
// provided to modify the CredentialsCache configuration. This allows for
// configuration of credential expiry window and jitter.
func NewCredentialsCache(provider CredentialsProvider, optFns ...func(options *CredentialsCacheOptions)) *CredentialsCache {
	options := CredentialsCacheOptions{}

	for _, fn := range optFns {
		fn(&options)
	}

	if options.ExpiryWindow < 0 {
		options.ExpiryWindow = 0
	}

	if options.ExpiryWindowJitterFrac < 0 {
		options.ExpiryWindowJitterFrac = 0
	} else if options.ExpiryWindowJitterFrac > 1 {
		options.ExpiryWindowJitterFrac = 1
	}

	var r refresher = &legacyRefresher{provider: provider, options: options}
	if usesRefreshLifecycle(provider) {
		r = &lifecycleRefresher{provider: provider, options: options}
	}
	return &CredentialsCache{
		provider:  provider,
		refresher: r,
	}
}

// Retrieve returns the credentials. If the credentials have already been
// retrieved, and not expired the cached credentials will be returned. If the
// credentials have not been retrieved yet, or expired the provider's Retrieve
// method will be called.
//
// Returns and error if the provider's retrieve method returns an error.
func (p *CredentialsCache) Retrieve(ctx context.Context) (Credentials, error) {
	return p.refresher.retrieve(ctx)
}

// retrieve returns the cached credentials until they expire, then refreshes them once for all waiting callers.
func (p *legacyRefresher) retrieve(ctx context.Context) (Credentials, error) {
	if creds, ok := p.getCreds(); ok && !creds.Expired() {
		return creds, nil
	}

	resCh := p.sf.DoChan("", func() (interface{}, error) {
		return p.singleRetrieve(&suppressedContext{ctx})
	})
	select {
	case res := <-resCh:
		return res.Val.(Credentials), res.Err
	case <-ctx.Done():
		return Credentials{}, &RequestCanceledError{Err: ctx.Err()}
	}
}

// singleRetrieve asks the provider for new credentials, applies the provider's cache strategy hooks, and caches the result.
func (p *legacyRefresher) singleRetrieve(ctx context.Context) (interface{}, error) {
	currCreds, ok := p.getCreds()
	if ok && !currCreds.Expired() {
		return currCreds, nil
	}

	newCreds, err := p.provider.Retrieve(ctx)
	if err != nil {
		handleFailToRefresh := defaultHandleFailToRefresh
		if cs, ok := p.provider.(HandleFailRefreshCredentialsCacheStrategy); ok {
			handleFailToRefresh = cs.HandleFailToRefresh
		}
		newCreds, err = handleFailToRefresh(ctx, currCreds, err)
		if err != nil {
			return Credentials{}, fmt.Errorf("failed to refresh cached credentials, %w", err)
		}
	}

	if newCreds.CanExpire && p.options.ExpiryWindow > 0 {
		adjustExpiresBy := defaultAdjustExpiresBy
		if cs, ok := p.provider.(AdjustExpiresByCredentialsCacheStrategy); ok {
			adjustExpiresBy = cs.AdjustExpiresBy
		}

		randFloat64, err := sdkrand.CryptoRandFloat64()
		if err != nil {
			return Credentials{}, fmt.Errorf("failed to get random provider, %w", err)
		}

		var jitter time.Duration
		if p.options.ExpiryWindowJitterFrac > 0 {
			jitter = time.Duration(randFloat64 *
				p.options.ExpiryWindowJitterFrac * float64(p.options.ExpiryWindow))
		}

		newCreds, err = adjustExpiresBy(newCreds, -(p.options.ExpiryWindow - jitter))
		if err != nil {
			return Credentials{}, fmt.Errorf("failed to adjust credentials expires, %w", err)
		}
	}

	p.creds.Store(&newCreds)
	return newCreds, nil
}

// getCreds returns the currently stored credentials and true. Returning false
// if no credentials were stored.
func (p *legacyRefresher) getCreds() (Credentials, bool) {
	v := p.creds.Load()
	if v == nil {
		return Credentials{}, false
	}

	c := v.(*Credentials)
	if c == nil || !c.HasKeys() {
		return Credentials{}, false
	}

	return *c, true
}

// invalidate drops the cached credentials so the next retrieve calls the provider.
func (p *legacyRefresher) invalidate() {
	p.creds.Store((*Credentials)(nil))
}

// invalidateCredentials is a no-op for providers outside the refresh lifecycle.
func (p *legacyRefresher) invalidateCredentials(Credentials) {}

// ProviderSources returns a list of where the underlying credential provider
// has been sourced, if available. Returns empty if the provider doesn't implement
// the interface
func (p *CredentialsCache) ProviderSources() []CredentialSource {
	asSource, ok := p.provider.(CredentialProviderSource)
	if !ok {
		return []CredentialSource{}
	}
	return asSource.ProviderSources()
}

// Invalidate will invalidate the cached credentials. The next call to Retrieve
// will cause the provider's Retrieve method to be called.
func (p *CredentialsCache) Invalidate() {
	p.refresher.invalidate()
}

// InvalidateCredentials marks the cached credentials for refresh if they're the ones a service rejected, keeping them and any backoff in place.
func (p *CredentialsCache) InvalidateCredentials(rejected Credentials) {
	p.refresher.invalidateCredentials(rejected)
}

// IsCredentialsProvider returns whether credential provider wrapped by CredentialsCache
// matches the target provider type.
func (p *CredentialsCache) IsCredentialsProvider(target CredentialsProvider) bool {
	return IsCredentialsProvider(p.provider, target)
}

// HandleFailRefreshCredentialsCacheStrategy is an interface for
// CredentialsCache to allow CredentialsProvider  how failed to refresh
// credentials is handled.
type HandleFailRefreshCredentialsCacheStrategy interface {
	// Given the previously cached Credentials, if any, and refresh error, may
	// returns new or modified set of Credentials, or error.
	//
	// Credential caches may use default implementation if nil.
	HandleFailToRefresh(context.Context, Credentials, error) (Credentials, error)
}

// defaultHandleFailToRefresh returns the passed in error.
func defaultHandleFailToRefresh(ctx context.Context, _ Credentials, err error) (Credentials, error) {
	return Credentials{}, err
}

// AdjustExpiresByCredentialsCacheStrategy is an interface for CredentialCache
// to allow CredentialsProvider to intercept adjustments to Credentials expiry
// based on expectations and use cases of CredentialsProvider.
//
// Credential caches may use default implementation if nil.
type AdjustExpiresByCredentialsCacheStrategy interface {
	// Given a Credentials as input, applying any mutations and
	// returning the potentially updated Credentials, or error.
	AdjustExpiresBy(Credentials, time.Duration) (Credentials, error)
}

// defaultAdjustExpiresBy adds the duration to the passed in credentials Expires,
// and returns the updated credentials value. If Credentials value's CanExpire
// is false, the passed in credentials are returned unchanged.
func defaultAdjustExpiresBy(creds Credentials, dur time.Duration) (Credentials, error) {
	if !creds.CanExpire {
		return creds, nil
	}

	creds.Expires = creds.Expires.Add(dur)
	return creds, nil
}

// refreshLifecycleProvider is implemented by credential providers that obtain credentials from a source
// the credential refresh lifecycle applies to (such as IMDS, the container endpoint, STS, SSO, and Login).
// The provider declares this itself, since it is the only thing that knows its source; eligibility is not
// inferred from the user-agent breadcrumbs returned by ProviderSources.
type refreshLifecycleProvider interface {
	UsesRefreshLifecycle() bool
}

// usesRefreshLifecycle reports whether provider opts into the credential refresh lifecycle.
func usesRefreshLifecycle(provider CredentialsProvider) bool {
	p, ok := provider.(refreshLifecycleProvider)
	return ok && p.UsesRefreshLifecycle()
}

// Refresh timing values for the credentials cache.
const (
	// The refresh backoff after a failed refresh is a jittered duration in
	// [refreshBackoffFloor, max(refreshBackoffUpperFloor, min(remaining/2, refreshBackoffCeiling))],
	// where remaining is the cached credentials' remaining lifetime.
	refreshBackoffFloor      = 60 * time.Second
	refreshBackoffUpperFloor = 90 * time.Second
	refreshBackoffCeiling    = 600 * time.Second

	nonRecoverableErrTTLMin = 1 * time.Second
	nonRecoverableErrTTLMax = 5 * time.Second

	mandatoryRefreshWindow = time.Minute

	shortLifetimeMax  = 20 * time.Minute
	mediumLifetimeMax = 90 * time.Minute

	shortAdvisoryWindow  = 5 * time.Minute
	mediumAdvisoryWindow = 15 * time.Minute
	longAdvisoryWindow   = 60 * time.Minute
)

// retrieve picks an initial, advisory, or mandatory refresh based on where the cached credentials are in their lifetime.
func (p *lifecycleRefresher) retrieve(ctx context.Context) (Credentials, error) {
	now := sdk.NowTime()

	currCreds := p.creds.Load()
	if currCreds == nil || !currCreds.creds.HasKeys() {
		return p.waitForRetrieve(ctx)
	}
	if !currCreds.refreshNeeded(now) {
		return currCreds.creds, nil
	}
	if currCreds.rateLimited(now) {
		return currCreds.creds, nil
	}

	if !currCreds.mandatoryRefreshNeeded(now) {
		return p.advisoryRefresh(ctx, currCreds)
	}
	return p.waitForRetrieve(ctx)
}

// advisoryRefresh starts a singleRetrieve if none is in flight and waits for it; callers that find one in flight get the cached credentials right away.
func (p *lifecycleRefresher) advisoryRefresh(ctx context.Context, currCreds *cacheEntry) (Credentials, error) {
	ch, started := p.sf.TryDoChan("", func() (interface{}, error) {
		return p.singleRetrieve(&suppressedContext{ctx})
	})
	if !started {
		return currCreds.creds, nil
	}
	return waitForResult(ctx, ch, currCreds)
}

// waitForRetrieve starts a singleRetrieve, or joins the one in flight, and waits for it; used for the initial and mandatory refresh.
func (p *lifecycleRefresher) waitForRetrieve(ctx context.Context) (Credentials, error) {
	ch := p.sf.DoChan("", func() (interface{}, error) {
		return p.singleRetrieve(&suppressedContext{ctx})
	})
	return waitForResult(ctx, ch, nil)
}

// waitForResult returns the refresh result; if ctx ends first it returns the fallback credentials, or a RequestCanceledError when there are none.
func waitForResult(ctx context.Context, ch <-chan singleflight.Result, fallback *cacheEntry) (Credentials, error) {
	select {
	case res := <-ch:
		if res.Err != nil {
			return Credentials{}, res.Err
		}
		return res.Val.(Credentials), nil
	case <-ctx.Done():
		if fallback != nil {
			return fallback.creds, nil
		}
		return Credentials{}, &RequestCanceledError{Err: ctx.Err()}
	}
}

// singleRetrieve asks the provider for new credentials and caches the result. If the provider fails, it keeps
// the old credentials and waits before trying again, or raises the error right away if retrying won't help.
func (p *lifecycleRefresher) singleRetrieve(ctx context.Context) (Credentials, error) {
	now := sdk.NowTime()
	currCreds := p.creds.Load()
	hasCreds := currCreds != nil && currCreds.creds.HasKeys()
	if hasCreds && !currCreds.refreshNeeded(now) {
		return currCreds.creds, nil
	}
	if err := currCreds.nonRecoverableErr(now); err != nil {
		return Credentials{}, err
	}
	if hasCreds && currCreds.rateLimited(now) {
		return currCreds.creds, nil
	}

	if hasCreds {
		ctx = internalcontext.SetStaleAccessKeyID(ctx, currCreds.creds.AccessKeyID)
	}
	newCreds, err := p.provider.Retrieve(ctx)
	now = sdk.NowTime()

	// The store decision runs under the lock, serialized with Invalidate, and re-reads the cached
	// entry and rejected-key set so it accounts for any invalidation that landed during the retrieve.
	p.mu.Lock()
	defer p.mu.Unlock()
	currCreds = p.creds.Load()
	hasCreds = currCreds != nil && currCreds.creds.HasKeys()

	if err != nil {
		var nr *nonrecoverable.Failure
		if errors.As(err, &nr) {
			p.creds.Store(currCreds.withErr(err, now.Add(jitter(nonRecoverableErrTTLMin, nonRecoverableErrTTLMax))))
			return Credentials{}, err
		}
		var rwv *nonrecoverable.RecoverableWhileValid
		if errors.As(err, &rwv) {
			// Recoverable while the cached credentials are still valid: keep serving them under a
			// backoff. Once none remain (missing or expired), it becomes a non-recoverable error that
			// is raised and cached briefly.
			if hasCreds && (!currCreds.creds.CanExpire || currCreds.creds.Expires.After(now)) {
				return p.failedRefresh(ctx, currCreds, now, err)
			}
			nrErr := &nonrecoverable.Failure{Err: rwv.Err, ActionableMessage: rwv.ActionableMessage}
			p.creds.Store(currCreds.withErr(nrErr, now.Add(jitter(nonRecoverableErrTTLMin, nonRecoverableErrTTLMax))))
			return Credentials{}, nrErr
		}
		return p.failedRefresh(ctx, currCreds, now, err)
	}

	// A refresh that returns an access key a service rejected is a failed refresh, never a success.
	if _, rejected := p.invalidatedAccessKeyIDs[newCreds.AccessKeyID]; rejected {
		return p.failedRefresh(ctx, currCreds, now,
			errors.New("credential source returned the rejected access key"))
	}

	// On a refresh of existing credentials, a result that is already expired, or that lacks an
	// expiration the cached credentials were obtained with, is a failed refresh. On the initial fetch
	// there are no credentials to fall back on, so even already-expired credentials are cached and
	// returned.
	if hasCreds {
		if newCreds.CanExpire && !newCreds.Expires.After(now) {
			return p.failedRefresh(ctx, currCreds, now,
				errors.New("credential source returned already-expired credentials"))
		}
		// Decided from what the source originally returned (obtainedWithoutExpiration), not from the
		// expiration invalidation may have set, so credentials obtained without an expiration can still
		// be replaced by another response without one.
		if !currCreds.obtainedWithoutExpiration && !newCreds.CanExpire {
			return p.failedRefresh(ctx, currCreds, now,
				errors.New("credential source returned credentials without an expiration"))
		}
	}

	// Successful refresh: clear any recorded rejections and cache the new credentials.
	p.invalidatedAccessKeyIDs = nil
	p.creds.Store(&cacheEntry{
		creds:                     newCreds,
		advisoryWindow:            p.advisoryWindowFor(now, newCreds),
		obtainedWithoutExpiration: !newCreds.CanExpire,
	})
	return newCreds, nil
}

// failedRefresh keeps the cached credentials and sets the refresh backoff, returning those credentials.
// With no credentials cached it returns the error so the next call tries the source again right away.
// The caller must hold p.mu.
func (p *lifecycleRefresher) failedRefresh(ctx context.Context, currCreds *cacheEntry, now time.Time, err error) (Credentials, error) {
	if currCreds == nil || !currCreds.creds.HasKeys() {
		return Credentials{}, fmt.Errorf("failed to refresh cached credentials, %w", err)
	}

	next := *currCreds
	// If the cached credentials were themselves rejected, treat them as having no remaining lifetime
	// so the backoff is the 60-90s band for expired credentials.
	if _, rejected := p.invalidatedAccessKeyIDs[currCreds.creds.AccessKeyID]; rejected {
		next.creds.CanExpire = true
		next.creds.Expires = now
	}
	backoff := refreshBackoff(next.creds, now)
	next.nextRefreshAllowedAt = now.Add(backoff)
	p.creds.Store(&next)
	logFailedRefresh(ctx, err, backoff)
	return currCreds.creds, nil
}

// invalidate drops the cached credentials, any cached error, and any recorded rejections.
func (p *lifecycleRefresher) invalidate() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.creds.Store(nil)
	p.invalidatedAccessKeyIDs = nil
}

// invalidateCredentials handles a service rejecting the cached credentials. It records the rejected
// access key ID so a refresh that returns it again is treated as a failed refresh, marks the cached
// credentials expired so the next retrieve runs a mandatory refresh - including credentials obtained
// without an expiration - and shortens an active long backoff so the retry is not delayed beyond the
// 60-90s band for expired credentials.
func (p *lifecycleRefresher) invalidateCredentials(rejected Credentials) {
	p.mu.Lock()
	defer p.mu.Unlock()

	v := p.creds.Load()
	if v == nil || !v.creds.HasKeys() || v.creds.AccessKeyID != rejected.AccessKeyID {
		return
	}
	if p.invalidatedAccessKeyIDs == nil {
		p.invalidatedAccessKeyIDs = make(map[string]struct{})
	}
	p.invalidatedAccessKeyIDs[rejected.AccessKeyID] = struct{}{}

	now := sdk.NowTime()
	next := v.withInvalidatedExpiration(now)
	if !v.nextRefreshAllowedAt.IsZero() && v.nextRefreshAllowedAt.Sub(now) > refreshBackoffUpperFloor {
		next = next.withBackoff(now.Add(refreshBackoff(next.creds, now)))
	}
	p.creds.Store(next)
}

// logFailedRefresh logs a warning that a refresh failed and the cached credentials will be used until the backoff ends.
func logFailedRefresh(ctx context.Context, err error, backoff time.Duration) {
	logger := middleware.GetLogger(ctx)
	logger.Logf(logging.Warn,
		"Credential refresh failed: %v. The SDK will continue using cached credentials. "+
			"A refresh of these credentials will be attempted again after %d seconds.",
		err, int(backoff/time.Second))
}

// mandatoryWindow returns 1 minute, or the advisory window if that's shorter.
func (e *cacheEntry) mandatoryWindow() time.Duration {
	return min(mandatoryRefreshWindow, e.advisoryWindow)
}

func (e *cacheEntry) refreshNeeded(now time.Time) bool {
	if !e.creds.CanExpire {
		return false
	}
	return !now.Before(e.creds.Expires.Add(-e.advisoryWindow))
}

func (e *cacheEntry) mandatoryRefreshNeeded(now time.Time) bool {
	if !e.creds.CanExpire {
		return false
	}
	return !now.Before(e.creds.Expires.Add(-e.mandatoryWindow()))
}

func (e *cacheEntry) rateLimited(now time.Time) bool {
	return !e.nextRefreshAllowedAt.IsZero() && now.Before(e.nextRefreshAllowedAt)
}

// withBackoff returns a copy of the cached credentials with the backoff set to until.
func (e *cacheEntry) withBackoff(until time.Time) *cacheEntry {
	next := *e
	next.nextRefreshAllowedAt = until
	return &next
}

// withInvalidatedExpiration returns a copy of the cached credentials marked expired as of t, so the
// next retrieve runs a mandatory refresh. It sets CanExpire too, so credentials obtained without an
// expiration also follow the mandatory refresh path once invalidated. obtainedWithoutExpiration is
// left unchanged, so the refresh-result checks still reflect what the source returned.
func (e *cacheEntry) withInvalidatedExpiration(t time.Time) *cacheEntry {
	next := *e
	next.creds.CanExpire = true
	next.creds.Expires = t
	return &next
}

// withErr returns a copy of the cache entry with err cached until the given time.
func (e *cacheEntry) withErr(err error, until time.Time) *cacheEntry {
	var next cacheEntry
	if e != nil {
		next = *e
	}
	next.err = err
	next.errExpiresAt = until
	return &next
}

// nonRecoverableErr returns the cached non-recoverable error, or nil if none is cached or it has expired.
func (e *cacheEntry) nonRecoverableErr(now time.Time) error {
	if e == nil || e.err == nil || now.After(e.errExpiresAt) {
		return nil
	}
	return e.err
}

// advisoryWindowFor returns the customer's ExpiryWindow if set, otherwise a window based on how long the credentials last.
func (p *lifecycleRefresher) advisoryWindowFor(now time.Time, creds Credentials) time.Duration {
	if p.options.ExpiryWindow > 0 {
		return p.jitteredConfiguredWindow()
	}
	if !creds.CanExpire {
		return 0
	}
	switch lifetime := creds.Expires.Sub(now); {
	case lifetime <= shortLifetimeMax:
		return shortAdvisoryWindow
	case lifetime < mediumLifetimeMax:
		return mediumAdvisoryWindow
	default:
		return longAdvisoryWindow
	}
}

// jitteredConfiguredWindow returns ExpiryWindow shortened by a random amount, up to ExpiryWindowJitterFrac of it.
func (p *lifecycleRefresher) jitteredConfiguredWindow() time.Duration {
	window := p.options.ExpiryWindow
	if p.options.ExpiryWindowJitterFrac <= 0 {
		return window
	}
	frac := p.options.ExpiryWindowJitterFrac
	if frac > 1 {
		frac = 1
	}
	r, err := sdkrand.CryptoRandFloat64()
	if err != nil {
		return window
	}
	return window - time.Duration(r*frac*float64(window))
}

// jitter returns a uniformly random duration in [lo, hi), falling back to lo on a read failure.
func jitter(lo, hi time.Duration) time.Duration {
	r, err := sdkrand.CryptoRandFloat64()
	if err != nil {
		return lo
	}
	return lo + time.Duration(r*float64(hi-lo))
}

// refreshBackoff returns the jittered wait after a failed refresh, scaling with the cached
// credentials' remaining lifetime: uniform(60s, max(90s, min(remaining/2, 600s))).
// Credentials with no remaining lifetime (expired, or no expiration) use the 60-90s band.
func refreshBackoff(creds Credentials, now time.Time) time.Duration {
	var remaining time.Duration
	if creds.CanExpire {
		if r := creds.Expires.Sub(now); r > 0 {
			remaining = r
		}
	}
	upper := max(refreshBackoffUpperFloor, min(remaining/2, refreshBackoffCeiling))
	return jitter(refreshBackoffFloor, upper)
}
