package registry

import (
	"context"
	"errors"
	"io"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"github.com/containerd/log"
)

// maxLoginRequestAttempts is the maximum number of attempts for a single login
// request, including the initial attempt.
const maxLoginRequestAttempts = 2

// loginRetryDelay returns the delay before retrying a login request. It is a
// variable so that tests can override it.
var loginRetryDelay = func() time.Duration {
	return 250*time.Millisecond + rand.N(250*time.Millisecond) // #nosec G404 -- jitter does not need a cryptographically secure random number.
}

// loginRetryTransport retries GET requests made during login once on
// transient failures, as decided by [shouldRetryLoginRequest]. Other methods
// are never retried; refreshing an identity token uses a POST, which the
// registry may already have processed and rotated the token for.
//
// It sits beneath the authentication handlers so that it sees the registry
// ping, the token request, and the final authenticated request individually,
// and can tell dropped connections apart from error responses.
//
// It also binds every request to the login's context, because some requests
// made during the authentication handshake are created without one. The
// request's own deadline, set by the [http.Client] timeout, is kept.
type loginRetryTransport struct {
	ctx  context.Context
	base http.RoundTripper
}

func (t *loginRetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithCancelCause(req.Context())
	stop := context.AfterFunc(t.ctx, func() { cancel(context.Cause(t.ctx)) })
	cleanup := func() {
		stop()
		cancel(nil)
	}
	req = req.WithContext(ctx)

	for attempt := 1; ; attempt++ {
		resp, err := t.base.RoundTrip(req)
		if req.Method == http.MethodGet && attempt < maxLoginRequestAttempts && ctx.Err() == nil {
			if reason, retry := shouldRetryLoginRequest(resp, err); retry {
				if resp != nil {
					_ = resp.Body.Close()
				}
				log.G(t.ctx).WithFields(log.Fields{
					"error": reason,
					"url":   req.URL.Redacted(),
				}).Info("Retrying registry login request after transient error")

				timer := time.NewTimer(loginRetryDelay())
				select {
				case <-ctx.Done():
					timer.Stop()
					err := context.Cause(ctx)
					cleanup()
					return nil, err
				case <-timer.C:
				}
				continue
			}
		}

		if err != nil {
			cleanup()
			return nil, err
		}
		resp.Body = &onCloseBody{ReadCloser: resp.Body, onClose: cleanup}
		return resp, nil
	}
}

// shouldRetryLoginRequest reports whether a login request should be retried.
// Only the following are retried:
//
//   - the connection being closed or reset (ECONNRESET, or WSAECONNRESET on
//     Windows) before the response headers are received;
//   - a 502 response;
//   - a 503 response without a Retry-After header, or one asking to retry
//     within a second.
//
// Anything else is not. In particular, 401, 403, and 429 responses are not
// retried, so that a login is not repeated against a registry that rejected
// it or is rate limiting it. Timeouts and refused connections are not retried
// either: a slow or unavailable registry is unlikely to recover in time, and
// retrying would delay falling back to the next endpoint.
func shouldRetryLoginRequest(resp *http.Response, err error) (reason string, retry bool) {
	if err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, errConnectionReset) {
			return err.Error(), true
		}
		return "", false
	}

	switch resp.StatusCode {
	case http.StatusBadGateway:
		return resp.Status, true
	case http.StatusServiceUnavailable:
		// Retry-After is either a number of seconds or an HTTP date. Only
		// "0" and "1" are short enough to retry; a date within the next
		// second is not worth parsing for.
		switch resp.Header.Get("Retry-After") {
		case "", "0", "1":
			return resp.Status, true
		}
		return "", false
	default:
		return "", false
	}
}

// onCloseBody calls onClose once the response body is closed.
type onCloseBody struct {
	io.ReadCloser
	once    sync.Once
	onClose func()
}

func (b *onCloseBody) Close() error {
	err := b.ReadCloser.Close()
	b.once.Do(b.onClose)
	return err
}
