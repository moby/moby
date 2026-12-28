# callscreen

callscreen is a Go library that limits the destinations an outbound HTTP
client can reach. It wraps an `*http.Transport` and checks each request's
scheme, and the IP address of each direct-dialed connection, against a policy
that permits public addresses over `https`, optionally extended by a target
URL.

A server can send the client to other destinations through a redirect, a DNS
answer that resolves to an internal address, or a URL in a response that the
application then requests. callscreen checks every request sent through the
wrapped transport, including each redirect that `http.Client` follows, and
checks each address the dialer attempts for a DNS name immediately before it
connects. A URL the application reads from a response is checked when the
application requests it through the wrapped client.

## Rules

A policy created with `New()` permits only public addresses over `https`.
Passing `WithTarget` extends the baseline with the target URL's address class
and scheme.

**Address class.** callscreen classifies every IP address as one of public,
private, loopback, link-local, carrier NAT, metadata, testing, or reserved.
Without a target, the baseline permits only public addresses. With a target, it
permits public addresses and the target's address class. A target of
`http://127.0.0.1:5000` permits public and loopback addresses. For a hostname
target, the policy records the peer's address class on the first direct request
to that hostname that receives an HTTP response. Until then, the policy permits
only public addresses for other hosts.

**Scheme.** Without a target, or with an `https` target, the policy permits
only `https` requests. An `http` target permits `http` and `https` requests.
The policy denies every other scheme.

## Install

```sh
go get github.com/containerd/callscreen
```

callscreen requires Go 1.25.0 or later.

## Usage

Build a policy with `New` (optionally passing `WithTarget`), wrap an
`*http.Transport`, and use the result as the client's transport:

```go
package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/containerd/callscreen"
)

func main() {
	p, err := callscreen.New(callscreen.WithTarget("https://registry.example.com"))
	if err != nil {
		log.Fatal(err)
	}
	rt, err := p.Wrap(&http.Transport{})
	if err != nil {
		log.Fatal(err)
	}
	client := &http.Client{Transport: rt}

	// The policy denies the cloud metadata address before connecting.
	_, err = client.Get("https://169.254.169.254/latest/meta-data/")
	fmt.Println(errors.Is(err, callscreen.ErrDenied))
}
```

### Detecting a denial

A denied request returns an error that matches `callscreen.ErrDenied` with
`errors.Is`. Use `errors.As` to get the `*callscreen.Denial`. Its `Reason` is
`ReasonClass` or `ReasonScheme`. For an address denial, it also holds the
address, its class, and the port:

```go
resp, err := client.Get(u)
var d *callscreen.Denial
if errors.As(err, &d) {
	fmt.Println(d) // callscreen: blocked 10.0.0.5 port 443 (private): class not permitted
	return
}
if err != nil {
	log.Fatal(err)
}
defer resp.Body.Close()
```

### Report-only rollout

`ReportOnly` lets requests and dials proceed after a denial. `OnDenial`
receives each denial. Together they let an application log which requests the
policy would deny before it denies them:

```go
p, err := callscreen.New(
	callscreen.WithTarget("https://registry.example.com"),
	callscreen.ReportOnly(),
	callscreen.OnDenial(func(ctx context.Context, d *callscreen.Denial) {
		log.Printf("callscreen would deny: %v", d)
	}),
)
```

`OnDenial` reports an address when the client dials it. In report-only mode,
a connection opened to a denied address is reused without another report.

### Transports with a custom dialer

`Wrap` returns an error for a transport with `DialContext` or `Dial` set,
unless the policy was built with `WithDialer`. A clone of
`http.DefaultTransport` has `DialContext` set. Pass the `*net.Dialer` whose
settings the wrapped transport should use. It dials through the policy's copy
of that dialer:

```go
base := http.DefaultTransport.(*http.Transport).Clone()
// The dial settings of http.DefaultTransport.
dialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
p, err := callscreen.New(
	callscreen.WithTarget("https://registry.example.com"),
	callscreen.WithDialer(dialer),
)
if err != nil {
	log.Fatal(err)
}
rt, err := p.Wrap(base)
if err != nil {
	log.Fatal(err)
}
client := &http.Client{Transport: rt}
```

