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

// Package callscreen enforces constraints on destination IP address and scheme.
//
// A server can direct a client to other destinations through redirects, DNS
// answers, and URLs in responses, such as WWW-Authenticate realms, Link
// headers, and response bodies. callscreen checks destinations against the
// caller's policy. It checks each request the wrapped client sends, including
// each redirect that [http.Client] follows, and each address the dialer
// attempts for a DNS name. A URL that the application reads from a response is
// checked when the application requests it through the wrapped client.
//
// # What the library covers
//
// The policy applies to requests made through the [http.RoundTripper] returned
// by [Policy.Wrap]. Dependencies must use that RoundTripper for their requests
// to be checked. The library does not install the policy on global clients or
// transports.
//
// # Address class
//
// Destinations are classified by their IP address. A policy can be set
// permitting a client to reach destinations of a particular class. The baseline
// policy permits public addresses. Passing [WithTarget] adds the target's
// address class.
//
//	                      destination
//	baseline        pub  priv  loop  link  cgnat  meta  test  resv
//	public           Y    .     .     .      .     .     .     .
//	private          Y    Y     .     .      .     .     .     .
//	loopback         Y    .     Y     .      .     .     .     .
//	link-local       Y    .     .     Y      .     .     .     .
//	carrier NAT      Y    .     .     .      Y     .     .     .
//	metadata         Y    .     .     .      .     Y     .     .
//	testing          Y    .     .     .      .     .     Y     .
//	reserved         Y    .     .     .      .     .     .     Y
//
// Address checks apply to whole classes and ignore the port. Permitting
// [ClassPrivate] allows connections across every prefix in that class, such as
// 10.0.0.0/8 and 192.168.0.0/16. Other non-public classes such as
// [ClassLoopback] remain denied.
//
// [Classify] reports an address's [Class]. It unwraps the well-known NAT64
// prefix (64:ff9b::/96) and classifies the embedded IPv4 address. A
// network-specific NAT64 prefix (RFC 6052 section 3.4) is classified by its
// IPv6 prefix and can translate to an IPv4 destination in a different class. A
// deployment using a network-specific NAT64 prefix should enforce destination
// restrictions at its translator.
//
// # Scheme
//
// Requests are classified by scheme. HTTP is only permitted if the initial
// baseline was HTTP, otherwise subsequent requests must all be HTTPS. No other
// scheme is permitted.
//
// # Choosing a baseline
//
// Omitting [WithTarget] permits only [ClassPublic] over https. Passing
// [WithTarget] sets the scheme baseline from the target URL and adds the
// target's address class: http://127.0.0.1:5000 permits loopback and public
// addresses over http or https.
//
// # Where the checks run
//
// The RoundTripper checks the scheme on every request, including redirect
// hops. For a direct request, the policy checks the destination address when
// the dialer opens a new connection. For a direct request to a hostname
// target, the RoundTripper also checks the peer address when the transport
// returns an HTTP response. That check records the target's class or denies a
// concurrent request whose class is outside the baseline. A request sent
// through a proxy receives only the scheme check.
//
// The policy's ControlContext hook checks each address [net.Dialer] attempts,
// immediately before connect. The dialer does not connect to an address the
// hook rejects. When a TCP dial's host resolves to multiple IP addresses,
// net.Dialer tries each in order until one succeeds (see [net.Dial]). A DNS
// name with records for both permitted and refused addresses can connect to a
// permitted one.
//
// Report-only mode reports a refused address and connects to it.
//
// # The target's first response
//
// The baseline includes the classes recorded for the target. [New] records an
// address-literal target's class. For a hostname target, the policy records
// one class: the peer's address class on the first direct request to the
// target that receives an HTTP response.
//
// While the target does not have a recorded class, candidate addresses for the
// target pass the check before connect so [net.Dialer] can try each resolved
// address. Failed name lookups, failed connection attempts, TLS handshake or
// certificate failures, HTTP response errors, and proxied requests leave the
// target's class unrecorded. Two concurrent requests to the target can send
// data to different peers before one response establishes the class. If one
// request records a class first, enforcing mode rejects further writes on the
// other bypassed connection, and the policy checks the peer address against
// the baseline when the response returns, closing the connection and response
// body when the denial is enforced. A resulting [ErrDenied] on that response
// can follow delivery of the request.
//
// Later attempts are checked against the baseline before connect.
//
// Target matching ignores the port. Hostnames are compared after ASCII
// lowercasing, preserving any trailing DNS root dot: registry.example and
// registry.example. are distinct targets. An internationalized target name is
// converted to Punycode as net/http converts a request host:
// münchen.example.com and xn--mnchen-3ya.example.com are the same target.
//
// # Proxies
//
// The library applies the scheme rule to a request that the transport's Proxy
// function sends to a proxy. It does not apply the address class rule to that
// request, either to the proxy's address or to the destination's address.
// net/http connects to the proxy, then forwards an http request or opens a
// CONNECT tunnel for an https request. Through a SOCKS5 proxy, it opens a
// SOCKS5 connection to the destination for either scheme.
//
// The Proxy function runs once per request. A request for which it returns no
// proxy is dialed directly and receives the address checks. A transport with a
// nil Proxy field sends every request directly.
//
// Direct and proxied requests use separate connection pools. A direct request
// never reuses a connection opened through a proxy. When a custom Proxy
// function selects different proxies across requests, callscreen calls it for
// each request. net/http can reuse a proxied HTTP/2 tunnel opened through a
// previously selected proxy for the same host and port.
//
// # Installing into an existing transport
//
// [Policy.Wrap] makes two clones of an [http.Transport], one for direct
// requests and one for proxied requests, and installs policy checks on both.
// It preserves the caller's TLS configuration, timeouts, and HTTP/2
// settings. Requests must use the returned RoundTripper to receive the checks.
// Callers can reuse the [*Policy] returned by [New] across multiple
// [Policy.Wrap] calls for different transports or clients, or call [New] for
// each independent policy.
// The returned [http.RoundTripper] implements CloseIdleConnections to close
// idle connections in both cloned pools. [http.Client.CloseIdleConnections]
// calls it when it is the client's transport or when a wrapping RoundTripper
// forwards the call. Calling CloseIdleConnections on the original
// [http.Transport] does not close connections in the clones.
//
// http.Transport.Clone runs HTTP/2 initialization on the original transport
// (see Transport.Clone in net/http). On eligible transports this can populate
// TLSClientConfig.NextProtos and TLSNextProto with net/http's defaults.
//
// Wrap sets DialContext on each clone. A DialContext turns off the HTTP/2
// support that net/http enables by default (see
// [http.Transport.ForceAttemptHTTP2]). When the original transport has
// net/http's default HTTP/2 handler and [http.Transport.Protocols] is unset,
// Wrap sets ForceAttemptHTTP2 on each clone, and each clone sets up its own
// HTTP/2 handler and connection pool. Without Protocols set, a transport with
// an empty TLSNextProto map keeps HTTP/2 off (see
// [http.Transport.TLSNextProto]).
//
// Wrap returns an error for:
//
//   - Plan 9, where Go's TCP dialer does not call ControlContext.
//   - A nil or zero-value [Policy] not created by [New].
//   - A value copy of a [Policy].
//   - A value other than a non-nil [*http.Transport]. [http.RoundTripper]
//     decorators such as tracing or metrics wrappers must wrap the
//     [http.RoundTripper] returned by [Policy.Wrap].
//   - A transport with DialTLSContext or DialTLS. These functions bypass the
//     DialContext used for address checks.
//   - A transport with DialContext or Dial unless [WithDialer] supplies its
//     dialer settings. Those settings cannot be recovered from a function value.
//     [http.DefaultTransport] and its clones have DialContext set and require
//     [WithDialer].
//   - A transport with caller-supplied TLSNextProto handlers, such as one
//     configured by [golang.org/x/net/http2.ConfigureTransport]. Those
//     handlers' connection pools can include connections established outside
//     the policy.
//
// For HTTP/2, use net/http's built-in support. net/http enables HTTP/2 on a
// transport without a custom dialer or TLS config. On a transport with one, set
// ForceAttemptHTTP2, or set Protocols to include HTTP/2 (see
// [http.Transport.ForceAttemptHTTP2]).
//
// In Go 1.27.0, when the policy permits http and the caller configures
// [http.Transport.Protocols] for unencrypted HTTP/2 with HTTP/1 disabled, an
// https request can reuse a cleartext HTTP/2 connection opened for the same
// hostname and port. An https-only policy rejects the http request that would
// open that connection. Go's default client leaves unencrypted HTTP/2 disabled.
//
// # Denials
//
// The policy returns a [*Denial] when it blocks a request or dial. A denial
// from the dialer is wrapped in a [*net.OpError]. A denial from the
// RoundTripper is returned directly. [errors.As] extracts it through
// [*net.OpError] and the [*url.Error] returned by [http.Client.Do], and
// errors.Is(err, [ErrDenied]) identifies a denial. [Denial.Reason] identifies
// the rule the destination violated. An address denial includes the address,
// class, and port. A scheme denial includes the URL. [Denial.Error] redacts
// URL passwords, query parameter values, and fragments. The [*url.Error]
// returned by [http.Client.Do] retains query parameter values and fragments in
// [url.Error.URL]; [RedactURL] redacts a URL string.
//
// A denied dial can coincide with an idle connection becoming available.
// http.Transport may complete the request on that connection and discard the
// dial error.
//
// # Rollout
//
// [ReportOnly] allows requests and dials to continue after class or scheme
// denials. [OnDenial] receives those denials for logging or other reporting.
// Direct requests that reuse a connection skip the dial checks; see [OnDenial]
// for reporting behavior.
package callscreen
