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
	"net"
	"net/netip"
	"net/url"
	"sync/atomic"
	"unicode"

	"golang.org/x/net/idna"
)

// targetID identifies the target for class recording.
type targetID struct {
	// addr is the normalized address of an address-literal target.
	addr netip.Addr

	// name is the target hostname converted by toASCII and ASCII-lowercased.
	// A trailing DNS root dot is preserved.
	name string
}

// newTargetID returns the identity of the target URL u.
func newTargetID(u *url.URL) targetID {
	host := toASCII(u.Hostname())
	if addr, err := netip.ParseAddr(host); err == nil {
		return targetID{addr: normalize(addr)}
	}
	return targetID{name: foldName(host)}
}

// toASCII converts a non-ASCII host to Punycode with idna.Lookup, as net/http
// does before dialing. It returns host unchanged when host is ASCII or
// idna.Lookup rejects it.
func toASCII(host string) string {
	for i := 0; i < len(host); i++ {
		if host[i] > unicode.MaxASCII {
			if s, err := idna.Lookup.ToASCII(host); err == nil {
				return s
			}
			return host
		}
	}
	return host
}

// isTarget reports whether host matches the policy's target. host must omit
// the port and, for IPv6 literals, the brackets. A non-ASCII name must be
// converted by toASCII.
//
// Address literals are normalized before comparison. Names are
// ASCII-lowercased. A trailing DNS root dot is preserved: "registry.example"
// and "registry.example." are distinct. A non-ASCII target matches the Punycode
// form of its name: the target "münchen.example.com" matches the host
// "xn--mnchen-3ya.example.com".
func (p *Policy) isTarget(host string) bool {
	if addr, err := netip.ParseAddr(host); err == nil {
		return p.targetID.addr.IsValid() && normalize(addr) == p.targetID.addr
	}
	return p.targetID.name != "" && p.targetID.name == foldName(host)
}

// foldName lowercases ASCII letters for target comparison. It leaves other
// bytes, including a trailing DNS root dot, unchanged.
func foldName(name string) string {
	// Only ASCII letters are lowercased. net/http and toASCII pass a non-ASCII
	// host that idna.Lookup rejects, such as one containing "_", through with
	// its raw bytes. strings.ToLower would map some non-ASCII letters in such a
	// host to ASCII ones (U+212A KELVIN SIGN to "k"), so the host could match
	// an ASCII target, and its address class could be recorded as the target's
	// class and permitted.
	var b []byte
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c < 'A' || c > 'Z' {
			continue
		}
		if b == nil {
			b = []byte(name)
		}
		b[i] = c + ('a' - 'A')
	}
	if b == nil {
		return name
	}
	return string(b)
}

// permitted returns the configured classes plus the classes recorded from the
// target. Connections permitted before recording remain permitted when reused.
func (p *Policy) permitted() classSet {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.classes | p.recorded
}

// isRecorded reports whether the policy has recorded a class for the target.
func (p *Policy) isRecorded() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.recorded != 0
}

// writeDeniedError carries a *Denial from targetConn.Write to
// roundTripper.RoundTrip because net.Conn.Write does not take a
// context.Context for Policy.decide.
type writeDeniedError struct {
	denial *Denial
}

func (e *writeDeniedError) Error() string {
	return e.denial.Error()
}

// targetConn wraps a connection for which veto bypassed the pre-connect class
// check because the hostname target did not have a recorded class.
type targetConn struct {
	net.Conn
	policy    *Policy
	dialAddr  netip.Addr
	peerAddr  netip.Addr
	port      int
	class     Class
	permitted atomic.Bool
	reported  atomic.Bool
	denied    atomic.Pointer[Denial]
}

// Write checks the connection against the baseline once the target has a
// recorded class before writing to the underlying connection.
func (tc *targetConn) Write(b []byte) (int, error) {
	if !tc.permitted.Load() {
		if err := tc.checkWrite(); err != nil {
			return 0, err
		}
	}
	return tc.Conn.Write(b)
}

// checkWrite closes the underlying connection and returns a *writeDeniedError
// in enforcing mode if the target has a recorded class and tc.class is outside
// the policy's permitted set.
func (tc *targetConn) checkWrite() error {
	p := tc.policy
	if p == nil {
		return nil
	}
	p.mu.Lock()
	recorded := p.recorded
	perm := p.classes | recorded
	p.mu.Unlock()

	if recorded == 0 {
		return nil
	}
	if perm.has(tc.class) {
		tc.permitted.Store(true)
		return nil
	}
	if p.reportOnly {
		return nil
	}
	denialAddr := tc.peerAddr
	if tc.dialAddr.IsValid() {
		denialAddr = tc.dialAddr
	}
	d := &Denial{
		Addr:   denialAddr,
		Port:   tc.port,
		Class:  tc.class,
		Reason: ReasonClass,
	}
	tc.denied.CompareAndSwap(nil, d)
	_ = tc.Close()
	return &writeDeniedError{denial: d}
}

// unwrapTargetConn returns the underlying *targetConn from c, unwrapping a
// *tls.Conn if present, or nil if c was not wrapped by dialContext.
func unwrapTargetConn(c net.Conn) *targetConn {
	if tc, ok := c.(*tls.Conn); ok {
		c = tc.NetConn()
	}
	t, _ := c.(*targetConn)
	return t
}

// targetDialKey is the context key for the *targetDial carried by a dial to
// the target.
type targetDialKey struct{}

// targetAttempt records a pre-connect check in veto and whether veto bypassed
// the class check.
type targetAttempt struct {
	addr     netip.Addr
	bypassed bool
}

// targetDial tracks the latest pre-connect check for each address family in a
// dial to the target: IPv4 (0, including IPv4-mapped IPv6) and IPv6 (1).
// policy.mu guards attempts across RFC 6555 dial goroutines.
type targetDial struct {
	policy   *Policy
	attempts [2]targetAttempt
}

// withTargetDial returns a copy of ctx carrying a new targetDial bound to p.
// net.Dialer passes the dial's context values to ControlContext.
func withTargetDial(ctx context.Context, p *Policy) (context.Context, *targetDial) {
	td := &targetDial{policy: p}
	return context.WithValue(ctx, targetDialKey{}, td), td
}

// withoutTargetDial returns a copy of ctx with any inherited targetDial hidden.
func withoutTargetDial(ctx context.Context) context.Context {
	return context.WithValue(ctx, targetDialKey{}, (*targetDial)(nil))
}

// targetDialFromContext returns the targetDial stored in ctx, or nil.
func targetDialFromContext(ctx context.Context) *targetDial {
	td, _ := ctx.Value(targetDialKey{}).(*targetDial)
	return td
}

// dialLane returns the targetDial.attempts index for addr: 0 for an IPv4 or
// IPv4-mapped IPv6 address and 1 for any other address. This matches how
// net.Dialer partitions candidate addresses for RFC 6555.
func dialLane(addr netip.Addr) int {
	if addr.Unmap().Is4() {
		return 0
	}
	return 1
}

// recordAttempt records whether veto bypassed the class check for addr. The
// caller must hold p.mu.
func (td *targetDial) recordAttempt(addr netip.Addr, bypassed bool) {
	td.attempts[dialLane(addr)] = targetAttempt{addr: addr, bypassed: bypassed}
}

// attemptForPeer returns the latest pre-connect attempt for peer's dialLane
// index. The caller must hold p.mu.
func (td *targetDial) attemptForPeer(peer netip.Addr) targetAttempt {
	return td.attempts[dialLane(peer)]
}
