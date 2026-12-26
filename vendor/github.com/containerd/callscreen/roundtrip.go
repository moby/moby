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

package callscreen

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/netip"
	"net/url"
	"sync/atomic"
)

// requestState holds the proxy that RoundTrip chose for one request. RoundTrip
// stores it in the context of each request it sends to the proxied transport,
// for that transport's Proxy function and dialer. The dialer needs it because a
// host and port alone cannot distinguish a proxy from a destination.
//
// net/http passes the dial function a context that keeps the request
// context's values and drops its cancellation (see Transport.getConn in
// net/http).
type requestState struct {
	// proxy is the proxy that RoundTrip chose for the request URL.
	proxy *url.URL
}

// stateKey identifies requestState values in a context.
type stateKey struct{}

// withState returns a context derived from ctx that contains st.
func withState(ctx context.Context, st *requestState) context.Context {
	return context.WithValue(ctx, stateKey{}, st)
}

// stateFromContext returns the request state stored in ctx, or nil.
func stateFromContext(ctx context.Context) *requestState {
	st, _ := ctx.Value(stateKey{}).(*requestState)
	return st
}

// roundTripper checks each request's scheme, including redirect hops. The
// dialer receives only a host and port; the scheme is available here.
type roundTripper struct {
	// policy supplies the request and dial checks.
	policy *Policy

	// direct handles the requests for which the caller's Proxy function
	// returns no proxy. Its Proxy is nil, and its dial function applies the
	// address checks.
	direct *http.Transport

	// proxied handles the requests for which the caller's Proxy function
	// returns a proxy. Its Proxy function returns the proxy that RoundTrip
	// chose, and its dial function connects to that proxy without checks.
	//
	// net/http keys its HTTP/2 pool by host and port alone and consults that
	// pool before it calls the Proxy function (see Transport.roundTrip in
	// net/http). A separate transport keeps connections opened through a proxy
	// out of the pool that direct requests use.
	proxied *http.Transport

	// proxy is the transport's original Proxy function, or nil.
	proxy func(*http.Request) (*url.URL, error)
}

// RoundTrip checks the scheme, selects a proxy, and passes the request to the
// direct or the proxied transport. The direct transport's dialer checks the
// destination. For a direct request to a hostname target, RoundTrip also
// records the peer address's class on the first HTTP response or checks the
// peer address against the baseline. For a request sent through a proxy,
// RoundTrip does not check the address or record the target's class.
//
// The caller's Proxy function runs once per request, here. The proxied
// transport's Proxy function and dialer use its answer.
func (rt *roundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL == nil {
		closeReqBody(req)
		return nil, errors.New("callscreen: RoundTrip: nil request URL")
	}
	// The zero address limits this check to the scheme.
	if d := rt.policy.decide(req.Context(), rt.policy.check(req.URL, netip.Addr{}, 0)); d != nil {
		closeReqBody(req)
		return nil, d
	}
	// net.Dialer connects an empty host (such as "http://:5000") to loopback
	// on Linux and macOS. This check runs after the scheme check so a
	// disallowed scheme with an empty host reports ReasonScheme.
	if req.URL.Hostname() == "" {
		closeReqBody(req)
		return nil, fmt.Errorf("callscreen: RoundTrip: %q: host required", redactURL(req.URL))
	}

	var proxyURL *url.URL
	if rt.proxy != nil {
		u, err := rt.proxy(req)
		if err != nil {
			closeReqBody(req)
			return nil, fmt.Errorf("callscreen: RoundTrip: proxy for %s: %w", redactURL(req.URL), err)
		}
		proxyURL = u
	}
	if proxyURL == nil {
		isTargetHostname := rt.policy.targetID.name != "" &&
			rt.policy.isTarget(toASCII(req.URL.Hostname()))
		if !isTargetHostname {
			return rt.direct.RoundTrip(req)
		}
		var (
			gotConn atomic.Pointer[net.Conn]
			done    atomic.Bool
		)
		defer done.Store(true)
		trace := &httptrace.ClientTrace{
			GetConn: func(string) {
				if done.Load() {
					return
				}
				if prev := gotConn.Swap(nil); prev != nil {
					if tc := unwrapTargetConn(*prev); tc != nil {
						if d := tc.denied.Load(); d != nil && tc.reported.CompareAndSwap(false, true) && rt.policy.onDenial != nil {
							rt.policy.onDenial(req.Context(), d)
						}
					}
				}
			},
			GotConn: func(info httptrace.GotConnInfo) {
				if !done.Load() && info.Conn != nil {
					c := info.Conn
					gotConn.Store(&c)
				}
			},
		}
		outreq := req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
		resp, err := rt.direct.RoundTrip(outreq)
		if err != nil {
			var wd *writeDeniedError
			if errors.As(err, &wd) {
				return nil, rt.policy.decide(req.Context(), wd.denial)
			}
			var existing *Denial
			if !errors.As(err, &existing) {
				if p := gotConn.Load(); p != nil {
					if tc := unwrapTargetConn(*p); tc != nil {
						if d := tc.denied.Load(); d != nil {
							return nil, rt.policy.decide(req.Context(), d)
						}
					}
				}
			}
			return nil, err
		}
		if resp != nil && resp.Request == outreq {
			resp.Request = req
		}
		var conn net.Conn
		if p := gotConn.Load(); p != nil {
			conn = *p
		}
		return rt.policy.finishTargetRequest(req.Context(), conn, resp)
	}
	// WithContext returns a shallow copy, so the caller's request is not modified.
	outreq := req.WithContext(withState(req.Context(), &requestState{proxy: proxyURL}))
	return rt.proxied.RoundTrip(outreq)
}

