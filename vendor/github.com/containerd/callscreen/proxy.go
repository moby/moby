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
	"net"
	"net/http"
	"net/url"
)

// proxyForRequest returns the proxy that RoundTrip chose for req.
// The caller's Proxy function runs once per request, in RoundTrip.
//
// A request without state is treated as direct and gets the dialer's address
// checks.
func (rt *roundTripper) proxyForRequest(req *http.Request) (*url.URL, error) {
	st := stateFromContext(req.Context())
	if st == nil {
		return nil, nil
	}
	return st.proxy, nil
}

// dialContext is the proxied transport's dial function. For a request that
// RoundTrip sent to a proxy, the transport dials only the proxy, and
// dialContext connects to it without checks. The proxy address is caller
// configuration.
//
// A dial without request state is treated as direct and receives the policy's
// address checks.
func (rt *roundTripper) dialContext(ctx context.Context, network, address string) (net.Conn, error) {
	st := stateFromContext(ctx)
	if st == nil || st.proxy == nil {
		return rt.policy.dialContext(ctx, network, address)
	}
	return rt.policy.proxyDialer.DialContext(ctx, network, address)
}