`Wrap` uses the `Proxy` function of the transport it receives. A clone of
`http.DefaultTransport` has
[`http.ProxyFromEnvironment`](https://pkg.go.dev/net/http#ProxyFromEnvironment)
as its `Proxy` function, so a proxy set in the environment can receive the
client's requests. Address checks are only applied for directly-dialed
connections. Proxied requests do not receive the same check. If your
application intends to support `http.ProxyFromEnvironment`, users should be
aware that their proxy will need to enforce network policy itself. To apply
the address checks to every request, set the transport's `Proxy` field to nil
before calling `Wrap`:

```go
base.Proxy = nil
```

## Limits

- The policy applies only to requests sent through the RoundTripper that
  `Wrap` returns. callscreen does not install itself on `http.DefaultTransport`
  or other global clients.
- Address checks apply to whole classes and ignore the port. Permitting
  `private`, for example from a target in `10.0.0.0/8`, allows direct
  connections across every prefix in that class (including `10.0.0.0/8`,
  `192.168.0.0/16`, and `fec0::/10`). Other non-public classes such as
  `loopback` remain denied.
- Address classification unwraps the well-known NAT64 prefix (`64:ff9b::/96`).
  A network-specific NAT64 prefix ([RFC 6052 section
  3.4](https://www.rfc-editor.org/rfc/rfc6052.html#section-3.4)) is classified
  by its IPv6 prefix and can translate to an IPv4 destination in a different
  class. A deployment using such a prefix should enforce destination
  restrictions at its translator.
- For a hostname target, the policy learns the target's address class from the
  first direct request that receives an HTTP response. Two concurrent requests
  to the target can send data to different peers before one response
  establishes the class. A later `ErrDenied` on the other response can follow
  delivery of the request.
- A request that the transport's `Proxy` function sends to a proxy receives
  the scheme check only. The policy does not check the proxy's address or the
  destination's address. With a custom `Proxy` function, callscreen calls it
  for each request. A proxied HTTP/2 request can reuse a tunnel opened through
  a previously selected proxy for the same host and port.
- When a DNS name has records for both permitted and denied addresses, the
  dialer tries each address in order and can connect to a permitted one.
- `Wrap` accepts only a non-nil `*http.Transport`. Apply `http.RoundTripper`
  decorators such as `otelhttp.NewTransport` to the `http.RoundTripper`
  returned by `Wrap`.
- The `http.RoundTripper` returned by `Wrap` implements `CloseIdleConnections`
  to close idle connections in its cloned pools.
  `http.Client.CloseIdleConnections` calls it when it is the client's transport
  or when a wrapping `RoundTripper` forwards the call. Calling
  `CloseIdleConnections` on the original `*http.Transport` does not close
  connections in the clones.
- `Wrap` returns an error for a transport with `DialTLSContext` or `DialTLS`
  set, or for a transport with caller-supplied `TLSNextProto` handlers, such as
  one set up by `golang.org/x/net/http2.ConfigureTransport`. For HTTP/2, use
  net/http's built-in support: HTTP/2 is on for a transport without a custom
  dialer or TLS config, and a transport with one needs `ForceAttemptHTTP2` set
  to true or HTTP/2 in its `Protocols` field.
- In Go 1.27.0, when the policy permits `http` and the caller enables
  unencrypted HTTP/2 with HTTP/1 disabled, an `https` request can reuse a
  cleartext connection opened for the same hostname and port. An `https`-only
  policy rejects the `http` request that would open that connection. Go's
  default client leaves cleartext HTTP/2 disabled.
- `Denial.Error` redacts URL passwords, query parameter values, and fragments.
  The `*url.Error` returned by `http.Client.Do` retains query parameter values
  and fragments in `url.Error.URL`; `RedactURL` redacts a URL string.

The [package documentation](https://pkg.go.dev/github.com/containerd/callscreen)
covers the full behavior.

## Project details

**callscreen** is a containerd sub-project, licensed under the [Apache 2.0 license](./LICENSE).
As a containerd sub-project, you will find the:
 * [Project governance](https://github.com/containerd/project/blob/main/GOVERNANCE.md),
 * [Maintainers](https://github.com/containerd/project/blob/main/MAINTAINERS),
 * and [Contributing guidelines](https://github.com/containerd/project/blob/main/CONTRIBUTING.md)

information in our [`containerd/project`](https://github.com/containerd/project) repository.
