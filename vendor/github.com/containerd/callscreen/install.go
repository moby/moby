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
	"errors"
	"fmt"
	"net/http"
	"runtime"
)

// goos is overridden in tests to exercise unsupported-platform checks.
var goos = runtime.GOOS

// Wrap returns a RoundTripper that applies the policy to requests made through
// rt. rt must be a non-nil *http.Transport.
//
// Callers can reuse the *Policy returned by [New] to wrap multiple transports
// or clients, or call [New] for each independent policy.
//
// Wrap clones the transport twice and preserves its configuration, including
// TLS and HTTP/2, with the library's dialing installed. Direct and proxied
// requests use separate clones, which have separate connection pools. The
// original transport retains its dial functions.
//
// http.Transport.Clone initializes the original transport's HTTP/2 defaults
// (see Transport.Clone in net/http). For a transport eligible for bundled
// HTTP/2, this can populate TLSClientConfig.NextProtos and TLSNextProto on
// the original.
//
// Wrap returns an error in these cases:
//
//   - The program runs on Plan 9, where Go's TCP dialer does not call
//     ControlContext.
//   - p is nil or a zero-value Policy not created by [New].
//   - p is a value copy of a Policy.
//   - rt is nil or is not an *http.Transport. Wrap does not unwrap other
//     RoundTrippers to find a transport.
//   - The transport has DialTLSContext or DialTLS set. These functions bypass
//     DialContext for direct https requests.
//   - The transport has a dial function and the policy was built without
//     WithDialer. A function value does not expose its dialer settings.
//   - The transport has caller-supplied TLSNextProto handlers. The clone
//     shares those handlers. Their pools may contain connections dialed
//     without the policy's checks.
func (p *Policy) Wrap(rt http.RoundTripper) (http.RoundTripper, error) {
	if goos == "plan9" {
		return nil, errors.New("callscreen: Wrap: unsupported on plan9: net.Dialer does not call ControlContext")
	}
	if p == nil || p.self == nil {
		return nil, errors.New("callscreen: Wrap: uninitialized policy; use callscreen.New()")
	}
	if p.self != p {
		return nil, errors.New("callscreen: Wrap: policy must not be copied by value")
	}
	t, ok := rt.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("callscreen: Wrap: %T must be an *http.Transport", rt)
	}
	if t == nil {
		return nil, errors.New("callscreen: Wrap: nil transport")
	}
	if t.DialTLSContext != nil {
		return nil, errors.New("callscreen: Wrap: transport must not set DialTLSContext")
	}
	if t.DialTLS != nil { //nolint:staticcheck // net/http still calls DialTLS, so Wrap must refuse it
		return nil, errors.New("callscreen: Wrap: transport must not set DialTLS")
	}
	if t.DialContext != nil && !p.dialerSupplied {
		return nil, errors.New("callscreen: Wrap: WithDialer required if DialContext is set")
	}
	if t.Dial != nil && !p.dialerSupplied { //nolint:staticcheck // net/http still calls Dial when DialContext is nil
		return nil, errors.New("callscreen: Wrap: WithDialer required if Dial is set")
	}
	direct := cloneTransport(t)
	// [http.Transport.Clone] copies TLSNextProto only when t's map was non-nil
	// before HTTP/2 was first set up on t (see Transport.Clone in net/http).
	// The clone then shares the handlers in that map with t, and their
	// connection pools may hold connections dialed without the policy's checks.
	// An empty map holds no handlers and is allowed.
	if len(direct.TLSNextProto) > 0 {
		return nil, errors.New("callscreen: Wrap: transport must not set TLSNextProto handlers")
	}

	// RoundTrip runs the transport's Proxy function once per request and
	// sends the request to the direct or the proxied transport.
	w := &roundTripper{policy: p, proxy: t.Proxy}

	// The direct transport sends requests without a proxy, and the policy's
	// dialer checks each address it dials. When both dial functions are set,
	// DialContext takes priority (see [http.Transport.Dial]).
	direct.Proxy = nil
	direct.DialContext = p.dialContext
	direct.Dial = nil //nolint:staticcheck // clear the copied field so only the library's dialer remains
	w.direct = direct

	// The proxied transport sends each request to the proxy that RoundTrip
	// chose for it. Its dialer connects to that proxy without an address
	// check.
	proxied := cloneTransport(t)
	proxied.Proxy = w.proxyForRequest
	proxied.DialContext = w.dialContext
	proxied.Dial = nil //nolint:staticcheck // clear the copied field so only the library's dialer remains
	w.proxied = proxied

	return w, nil
}

// cloneTransport copies t. When t has an HTTP/2 handler that the clone did not
// inherit and Protocols is unset, it sets ForceAttemptHTTP2 so the clone sets
// up its own HTTP/2 handler and connection pool.
//
// A clone with Protocols set keeps it, since Protocols takes precedence over
// ForceAttemptHTTP2 (see [http.Transport.Protocols]).
func cloneTransport(t *http.Transport) *http.Transport {
	clone := t.Clone()
	if clone.Protocols == nil && t.TLSNextProto["h2"] != nil && clone.TLSNextProto["h2"] == nil {
		clone.ForceAttemptHTTP2 = true
	}
	return clone
}
