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
	"net/netip"
	"slices"
)

// Class is the category of an address. Every valid address has exactly one
// class.
type Class int

// The address classes start at one. Zero marks a destination without an
// address, such as a scheme violation. [Classify] unwraps embedded IPv4
// addresses before matching these prefixes.
const (
	// ClassPublic covers valid addresses outside the other classes,
	// including 192.0.0.9/32 and 192.0.0.10/32 within 192.0.0.0/24 and
	// 2001:1::1/128, 2001:1::2/128, 2001:1::3/128, 2001:3::/32,
	// 2001:4:112::/48, 2001:20::/28, and 2001:30::/28 within 2001::/23.
	ClassPublic Class = iota + 1

	// ClassPrivate covers private and site-local networks: 10.0.0.0/8,
	// 172.16.0.0/12, 192.168.0.0/16, fc00::/7 (excluding fd00:42::42/128,
	// fd00:c1::a9fe:a9fe/128, fd00:ec2::23/128, fd00:ec2::254/128,
	// fd00:a9fe:a9fe::1/128, and fd20:ce::254/128 in [ClassMetadata]), and
	// fec0::/10.
	ClassPrivate

	// ClassLoopback covers loopback and unspecified addresses: 127.0.0.0/8,
	// 0.0.0.0/8, ::1/128, and ::/128.
	ClassLoopback

	// ClassLinkLocal covers link-local unicast addresses: 169.254.0.0/16
	// (excluding 169.254.0.23/32, 169.254.42.42/32, 169.254.169.252/32,
	// 169.254.169.254/32, 169.254.170.2/32, and 169.254.170.23/32 in
	// [ClassMetadata]) and fe80::/10 (excluding fe80::a9fe:a9fe/128 in
	// [ClassMetadata]).
	ClassLinkLocal

	// ClassCarrierNAT covers shared carrier-NAT space: 100.64.0.0/10
	// (excluding 100.100.100.200/32 in [ClassMetadata]).
	ClassCarrierNAT

	// ClassMetadata covers cloud instance metadata and container and pod
	// credential endpoints: 169.254.0.23/32, 169.254.42.42/32,
	// 169.254.169.252/32, 169.254.169.254/32, 169.254.170.2/32,
	// 169.254.170.23/32, 168.63.129.16/32, 100.100.100.200/32,
	// 192.0.0.192/32, fd00:42::42/128, fd00:c1::a9fe:a9fe/128,
	// fd00:ec2::23/128, fd00:ec2::254/128, fd00:a9fe:a9fe::1/128,
	// fd20:ce::254/128, and fe80::a9fe:a9fe/128.
	ClassMetadata

	// ClassTesting covers documentation and benchmarking prefixes:
	// 192.0.2.0/24, 198.51.100.0/24, 203.0.113.0/24, 198.18.0.0/15,
	// 2001:db8::/32, 3fff::/20, and 2001:2::/48.
	ClassTesting

	// ClassReserved covers multicast, broadcast, and other reserved or
	// special-purpose prefixes: 192.0.0.0/24 (excluding 192.0.0.9/32 and
	// 192.0.0.10/32 in [ClassPublic] and 192.0.0.192/32 in [ClassMetadata]),
	// 192.88.99.2/32, 224.0.0.0/4, 240.0.0.0/4, 255.255.255.255/32, ::/96
	// (excluding ::/128 and ::1/128 in [ClassLoopback]), ::ffff:0:0:0/96,
	// 64:ff9b:1::/48, 100::/64, 100:0:0:1::/64, 2001::/23 (excluding
	// 2001:2::/48 in [ClassTesting] and the [ClassPublic] prefixes above),
	// 5f00::/16, and ff00::/8.
	ClassReserved
)

// String returns the name of the class, or "unknown" for an undefined class.
func (c Class) String() string {
	switch c {
	case ClassPublic:
		return "public"
	case ClassPrivate:
		return "private"
	case ClassLoopback:
		return "loopback"
	case ClassLinkLocal:
		return "link-local"
	case ClassCarrierNAT:
		return "carrier-nat"
	case ClassMetadata:
		return "metadata"
	case ClassTesting:
		return "testing"
	case ClassReserved:
		return "reserved"
	}
	return "unknown"
}

// These IPv6 prefixes encode IPv4 addresses. Classify uses the embedded
// IPv4 address to determine the class.
var (
	prefixIPv4Mapped = netip.MustParsePrefix("::ffff:0:0/96") // RFC 4291 section 2.5.5.2
	prefixNAT64      = netip.MustParsePrefix("64:ff9b::/96")  // RFC 6052
	prefix6to4       = netip.MustParsePrefix("2002::/16")     // RFC 3056
)

// classEntry associates a prefix with a class. A longer matching prefix
// takes precedence.
type classEntry struct {
	prefix netip.Prefix
	class  Class
}

