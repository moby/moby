package main

import (
	"net"
	"testing"
	"time"

	"golang.org/x/net/ipv4"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

// TestUDPOneSided makes sure that the conntrack entry isn't GC'd if the
// backend never writes to the UDP client.
func TestUDPOneSided(t *testing.T) {
	frontend, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	assert.NilError(t, err)
	defer frontend.Close()

	backend, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	assert.NilError(t, err)
	defer backend.Close()

	type udpMsg struct {
		data  []byte
		saddr *net.UDPAddr
	}
	msgs := make(chan udpMsg)
	go func() {
		for {
			buf := make([]byte, 1024)
			n, saddr, err := backend.ReadFromUDP(buf)
			if err != nil {
				return
			}
			msgs <- udpMsg{data: buf[:n], saddr: saddr}
		}
	}()

	proxy, err := NewUDPProxy(frontend, backend.LocalAddr().(*net.UDPAddr), ip4)
	assert.NilError(t, err)
	defer proxy.Close()

	const connTrackTimeout = 1 * time.Second
	proxy.connTrackTimeout = connTrackTimeout

	go func() {
		proxy.Run()
	}()

	client, err := net.DialUDP("udp", nil, frontend.LocalAddr().(*net.UDPAddr))
	assert.NilError(t, err)
	defer client.Close()

	var expSaddr *net.UDPAddr
	for i := range 15 {
		_, err = client.Write([]byte("hello"))
		assert.NilError(t, err)
		time.Sleep(100 * time.Millisecond)

		msg := <-msgs
		assert.Equal(t, string(msg.data), "hello")
		if i == 0 {
			expSaddr = msg.saddr
		} else {
			assert.Equal(t, msg.saddr.Port, expSaddr.Port)
		}
	}

	// The conntrack entry is checked every connTrackTimeout, but the latest
	// write might be less than connTrackTimeout ago. So we need to wait for
	// at least twice the conntrack timeout to make sure the entry is GC'd.
	time.Sleep(2 * connTrackTimeout)
	_, err = client.Write([]byte("hello"))
	assert.NilError(t, err)

	msg := <-msgs
	assert.Equal(t, string(msg.data), "hello")
	assert.Check(t, msg.saddr.Port != expSaddr.Port)
}

// startUDPEchoProxy runs a UDP proxy, listening on the IPv4 wildcard address,
// in front of an echo server. It returns the proxy's port.
func startUDPEchoProxy(t *testing.T) int {
	t.Helper()

	backend := NewEchoServer(t, "udp", "127.0.0.1:0", EchoServerOptions{})
	backend.Run()
	t.Cleanup(backend.Close)

	frontend, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero})
	assert.NilError(t, err)
	assert.NilError(t, ipv4.NewPacketConn(frontend).SetControlMessage(ipv4.FlagDst, true))

	proxy, err := NewUDPProxy(frontend, backend.LocalAddr().(*net.UDPAddr), ip4)
	assert.NilError(t, err)
	t.Cleanup(proxy.Close)
	go proxy.Run()

	return frontend.LocalAddr().(*net.UDPAddr).Port
}

// udpEcho sends a datagram to dst and returns the source address of the reply.
func udpEcho(t *testing.T, client *net.UDPConn, dst *net.UDPAddr) string {
	t.Helper()

	_, err := client.WriteToUDP([]byte("hello"), dst)
	assert.NilError(t, err)
	assert.NilError(t, client.SetReadDeadline(time.Now().Add(2*time.Second)))
	_, from, err := client.ReadFromUDP(make([]byte, 16))
	assert.NilError(t, err, "no reply to the datagram sent to %s", dst.IP)
	return from.IP.String()
}

// TestUDPBroadcastReply makes sure replies to broadcast datagrams are sent from
// a local unicast address, as a broadcast address can't be used as a source.
func TestUDPBroadcastReply(t *testing.T) {
	port := startUDPEchoProxy(t)

	for _, tc := range []struct {
		name string
		dst  net.IP
	}{
		{name: "limited broadcast", dst: net.IPv4bcast},
		{name: "subnet broadcast", dst: net.IPv4(127, 255, 255, 255)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero})
			assert.NilError(t, err)
			defer client.Close()

			from := udpEcho(t, client, &net.UDPAddr{IP: tc.dst, Port: port})
			assert.Check(t, from != tc.dst.String())
		})
	}
}

// TestUDPReplyAddressPerDestination makes sure a client using one socket to
// send to several addresses gets each reply from the matching address.
func TestUDPReplyAddressPerDestination(t *testing.T) {
	port := startUDPEchoProxy(t)

	client, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero})
	assert.NilError(t, err)
	defer client.Close()

	for i, tc := range []struct{ dst, from string }{
		{dst: "127.255.255.255", from: "127.0.0.1"},
		{dst: "127.0.0.2", from: "127.0.0.2"},
		{dst: "127.0.0.1", from: "127.0.0.1"},
		{dst: "127.0.0.2", from: "127.0.0.2"},
		{dst: "127.255.255.255", from: "127.0.0.1"},
	} {
		from := udpEcho(t, client, &net.UDPAddr{IP: net.ParseIP(tc.dst), Port: port})
		assert.Check(t, is.Equal(from, tc.from), "datagram %d, sent to %s", i, tc.dst)
	}
}

func TestReadReplyAddrFromCmsg(t *testing.T) {
	for _, ipVer := range []ipVersion{ip4, ip6} {
		addr, err := readReplyAddrFromCmsg(nil, ipVer)
		assert.NilError(t, err)
		assert.Check(t, is.Nil(addr))
	}

	// Marshal puts Src into ipi_spec_dst.
	oob := (&ipv4.ControlMessage{Src: net.IPv4(192, 0, 2, 1).To4()}).Marshal()
	addr, err := readReplyAddrFromCmsg(oob, ip4)
	assert.NilError(t, err)
	assert.Check(t, is.Equal(addr.String(), "192.0.2.1"))
}
