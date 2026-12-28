package convert

import (
	"net/netip"
	"testing"
	"time"

	gogotypes "github.com/gogo/protobuf/types"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/moby/moby/api/types/network"
	swarmapi "github.com/moby/swarmkit/v2/api"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestNetworkConvertBasicNetworkFromGRPCCreatedAt(t *testing.T) {
	expected, err := time.Parse("Jan 2, 2006 at 3:04pm (MST)", "Jan 10, 2018 at 7:54pm (PST)")
	if err != nil {
		t.Fatal(err)
	}
	createdAt, err := gogotypes.TimestampProto(expected)
	if err != nil {
		t.Fatal(err)
	}

	nw := swarmapi.Network{
		Meta: swarmapi.Meta{
			Version: swarmapi.Version{
				Index: 1,
			},
			CreatedAt: createdAt,
		},
	}

	n := BasicNetworkFromGRPC(nw)
	if !n.Created.Equal(expected) {
		t.Fatalf("expected time %s; received %s", expected, n.Created)
	}
}

func TestBasicNetworkCreateToGRPCIPAMAuxAddress(t *testing.T) {
	tests := []struct {
		name     string
		configs  []network.IPAMConfig
		expected []*swarmapi.IPAMConfig
	}{
		{
			name: "single IPv4 aux-address",
			configs: []network.IPAMConfig{
				{
					Subnet:  netip.MustParsePrefix("192.168.10.0/24"),
					IPRange: netip.MustParsePrefix("192.168.10.128/30"),
					Gateway: netip.MustParseAddr("192.168.10.1"),
					AuxAddress: map[string]netip.Addr{
						"my-host": netip.MustParseAddr("192.168.10.128"),
					},
				},
			},
			expected: []*swarmapi.IPAMConfig{
				{
					Subnet:  "192.168.10.0/24",
					Range:   "192.168.10.128/30",
					Gateway: "192.168.10.1",
					Reserved: map[string]string{
						"my-host": "192.168.10.128",
					},
				},
			},
		},
		{
			name: "multiple IPv4, IPv4-mapped IPv6, and IPv6 aux-addresses",
			configs: []network.IPAMConfig{
				{
					Subnet:  netip.MustParsePrefix("192.168.10.0/24"),
					Gateway: netip.MustParseAddr("192.168.10.1"),
					AuxAddress: map[string]netip.Addr{
						"host-a": netip.MustParseAddr("192.168.10.10"),
						"host-b": netip.MustParseAddr("::ffff:192.168.10.11"),
					},
				},
				{
					Subnet:  netip.MustParsePrefix("2001:db8::/64"),
					IPRange: netip.MustParsePrefix("2001:db8::/80"),
					Gateway: netip.MustParseAddr("2001:db8::1"),
					AuxAddress: map[string]netip.Addr{
						"v6-host-a": netip.MustParseAddr("2001:db8::10"),
						"v6-host-b": netip.MustParseAddr("2001:db8::20"),
					},
				},
			},
			expected: []*swarmapi.IPAMConfig{
				{
					Subnet:  "192.168.10.0/24",
					Gateway: "192.168.10.1",
					Reserved: map[string]string{
						"host-a": "192.168.10.10",
						"host-b": "192.168.10.11",
					},
				},
				{
					Subnet:  "2001:db8::/64",
					Range:   "2001:db8::/80",
					Gateway: "2001:db8::1",
					Reserved: map[string]string{
						"v6-host-a": "2001:db8::10",
						"v6-host-b": "2001:db8::20",
					},
				},
			},
		},
		{
			name: "nil and empty aux-address maps",
			configs: []network.IPAMConfig{
				{
					Subnet:     netip.MustParsePrefix("10.0.0.0/24"),
					AuxAddress: nil,
				},
				{
					Subnet:     netip.MustParsePrefix("10.0.1.0/24"),
					AuxAddress: map[string]netip.Addr{},
				},
			},
			expected: []*swarmapi.IPAMConfig{
				{
					Subnet:   "10.0.0.0/24",
					Reserved: nil,
				},
				{
					Subnet:   "10.0.1.0/24",
					Reserved: nil,
				},
			},
		},
		{
			name: "invalid zero netip.Addr entries are omitted",
			configs: []network.IPAMConfig{
				{
					Subnet: netip.MustParsePrefix("10.0.2.0/24"),
					AuxAddress: map[string]netip.Addr{
						"invalid": {},
					},
				},
				{
					Subnet: netip.MustParsePrefix("10.0.3.0/24"),
					AuxAddress: map[string]netip.Addr{
						"invalid": {},
						"valid":   netip.MustParseAddr("10.0.3.5"),
					},
				},
			},
			expected: []*swarmapi.IPAMConfig{
				{
					Subnet:   "10.0.2.0/24",
					Reserved: nil,
				},
				{
					Subnet: "10.0.3.0/24",
					Reserved: map[string]string{
						"valid": "10.0.3.5",
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spec := BasicNetworkCreateToGRPC(network.CreateRequest{
				Name:   "my-overlay",
				Driver: "overlay",
				IPAM: &network.IPAM{
					Config: tc.configs,
				},
			})
			assert.Assert(t, spec.IPAM != nil)
			assert.Check(t, is.DeepEqual(spec.IPAM.Configs, tc.expected))
		})
	}
}

func TestBasicNetworkIPAMAuxAddressRoundTrip(t *testing.T) {
	enableIPv6 := true
	in := network.CreateRequest{
		Name:       "my-overlay",
		Driver:     "overlay",
		EnableIPv6: &enableIPv6,
		IPAM: &network.IPAM{
			Driver: "default",
			Config: []network.IPAMConfig{
				{
					Subnet:  netip.MustParsePrefix("192.168.10.0/24"),
					IPRange: netip.MustParsePrefix("192.168.10.128/30"),
					Gateway: netip.MustParseAddr("192.168.10.1"),
					AuxAddress: map[string]netip.Addr{
						"my-host":    netip.MustParseAddr("192.168.10.128"),
						"other-host": netip.MustParseAddr("192.168.10.129"),
					},
				},
				{
					Subnet:  netip.MustParsePrefix("2001:db8::/64"),
					IPRange: netip.MustParsePrefix("2001:db8::/80"),
					Gateway: netip.MustParseAddr("2001:db8::1"),
					AuxAddress: map[string]netip.Addr{
						"v6-host": netip.MustParseAddr("2001:db8::10"),
					},
				},
			},
		},
	}

	spec := BasicNetworkCreateToGRPC(in)
	out := BasicNetworkFromGRPC(swarmapi.Network{
		ID:   "net-id",
		Spec: spec,
		IPAM: spec.IPAM,
	})

	assert.Check(t, is.DeepEqual(out.IPAM.Config, in.IPAM.Config, cmpopts.EquateComparable(netip.Addr{}, netip.Prefix{})))
}
