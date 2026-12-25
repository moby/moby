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
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"syscall"
)

// WithDialer supplies the net.Dialer for the policy's name resolution and
// connections. Without WithDialer, the policy uses a net.Dialer with
// http.DefaultTransport's dial settings: a Timeout of 30 seconds and a
// KeepAlive of 30 seconds. New copies d when it builds the policy.
//
// Pass a dialer to change the timeout or keep-alive settings, to set a local
// address or a resolver, or to run a hook on each socket. A supplied dialer's
// Timeout and KeepAlive replace the defaults. A dialer with a zero Timeout does
// not limit a dial.
//
// Wrap requires WithDialer for a transport with DialContext or Dial set because
// a function value does not expose its dialer settings. The RoundTripper from
// Wrap dials through the policy's copy of d and never calls the transport's
// DialContext or Dial.
//
// Immediately before each connect to a destination, the policy's
// ControlContext hook checks the address and then runs d's ControlContext or
// Control hook. d's hook runs for permitted addresses, and d does not connect
// to an address the policy's hook rejects. When a TCP dial's host resolves to
// multiple IP addresses, d tries each in order until one succeeds (see
// [net.Dial]). If the policy's hook rejects every attempt, the dial returns a
// *net.OpError that wraps a *Denial. In report-only mode, d's hook also runs
// for addresses outside the permitted classes, and d connects to them. Use
// OnDenial to observe denials.
//
// Connections to a proxy use d's settings and run d's hook. The proxy address
// is exempt from policy checks.
func WithDialer(d *net.Dialer) Option {
	return func(c *config) error {
		if d == nil {
			return errors.New("callscreen: WithDialer: nil dialer")
		}
		cp := *d
		c.dialer = &cp
		return nil
	}
}

// dialContext dials a direct request through the policy's dialer. It passes the
// host to net.Dialer to preserve its RFC 6555 behavior. ControlContext checks
// each candidate address immediately before connect, including an address
// literal. On a dial to an unrecorded hostname target, if veto bypassed the
// pre-connect check, dialContext wraps the connection in a targetConn for
// finishTargetRequest.
//
// An address that is not host:port, such as ":80" or a Unix socket path, is an
// error.
func (p *Policy) dialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(address)
	// net.SplitHostPort accepts ":port" with an empty host. net.Dialer
	// connects ":port" to loopback on Linux and macOS.
	if err != nil || host == "" {
		return nil, fmt.Errorf("callscreen: DialContext: address %q is not host:port", address)
	}
	var td *targetDial
	if p.targetID.name != "" && p.isTarget(host) && !p.isRecorded() {
		ctx, td = withTargetDial(ctx, p)
	} else if targetDialFromContext(ctx) != nil {
		ctx = withoutTargetDial(ctx)
	}
	d := p.dialer
	if d == nil {
		// A zero Policy permits no address class. This dialer refuses
		// every address.
		d = &net.Dialer{ControlContext: p.controlContext()}
	}
	conn, err := d.DialContext(ctx, network, address)
	if err != nil {
		return nil, err
	}
	if td != nil {
		if ap, ok := peerAddrPort(conn.RemoteAddr()); ok {
			p.mu.Lock()
			attempt := td.attemptForPeer(ap.Addr())
			p.mu.Unlock()
			if attempt.bypassed {
				return &targetConn{
					Conn:     conn,
					policy:   p,
					dialAddr: attempt.addr,
					peerAddr: ap.Addr(),
					port:     int(ap.Port()),
					class:    Classify(ap.Addr()),
				}, nil
			}
		}
	}
	return conn, nil
}

// peerAddrPort extracts an IP address and port from a connected peer's net.Addr.
func peerAddrPort(addr net.Addr) (netip.AddrPort, bool) {
	if addr == nil {
		return netip.AddrPort{}, false
	}
	if ap, err := netip.ParseAddrPort(addr.String()); err == nil {
		return ap, true
	}
	if p, ok := addr.(interface{ AddrPort() netip.AddrPort }); ok {
		ap := p.AddrPort()
		return ap, ap.IsValid()
	}
	return netip.AddrPort{}, false
}

// controlContext returns a hook that checks the address before calling the
// caller's ControlContext or Control hook. net.Dialer calls it for each
// candidate address immediately before connect, including both address
// families in an RFC 6555 race.
//
// The hook returns an error directly for an unparseable address parameter
// without calling decide or the caller's hook. decide reports class denials
// in report-only mode and permits the caller's hook to run.
func (p *Policy) controlContext() func(context.Context, string, string, syscall.RawConn) error {
	callerContext := p.callerControlContext
	callerPlain := p.callerControl
	return func(ctx context.Context, network, address string, c syscall.RawConn) error {
		denial, err := p.veto(ctx, address)
		if err != nil {
			return err
		}
		if d := p.decide(ctx, denial); d != nil {
			return d
		}
		switch {
		case callerContext != nil:
			return callerContext(ctx, network, address, c)
		case callerPlain != nil:
			return callerPlain(network, address, c)
		}
		return nil
	}
}

// veto checks a candidate address. It returns a denial and a nil error if the
// address is refused, (nil, nil) if it is permitted, or a nil denial and an
// error if address cannot be parsed. On a target dial, veto permits the
// candidate when the policy has a baseline and the target does not have a
// recorded class. net.Dialer can then try each resolved address until one
// connects.
func (p *Policy) veto(ctx context.Context, address string) (*Denial, error) {
	ap, err := parseControlAddr(address)
	if err != nil {
		return nil, fmt.Errorf("callscreen: ControlContext: invalid address %q", address)
	}
	addr := ap.Addr()
	if td := targetDialFromContext(ctx); td != nil && td.policy == p {
		bypass := func() bool {
			p.mu.Lock()
			defer p.mu.Unlock()
			bypass := p.classes != 0 && p.targetID.name != "" && p.recorded == 0
			td.recordAttempt(addr, bypass)
			return bypass
		}()
		if bypass {
			return nil, nil
		}
	}
	// The dialer receives an address. This check omits the URL scheme.
	return p.check(nil, addr, int(ap.Port())), nil
}

// parseControlAddr parses an address passed to ControlContext into a
// netip.AddrPort.
//
// Go's net.TCPAddr.String formats a zoned IPv4-mapped IPv6 address as an
// unbracketed IPv4 address with a zone, such as "169.254.169.254%x:80"
// for "[::ffff:169.254.169.254%x]:80". netip.ParseAddrPort rejects zones
// on IPv4 addresses. The fallback strips the zone and parses the IPv4
// address and port.
func parseControlAddr(address string) (netip.AddrPort, error) {
	if ap, err := netip.ParseAddrPort(address); err == nil {
		return ap, nil
	}
	host, portStr, err := net.SplitHostPort(address)
	if err != nil {
		return netip.AddrPort{}, err
	}
	base, zone, ok := strings.Cut(host, "%")
	if !ok || zone == "" {
		return netip.AddrPort{}, fmt.Errorf("invalid address %q", address)
	}
	addr, err := netip.ParseAddr(base)
	if err != nil || !addr.Is4() {
		return netip.AddrPort{}, fmt.Errorf("invalid address %q", address)
	}
	port, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil {
		return netip.AddrPort{}, err
	}
	return netip.AddrPortFrom(addr, uint16(port)), nil
}
