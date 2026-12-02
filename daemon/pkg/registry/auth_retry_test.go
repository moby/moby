package registry

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/registry"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

// newLoginTestRegistry starts a registry that requires a bearer token, which
// is served by the given token handler. It returns the registry endpoint and
// a counter for the number of token requests.
func newLoginTestRegistry(t *testing.T, tokenHandler func(w http.ResponseWriter, r *http.Request, attempt int32)) (APIEndpoint, *atomic.Int32) {
	t.Helper()
	var tokenRequests atomic.Int32
	mux := http.NewServeMux()
	srv := httptest.NewUnstartedServer(mux)
	// net/http already retries idempotent requests once when a reused
	// connection is closed; disable keep-alives to test the login retries.
	srv.Config.SetKeepAlivesEnabled(false)
	srv.Start()
	t.Cleanup(srv.Close)

	mux.HandleFunc("/v2/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="`+srv.URL+`/token",service="test"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		tokenHandler(w, r, tokenRequests.Add(1))
	})

	u, err := url.Parse(srv.URL)
	assert.NilError(t, err)
	return APIEndpoint{URL: u}, &tokenRequests
}

// dropConnection closes the connection without sending a response.
func dropConnection(t *testing.T, w http.ResponseWriter) {
	t.Helper()
	conn, _, err := w.(http.Hijacker).Hijack()
	if !assert.Check(t, err) {
		return
	}
	assert.Check(t, conn.Close())
}

// resetConnection aborts the connection with a TCP RST, which surfaces as
// ECONNRESET, or WSAECONNRESET on Windows.
func resetConnection(t *testing.T, w http.ResponseWriter) {
	t.Helper()
	conn, _, err := w.(http.Hijacker).Hijack()
	if !assert.Check(t, err) {
		return
	}
	assert.Check(t, conn.(*net.TCPConn).SetLinger(0))
	assert.Check(t, conn.Close())
}

func writeToken(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, `{"token":"test-token"}`)
}

func TestLoginV2Retry(t *testing.T) {
	origDelay := loginRetryDelay
	loginRetryDelay = func() time.Duration { return 0 }
	t.Cleanup(func() { loginRetryDelay = origDelay })

	tests := []struct {
		name          string
		identityToken string
		firstAttempt  func(t *testing.T, w http.ResponseWriter)
		expAttempts   int32
		expErr        bool
		expUnauth     bool
	}{
		{
			name:         "dropped connection",
			firstAttempt: dropConnection,
			expAttempts:  2,
		},
		{
			name:         "reset connection",
			firstAttempt: resetConnection,
			expAttempts:  2,
		},
		{
			name: "bad gateway",
			firstAttempt: func(t *testing.T, w http.ResponseWriter) {
				w.WriteHeader(http.StatusBadGateway)
			},
			expAttempts: 2,
		},
		{
			name: "service unavailable",
			firstAttempt: func(t *testing.T, w http.ResponseWriter) {
				w.WriteHeader(http.StatusServiceUnavailable)
			},
			expAttempts: 2,
		},
		{
			name: "service unavailable with short retry-after",
			firstAttempt: func(t *testing.T, w http.ResponseWriter) {
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusServiceUnavailable)
			},
			expAttempts: 2,
		},
		{
			name: "service unavailable with long retry-after",
			firstAttempt: func(t *testing.T, w http.ResponseWriter) {
				w.Header().Set("Retry-After", "2")
				w.WriteHeader(http.StatusServiceUnavailable)
			},
			expAttempts: 1,
			expErr:      true,
		},
		{
			name: "service unavailable with retry-after date",
			firstAttempt: func(t *testing.T, w http.ResponseWriter) {
				w.Header().Set("Retry-After", time.Now().Add(time.Hour).UTC().Format(http.TimeFormat))
				w.WriteHeader(http.StatusServiceUnavailable)
			},
			expAttempts: 1,
			expErr:      true,
		},
		{
			name: "unauthorized",
			firstAttempt: func(t *testing.T, w http.ResponseWriter) {
				w.WriteHeader(http.StatusUnauthorized)
			},
			expAttempts: 1,
			expErr:      true,
			expUnauth:   true,
		},
		{
			name: "forbidden",
			firstAttempt: func(t *testing.T, w http.ResponseWriter) {
				w.WriteHeader(http.StatusForbidden)
			},
			expAttempts: 1,
			expErr:      true,
		},
		{
			name: "truncated too many requests",
			firstAttempt: func(t *testing.T, w http.ResponseWriter) {
				w.Header().Set("Content-Length", "100")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = io.WriteString(w, "slow down")
			},
			expAttempts: 1,
			expErr:      true,
		},
		{
			name: "internal server error",
			firstAttempt: func(t *testing.T, w http.ResponseWriter) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			expAttempts: 1,
			expErr:      true,
		},
		{
			// Refreshing an identity token uses a POST, which may already have
			// rotated the token on the server, so it must not be replayed.
			name:          "identity token refresh",
			identityToken: "refresh-token",
			firstAttempt:  dropConnection,
			expAttempts:   1,
			expErr:        true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			endpoint, tokenRequests := newLoginTestRegistry(t, func(w http.ResponseWriter, r *http.Request, attempt int32) {
				if attempt == 1 {
					tc.firstAttempt(t, w)
					return
				}
				writeToken(w)
			})

			authConfig := &registry.AuthConfig{
				Username:      "user",
				Password:      "password",
				IdentityToken: tc.identityToken,
			}
			_, err := loginV2(t.Context(), authConfig, endpoint, "")
			if tc.expErr {
				assert.Check(t, err != nil)
			} else {
				assert.Check(t, err)
			}
			assert.Check(t, is.Equal(cerrdefs.IsUnauthorized(err), tc.expUnauth))
			assert.Check(t, is.Equal(tokenRequests.Load(), tc.expAttempts))
		})
	}
}