// ipv4Table and ipv6Table list address prefixes with their classes. init sorts
// each table by decreasing prefix length for longest-prefix matching. Addresses
// outside these prefixes are public. Explicit public entries override the
// reserved class within 192.0.0.0/24 and 2001::/23.
var (
	ipv4Table = []classEntry{
		// RFC 1918 defines these private address ranges.
		{netip.MustParsePrefix("10.0.0.0/8"), ClassPrivate},
		{netip.MustParsePrefix("172.16.0.0/12"), ClassPrivate},
		{netip.MustParsePrefix("192.168.0.0/16"), ClassPrivate},

		// This policy classifies the unspecified address as loopback.
		{netip.MustParsePrefix("127.0.0.0/8"), ClassLoopback}, // RFC 1122 section 3.2.1.3
		{netip.MustParsePrefix("0.0.0.0/8"), ClassLoopback},   // RFC 791 section 3.2, "this network"

		// RFC 3927 defines IPv4 link-local addresses.
		{netip.MustParsePrefix("169.254.0.0/16"), ClassLinkLocal},

		// RFC 6598 defines shared address space for carrier NAT.
		{netip.MustParsePrefix("100.64.0.0/10"), ClassCarrierNAT},

		// Provider documentation identifies these metadata endpoints
		// (checked 2026-08-23).
		{netip.MustParsePrefix("169.254.169.254/32"), ClassMetadata}, // AWS EC2, Google Compute Engine, Oracle Cloud Infrastructure
		{netip.MustParsePrefix("168.63.129.16/32"), ClassMetadata},   // Azure platform channel, ordinary public space
		{netip.MustParsePrefix("100.100.100.200/32"), ClassMetadata}, // Alibaba Cloud ECS
		{netip.MustParsePrefix("192.0.0.192/32"), ClassMetadata},     // Oracle Cloud Infrastructure Compute Classic
		{netip.MustParsePrefix("169.254.170.23/32"), ClassMetadata},  // AWS EKS Pod Identity Agent
		{netip.MustParsePrefix("169.254.170.2/32"), ClassMetadata},   // AWS ECS Task Metadata
		{netip.MustParsePrefix("169.254.0.23/32"), ClassMetadata},    // Tencent Cloud CVM IMDS
		{netip.MustParsePrefix("169.254.42.42/32"), ClassMetadata},   // Scaleway IMDS
		{netip.MustParsePrefix("169.254.169.252/32"), ClassMetadata}, // GKE metadata server (https://docs.cloud.google.com/kubernetes-engine/docs/how-to/network-policy#network-policy-and-workload-identity)

		{netip.MustParsePrefix("192.0.2.0/24"), ClassTesting},    // RFC 5737 TEST-NET-1
		{netip.MustParsePrefix("198.51.100.0/24"), ClassTesting}, // RFC 5737 TEST-NET-2
		{netip.MustParsePrefix("203.0.113.0/24"), ClassTesting},  // RFC 5737 TEST-NET-3
		{netip.MustParsePrefix("198.18.0.0/15"), ClassTesting},   // RFC 2544 benchmarking

		{netip.MustParsePrefix("224.0.0.0/4"), ClassReserved},        // RFC 5771 multicast
		{netip.MustParsePrefix("240.0.0.0/4"), ClassReserved},        // RFC 1112 section 4 reserved
		{netip.MustParsePrefix("255.255.255.255/32"), ClassReserved}, // RFC 919 section 7 limited broadcast
		{netip.MustParsePrefix("192.0.0.0/24"), ClassReserved},       // RFC 6890 IETF protocol assignments
		{netip.MustParsePrefix("192.88.99.2/32"), ClassReserved},     // RFC 6751 6a44 relay anycast

		// These globally reachable prefixes override 192.0.0.0/24.
		{netip.MustParsePrefix("192.0.0.9/32"), ClassPublic},  // RFC 7723 Port Control Protocol anycast
		{netip.MustParsePrefix("192.0.0.10/32"), ClassPublic}, // RFC 8155 TURN anycast
	}

	ipv6Table = []classEntry{
		{netip.MustParsePrefix("fc00::/7"), ClassPrivate},  // RFC 4193 unique local
		{netip.MustParsePrefix("fec0::/10"), ClassPrivate}, // RFC 3879 deprecated site-local

		// This policy classifies the unspecified address as loopback.
		{netip.MustParsePrefix("::1/128"), ClassLoopback}, // RFC 4291 section 2.5.3
		{netip.MustParsePrefix("::/128"), ClassLoopback},  // RFC 4291 section 2.5.2 unspecified

		// RFC 4291 section 2.5.6 defines IPv6 link-local addresses.
		{netip.MustParsePrefix("fe80::/10"), ClassLinkLocal},

		// Provider documentation identifies these metadata endpoints
		// (checked 2026-08-23).
		{netip.MustParsePrefix("fd00:ec2::254/128"), ClassMetadata},      // AWS EC2 over IPv6
		{netip.MustParsePrefix("fd20:ce::254/128"), ClassMetadata},       // Google Compute Engine over IPv6
		{netip.MustParsePrefix("fd00:ec2::23/128"), ClassMetadata},       // AWS EKS Pod Identity Agent over IPv6
		{netip.MustParsePrefix("fd00:42::42/128"), ClassMetadata},        // Scaleway IMDS over IPv6
		{netip.MustParsePrefix("fd00:c1::a9fe:a9fe/128"), ClassMetadata}, // Oracle Cloud IPv6-only VNICs (https://docs.oracle.com/en-us/iaas/Content/Compute/Tasks/gettingmetadata.htm)
		{netip.MustParsePrefix("fd00:a9fe:a9fe::1/128"), ClassMetadata},  // Akamai Linode (https://techdocs.akamai.com/cloud-computing/docs/metadata-service-api)
		{netip.MustParsePrefix("fe80::a9fe:a9fe/128"), ClassMetadata},    // Akamai Linode (https://techdocs.akamai.com/cloud-computing/docs/metadata-service-api) and OpenStack Nova (https://docs.openstack.org/nova/2026.2/admin/metadata-service.html)

		{netip.MustParsePrefix("2001:db8::/32"), ClassTesting}, // RFC 3849 documentation
		{netip.MustParsePrefix("3fff::/20"), ClassTesting},     // RFC 9637 documentation
		{netip.MustParsePrefix("2001:2::/48"), ClassTesting},   // RFC 5180 benchmarking

		{netip.MustParsePrefix("ff00::/8"), ClassReserved},       // RFC 4291 section 2.7 multicast
		{netip.MustParsePrefix("2001::/23"), ClassReserved},      // RFC 2928 IETF protocol assignments
		{netip.MustParsePrefix("100::/64"), ClassReserved},       // RFC 6666 discard-only
		{netip.MustParsePrefix("100:0:0:1::/64"), ClassReserved}, // RFC 9780 dummy prefix
		{netip.MustParsePrefix("5f00::/16"), ClassReserved},      // RFC 9602 segment routing SIDs
		{netip.MustParsePrefix("64:ff9b:1::/48"), ClassReserved}, // RFC 8215 local-use IPv4/IPv6 translation

		{netip.MustParsePrefix("::/96"), ClassReserved},           // RFC 4291 section 2.5.5.1 IPv4-compatible
		{netip.MustParsePrefix("::ffff:0:0:0/96"), ClassReserved}, // RFC 2765 section 2.1 IPv4-translated

		// These globally reachable prefixes override 2001::/23.
		{netip.MustParsePrefix("2001:1::1/128"), ClassPublic},   // RFC 7723 Port Control Protocol anycast
		{netip.MustParsePrefix("2001:1::2/128"), ClassPublic},   // RFC 8155 TURN anycast
		{netip.MustParsePrefix("2001:1::3/128"), ClassPublic},   // RFC 9665 DNS service registration protocol anycast
		{netip.MustParsePrefix("2001:3::/32"), ClassPublic},     // RFC 7450 automatic multicast tunneling
		{netip.MustParsePrefix("2001:4:112::/48"), ClassPublic}, // RFC 7535 AS112-v6
		{netip.MustParsePrefix("2001:20::/28"), ClassPublic},    // RFC 7343 ORCHIDv2
		{netip.MustParsePrefix("2001:30::/28"), ClassPublic},    // RFC 9374 drone remote ID entity tags
	}
)