// closeReqBody closes req.Body when non-nil. RoundTrip calls it on errors
// returned before calling direct or proxied because http.RoundTripper
// requires RoundTrip to close the body.
func closeReqBody(req *http.Request) {
	if req.Body != nil {
		_ = req.Body.Close()
	}
}

// finishTargetRequest records the peer address's class when the policy has a
// baseline and the target does not have a recorded class. If conn is nil or
// its peer address cannot be extracted, finishTargetRequest closes any
// available connection and resp.Body and returns an error in enforcing mode,
// or returns resp unchanged in report-only mode. If the peer's class is
// outside the permitted set, finishTargetRequest passes the denial to decide
// and closes conn and resp.Body when decide enforces the denial. In report-only
// mode, finishTargetRequest calls decide at most once per bypassed connection.
func (p *Policy) finishTargetRequest(ctx context.Context, conn net.Conn, resp *http.Response) (*http.Response, error) {
	if conn == nil {
		if !p.reportOnly {
			_ = resp.Body.Close()
			return nil, errors.New("callscreen: RoundTrip: missing peer connection for target response")
		}
		return resp, nil
	}
	ap, ok := peerAddrPort(conn.RemoteAddr())
	if !ok {
		if !p.reportOnly {
			closeConn(conn)
			_ = resp.Body.Close()
			return nil, errors.New("callscreen: RoundTrip: unavailable peer address for target response")
		}
		return resp, nil
	}
	class := Classify(ap.Addr())

	p.mu.Lock()
	if p.classes != 0 && p.targetID.name != "" && p.recorded == 0 {
		p.recorded = bit(class)
	}
	perm := p.classes | p.recorded
	p.mu.Unlock()

	if perm.has(class) {
		return resp, nil
	}
	tc := unwrapTargetConn(conn)
	if p.reportOnly && (tc == nil || !tc.reported.CompareAndSwap(false, true)) {
		return resp, nil
	}
	denialAddr := ap.Addr()
	if tc != nil && tc.dialAddr.IsValid() {
		denialAddr = tc.dialAddr
	}
	denial := &Denial{
		Addr:   denialAddr,
		Port:   int(ap.Port()),
		Class:  class,
		Reason: ReasonClass,
	}
	if !p.reportOnly {
		closeConn(conn)
		_ = resp.Body.Close()
	}
	enforced := p.decide(ctx, denial)
	if enforced == nil {
		return resp, nil
	}
	return nil, enforced
}

// closeConn closes c, unwrapping a *tls.Conn first so closing does not block
// on a TLS close_notify write.
func closeConn(c net.Conn) {
	if tc, ok := c.(*tls.Conn); ok {
		c = tc.NetConn()
	}
	_ = c.Close()
}

// CloseIdleConnections closes the idle connections of both transports.
// http.Client.CloseIdleConnections calls this method.
func (rt *roundTripper) CloseIdleConnections() {
	rt.direct.CloseIdleConnections()
	rt.proxied.CloseIdleConnections()
}