func TestLoginV2RetriesOnce(t *testing.T) {
	origDelay := loginRetryDelay
	loginRetryDelay = func() time.Duration { return 0 }
	t.Cleanup(func() { loginRetryDelay = origDelay })

	endpoint, tokenRequests := newLoginTestRegistry(t, func(w http.ResponseWriter, r *http.Request, attempt int32) {
		dropConnection(t, w)
	})

	_, err := loginV2(t.Context(), &registry.AuthConfig{Username: "user", Password: "password"}, endpoint, "")
	assert.Check(t, err != nil)
	assert.Check(t, is.Equal(tokenRequests.Load(), int32(2)))
}

func TestLoginV2CancelsTokenRequest(t *testing.T) {
	started := make(chan struct{})
	endpoint, tokenRequests := newLoginTestRegistry(t, func(w http.ResponseWriter, r *http.Request, attempt int32) {
		close(started)
		<-r.Context().Done()
	})

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		_, err := loginV2(ctx, &registry.AuthConfig{Username: "user", Password: "password"}, endpoint, "")
		errCh <- err
	}()

	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("token request was not sent")
	}
	cancel()

	select {
	case err := <-errCh:
		assert.Check(t, is.ErrorIs(err, context.Canceled))
	case <-time.After(10 * time.Second):
		t.Fatal("login was not canceled")
	}
	assert.Check(t, is.Equal(tokenRequests.Load(), int32(1)))
}

func TestLoginV2CancelsRetryDelay(t *testing.T) {
	waiting := make(chan struct{})
	origDelay := loginRetryDelay
	loginRetryDelay = func() time.Duration {
		close(waiting)
		return time.Hour
	}
	t.Cleanup(func() { loginRetryDelay = origDelay })

	endpoint, tokenRequests := newLoginTestRegistry(t, func(w http.ResponseWriter, r *http.Request, attempt int32) {
		dropConnection(t, w)
	})

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		_, err := loginV2(ctx, &registry.AuthConfig{Username: "user", Password: "password"}, endpoint, "")
		errCh <- err
	}()

	select {
	case <-waiting:
	case <-time.After(10 * time.Second):
		t.Fatal("login request was not retried")
	}
	cancel()

	select {
	case err := <-errCh:
		assert.Check(t, is.ErrorIs(err, context.Canceled))
	case <-time.After(10 * time.Second):
		t.Fatal("retry delay was not canceled")
	}
	assert.Check(t, is.Equal(tokenRequests.Load(), int32(1)))
}
