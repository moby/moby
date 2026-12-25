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
	"net/netip"
	"net/url"
	"sync"
	"syscall"
	"time"
)

// classSet is a bitmask of address classes, with bit c-1 representing class c.
type classSet uint64

// bit returns the set containing only c. c must be a defined class.
func bit(c Class) classSet { return 1 << (c - 1) }

// has reports whether c is in the set.
func (s classSet) has(c Class) bool { return s&bit(c) != 0 }

// A Policy checks destination addresses and URL schemes against a baseline
// of public addresses over https, optionally extended by a target.
//
// A Policy must be created with [New] and must not be copied by value.
// Callers can share the *Policy returned by [New] across multiple transports
// or clients, or call [New] for each independent policy.
type Policy struct {
	// self points to the Policy returned by New. Wrap rejects a nil,
	// zero-value, or value-copied Policy.
	self *Policy

	// classes is the configured baseline: ClassPublic. Only New sets it,
	// so a zero Policy permits no class.
	classes classSet

	// scheme is the target's scheme ("https" or "http"), or "" when no target
	// is set. Only "http" permits http requests.
	scheme string

	// target is the caller-supplied target URL, or nil when WithTarget is
	// omitted. Its scheme sets scheme.
	target *url.URL

	// targetID identifies requests and dials to the target.
	targetID targetID

	// mu guards recorded and targetDial.attempts.
	mu sync.Mutex

	// recorded contains the derived classes of the target. For an
	// address-literal target, New sets it from the class of the address. For a
	// hostname target, it is set from the peer's address class on the first
	// direct request to the target that receives an HTTP response, and it is
	// empty until then. The permitted set is classes plus recorded.
	recorded classSet

	// dialer is a non-nil copy of the configured dialer. The caller's
	// control hooks are saved in callerControlContext and callerControl
	// to run after the policy check.
	dialer               *net.Dialer
	callerControlContext func(context.Context, string, string, syscall.RawConn) error
	callerControl        func(string, string, syscall.RawConn) error

	// proxyDialer connects to proxies using the caller's dial settings and
	// control hooks. Proxy addresses are exempt from policy checks.
	proxyDialer *net.Dialer

	// reportOnly permits policy violations.
	reportOnly bool

	// onDenial is the optional callback invoked by decide on the goroutine
	// making the request or dial.
	onDenial func(context.Context, *Denial)

	// dialerSupplied records whether WithDialer supplied the dial settings.
	// Wrap requires it to replace an existing transport dial function.
	dialerSupplied bool
}

// New builds a Policy and returns an error if any option is invalid.
// Omitting WithTarget permits only ClassPublic over https.
func New(opts ...Option) (*Policy, error) {
	var c config
	for _, opt := range opts {
		if err := opt(&c); err != nil {
			return nil, err
		}
	}
	p := &Policy{
		classes: bit(ClassPublic),
	}
	if c.target != nil {
		p.scheme = c.target.Scheme
		p.target = c.target
		p.targetID = newTargetID(c.target)
		if p.targetID.addr.IsValid() {
			// An address literal can be classified at construction.
			p.recorded = bit(Classify(p.targetID.addr))
		}
	}
	p.dialer = c.dialer
	p.dialerSupplied = c.dialer != nil
	if p.dialer == nil {
		// http.DefaultTransport dials with these settings.
		p.dialer = &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	}
	p.callerControlContext, p.dialer.ControlContext = p.dialer.ControlContext, nil
	p.callerControl, p.dialer.Control = p.dialer.Control, nil
	p.reportOnly = c.reportOnly
	p.onDenial = c.onDenial
	// Proxy connections retain the caller's control hooks and bypass the
	// policy check.
	proxyDialer := *p.dialer
	proxyDialer.ControlContext = p.callerControlContext
	proxyDialer.Control = p.callerControl
	p.proxyDialer = &proxyDialer
	// ControlContext checks the policy immediately before connect, then
	// runs the caller's control hooks.
	p.dialer.ControlContext = p.controlContext()
	p.self = p
	return p, nil
}

// check returns nil for a permitted destination or a Denial for a policy
// violation. A nil u skips the scheme check. An invalid addr skips address
// checks.
//
// Callers pass check's result to decide to apply report-only mode and invoke
// the denial callback.
func (p *Policy) check(u *url.URL, addr netip.Addr, port int) *Denial {
	class := Classify(addr)
	deny := func(r Reason) *Denial {
		return &Denial{URL: copyURL(u), Addr: addr, Port: port, Class: class, Reason: r}
	}
	if addr.IsValid() && !p.permitted().has(class) {
		return deny(ReasonClass)
	}
	if u != nil && !p.schemePermitted(u.Scheme) {
		return deny(ReasonScheme)
	}
	return nil
}

// schemePermitted reports whether the policy permits scheme. It permits https
// always and http only with an http baseline.
func (p *Policy) schemePermitted(scheme string) bool {
	switch scheme {
	case "https":
		return true
	case "http":
		return p.scheme == "http"
	}
	return false
}

// normalize removes the zone and extracts IPv4 from IPv4-mapped addresses,
// 64:ff9b::/96, and 6to4 addresses. An invalid address is returned unchanged.
func normalize(addr netip.Addr) netip.Addr {
	if !addr.IsValid() {
		return addr
	}
	return unwrapEmbedded(addr.WithZone(""))
}
