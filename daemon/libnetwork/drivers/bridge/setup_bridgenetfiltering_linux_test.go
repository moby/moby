//go:build linux

package bridge

import (
	"os"
	"testing"

	"github.com/moby/moby/v2/daemon/libnetwork/nlwrap"
	"github.com/moby/moby/v2/internal/testutil/netnsutils"
	"gotest.tools/v3/assert"
)

func setSysctl(t *testing.T, path, val string) {
	t.Helper()
	assert.NilError(t, os.WriteFile(path, []byte(val+"\n"), 0o644))
}

func checkSysctlEnabled(t *testing.T, path string) {
	t.Helper()
	enabled, err := getKernelBoolParam(path)
	assert.NilError(t, err)
	assert.Check(t, enabled, "%s should be enabled", path)
}

// TestSetupBridgeNetFilteringNoForwarding checks that bridge netfilter is
// enabled for networks that need it (icc=false, or userland proxy disabled)
// even when IP forwarding is disabled. Filtering packets bridged between
// containers on the same network doesn't depend on forwarding.
//
// The cases run sequentially, not as subtests, so they stay on the OS thread
// locked to the test network namespace.
func TestSetupBridgeNetFilteringNoForwarding(t *testing.T) {
	defer netnsutils.SetupTestOSContext(t)()

	nh, err := nlwrap.NewHandle()
	assert.NilError(t, err)
	defer nh.Close()
	config, br := setupTestInterface(t, nh)
	config.EnableIPv6 = true

	const (
		nfCallIPTables  = "/proc/sys/net/bridge/bridge-nf-call-iptables"
		nfCallIP6Tables = "/proc/sys/net/bridge/bridge-nf-call-ip6tables"
	)

	for _, fwd := range []string{"0", "1"} {
		setSysctl(t, "/proc/sys/net/ipv4/ip_forward", fwd)
		setSysctl(t, "/proc/sys/net/ipv6/conf/"+config.BridgeName+"/forwarding", fwd)
		setSysctl(t, nfCallIPTables, "0")
		setSysctl(t, nfCallIP6Tables, "0")

		assert.NilError(t, setupIPv4BridgeNetFiltering(config, br), "forwarding=%s", fwd)
		checkSysctlEnabled(t, nfCallIPTables)

		assert.NilError(t, setupIPv6BridgeNetFiltering(config, br), "forwarding=%s", fwd)
		checkSysctlEnabled(t, nfCallIP6Tables)
	}

	// IPv6 bridge netfilter must not be enabled for networks without IPv6.
	config.EnableIPv6 = false
	setSysctl(t, nfCallIP6Tables, "0")
	assert.NilError(t, setupIPv6BridgeNetFiltering(config, br))
	enabled, err := getKernelBoolParam(nfCallIP6Tables)
	assert.NilError(t, err)
	assert.Check(t, !enabled, "%s should stay disabled when IPv6 is disabled", nfCallIP6Tables)
}