func init() {
	byLengthDescending := func(a, b classEntry) int {
		return b.prefix.Bits() - a.prefix.Bits()
	}
	slices.SortStableFunc(ipv4Table, byLengthDescending)
	slices.SortStableFunc(ipv6Table, byLengthDescending)
}

// Classify reports which class addr belongs to. It ignores any IPv6 zone and
// classifies IPv4-mapped (::ffff:0:0/96), NAT64 (64:ff9b::/96), and 6to4
// (2002::/16) addresses by their embedded IPv4 address. An address that
// matches none of the classified prefixes is public. Classify returns Class(0)
// for an invalid addr, including the zero Addr.
func Classify(addr netip.Addr) Class {
	if !addr.IsValid() {
		return Class(0)
	}
	// netip.Prefix.Contains rejects zoned addresses. Classification depends
	// on the address alone.
	addr = addr.WithZone("")
	addr = unwrapEmbedded(addr)

	table := ipv6Table
	if addr.Is4() {
		table = ipv4Table
	}
	for _, e := range table {
		if e.prefix.Contains(addr) {
			return e.class
		}
	}
	return ClassPublic
}

// unwrapEmbedded extracts IPv4 from IPv4-mapped addresses, 64:ff9b::/96,
// and 6to4 addresses. It returns other addresses unchanged. addr must be valid.
func unwrapEmbedded(addr netip.Addr) netip.Addr {
	if addr.Is4() {
		return addr
	}
	if prefixIPv4Mapped.Contains(addr) {
		return addr.Unmap()
	}
	b := addr.As16()
	switch {
	case prefixNAT64.Contains(addr):
		return netip.AddrFrom4([4]byte(b[12:16]))
	case prefix6to4.Contains(addr):
		return netip.AddrFrom4([4]byte(b[2:6]))
	}
	return addr
}
