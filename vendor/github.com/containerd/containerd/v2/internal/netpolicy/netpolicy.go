/*
   Copyright The containerd Authors.

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/

package netpolicy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/containerd/callscreen"
	"github.com/containerd/errdefs"
	"github.com/containerd/log"
)

const defaultDialTimeout = 30 * time.Second

func defaultDialer(timeout time.Duration) *net.Dialer {
	return &net.Dialer{
		Timeout:       timeout,
		KeepAlive:     30 * time.Second,
		FallbackDelay: 300 * time.Millisecond,
	}
}

// EnforceBool reports whether destination policy enforcement is enabled.
// A nil pointer defaults to true.
func EnforceBool(p *bool) bool {
	return p == nil || *p
}

// Mode controls destination IP address and scheme policy screening for
// internal containerd callers (CRI, transfer service, and ctr).
type Mode int

const (
	// ModeDisabled disables destination policy screening. This is the zero
	// value.
	ModeDisabled Mode = iota

	// ModeEnforce enforces destination policy and rejects disallowed requests.
	ModeEnforce

	// ModeReportOnly logs policy denials at warning level and allows requests
	// to proceed.
	ModeReportOnly
)

// ModeForEnforce returns ModeEnforce when enforce is true and ModeReportOnly
// when enforce is false.
func ModeForEnforce(enforce bool) Mode {
	if enforce {
		return ModeEnforce
	}
	return ModeReportOnly
}

type modeContextKey struct{}

// WithMode returns a copy of ctx carrying the destination policy mode.
func WithMode(ctx context.Context, mode Mode) context.Context {
	return context.WithValue(ctx, modeContextKey{}, mode)
}

// ModeFromContext returns the destination policy mode stored in ctx, or
// ModeDisabled if ctx is nil or does not carry a mode.
func ModeFromContext(ctx context.Context) Mode {
	if ctx == nil {
		return ModeDisabled
	}
	mode, ok := ctx.Value(modeContextKey{}).(Mode)
	if !ok {
		return ModeDisabled
	}
	return mode
}

// ExportKey is the plugin.Meta.Exports key used by daemon plugins to publish
// their configured destination policy mode.
const ExportKey = "destination_policy"

// String returns the string representation of m for plugin metadata exports.
func (m Mode) String() string {
	switch m {
	case ModeEnforce:
		return "enforce"
	case ModeReportOnly:
		return "report-only"
	default:
		return "disabled"
	}
}

// ParseMode parses a destination policy mode string from plugin metadata
// exports. Unrecognized values return ModeDisabled.
func ParseMode(s string) Mode {
	switch s {
	case "enforce":
		return ModeEnforce
	case "report-only":
		return ModeReportOnly
	default:
		return ModeDisabled
	}
}

// FormatTargetURL returns the base URL for scheme and host, bracketing bare
// IPv6 addresses and percent-encoding IPv6 zone identifiers. When host is
// empty, it returns scheme + "://".
func FormatTargetURL(scheme, host string) string {
	if addr, err := netip.ParseAddr(host); err == nil && addr.Is6() {
		host = "[" + host + "]"
	}
	if host == "" {
		return scheme + "://"
	}
	return (&url.URL{Scheme: scheme, Host: host}).String()
}

type policyKey struct {
	target      string
	dialTimeout time.Duration
}

// Screener caches callscreen policies per target and dial timeout.
type Screener struct {
	mu       sync.Mutex
	enforce  bool
	policies map[policyKey]*callscreen.Policy
}

// NewScreener returns a Screener configured with the given enforcement mode.
func NewScreener(enforce bool) *Screener {
	return &Screener{
		enforce:  enforce,
		policies: make(map[policyKey]*callscreen.Policy),
	}
}

func (s *Screener) policy(scheme, host string, dialTimeout *time.Duration) (*callscreen.Policy, error) {
	target := FormatTargetURL(scheme, host)
	timeout := defaultDialTimeout
	if dialTimeout != nil {
		timeout = *dialTimeout
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	key := policyKey{
		target:      target,
		dialTimeout: timeout,
	}
	if p, ok := s.policies[key]; ok {
		return p, nil
	}

	opts := []callscreen.Option{
		callscreen.WithTarget(target),
		callscreen.WithDialer(defaultDialer(timeout)),
		callscreen.OnDenial(onDenial(s.enforce)),
	}
	if !s.enforce {
		opts = append(opts, callscreen.ReportOnly())
	}

	p, err := callscreen.New(opts...)
	if err != nil {
		return nil, err
	}
	s.policies[key] = p
	return p, nil
}

// ScreenedTransport holds a callscreen-wrapped HTTP transport. Multiple
// http.Client instances can share its underlying connection pool while applying
// independent client update hooks.
type ScreenedTransport struct {
	screened http.RoundTripper
}

// WrapTransport wraps tr once with the cached policy for scheme, host, and
// dialTimeout and returns a reusable ScreenedTransport.
func (s *Screener) WrapTransport(tr *http.Transport, scheme, host string, dialTimeout *time.Duration) (*ScreenedTransport, error) {
	p, err := s.policy(scheme, host, dialTimeout)
	if err != nil {
		return nil, err
	}
	screened, err := p.Wrap(tr)
	if err != nil {
		return nil, err
	}
	return &ScreenedTransport{
		screened: screened,
	}, nil
}

type descriptorURLClientEntry struct {
	once   sync.Once
	client *http.Client
	err    error
}

var descriptorURLClients [2]descriptorURLClientEntry // index 0: report-only, 1: enforce

// DescriptorURLClient returns a process-wide HTTP client screened with a
// destination policy that permits only HTTPS to public IP addresses. When
// enforce is false, the client logs any denials that would have occurred with
// enforcement turned on, but does not actually block any requests.
func DescriptorURLClient(enforce bool) (*http.Client, error) {
	idx := 0
	if enforce {
		idx = 1
	}
	entry := &descriptorURLClients[idx]
	entry.once.Do(func() {
		opts := []callscreen.Option{
			callscreen.WithDialer(defaultDialer(defaultDialTimeout)),
			callscreen.OnDenial(onDenial(enforce)),
		}
		if !enforce {
			opts = append(opts, callscreen.ReportOnly())
		}
		p, err := callscreen.New(opts...)
		if err != nil {
			entry.err = err
			return
		}
		base, ok := http.DefaultTransport.(*http.Transport)
		if !ok || base == nil {
			entry.err = fmt.Errorf("netpolicy: unexpected http.DefaultTransport type %T", http.DefaultTransport)
			return
		}
		rt, err := p.Wrap(base)
		if err != nil {
			entry.err = err
			return
		}
		entry.client = &http.Client{Transport: rt}
	})
	return entry.client, entry.err
}

type roundTripperUnwrapper interface {
	Unwrap() http.RoundTripper
}

func wrapsScreened(rt, screened http.RoundTripper) bool {
	if rt == nil || screened == nil {
		return false
	}
	const maxUnwrapDepth = 16
	cur := rt
	for range maxUnwrapDepth + 1 {
		if cur == screened {
			return true
		}
		u, ok := cur.(roundTripperUnwrapper)
		if !ok {
			return false
		}
		next := u.Unwrap()
		if next == nil {
			return false
		}
		cur = next
	}
	return false
}

// Attach clones *c, sets Transport to the screened transport, applies
// updateClient if non-nil, and verifies that the resulting Transport still
// wraps the screened transport via Unwrap() http.RoundTripper.
func (st *ScreenedTransport) Attach(c *http.Client, updateClient func(*http.Client) error) error {
	tmp := *c
	tmp.Transport = st.screened
	if updateClient != nil {
		if err := updateClient(&tmp); err != nil {
			return err
		}
	}
	if !wrapsScreened(tmp.Transport, st.screened) {
		return fmt.Errorf("netpolicy: UpdateClient replaced screened transport (%T) without wrapping it", tmp.Transport)
	}
	*c = tmp
	return nil
}

func onDenial(enforce bool) func(context.Context, *callscreen.Denial) {
	return func(ctx context.Context, d *callscreen.Denial) {
		fields := log.Fields{
			"reason": d.Reason.String(),
		}
		if d.Addr.IsValid() {
			fields["addr"] = d.Addr.String()
		}
		if d.Port != 0 {
			fields["port"] = d.Port
		}
		if d.Class != 0 {
			fields["class"] = d.Class.String()
		}
		// d.URL retains passwords, query parameter values, and fragments;
		// Denial.Error() redacts them and opaque URL parts.
		entry := log.G(ctx).WithFields(fields)
		if enforce {
			entry.Warn("destination policy: " + d.Error())
		} else {
			detail := strings.TrimPrefix(d.Error(), "callscreen: blocked ")
			detail = strings.TrimPrefix(detail, "callscreen: blocked: ")
			detail = strings.TrimPrefix(detail, "callscreen: blocked")
			entry.Warn("destination policy (report-only): request allowed; would be denied under enforcement: " + detail)
		}
	}
}

type deniedError struct {
	msg  string
	errs []error
}

func (e *deniedError) Error() string { return e.msg }

func (e *deniedError) Unwrap() []error { return e.errs }

// SanitizeDeniedURLError applies callscreen.RedactURL to a denied top-level
// *url.Error, prefixes the message with "destination policy: " if not already
// present, and ensures errors wrapping callscreen.ErrDenied also match
// errdefs.ErrFailedPrecondition. Other errors are returned unchanged.
func SanitizeDeniedURLError(err error) error {
	if err == nil || !errors.Is(err, callscreen.ErrDenied) {
		return err
	}

	msg := err.Error()
	var errs []error

	if urlErr, ok := err.(*url.Error); ok {
		sanitizedURL := callscreen.RedactURL(urlErr.URL)
		if sanitizedURL != urlErr.URL {
			cp := *urlErr
			cp.URL = sanitizedURL
			msg = strings.ReplaceAll(msg, strconv.Quote(urlErr.URL), strconv.Quote(sanitizedURL))
			msg = strings.ReplaceAll(msg, urlErr.URL, sanitizedURL)
			errs = append(errs, &cp)
		}
	}

	if !strings.Contains(msg, "destination policy:") {
		msg = "destination policy: " + msg
	}

	errs = append(errs, err)
	if !errors.Is(err, errdefs.ErrFailedPrecondition) {
		errs = append(errs, errdefs.ErrFailedPrecondition)
	}
	return &deniedError{
		msg:  msg,
		errs: errs,
	}
}
