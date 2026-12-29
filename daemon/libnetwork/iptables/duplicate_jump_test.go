//go:build linux

package iptables

import (
	"strings"
	"sync"
	"testing"
)

// countJumps counts matching jump rules in the FORWARD chain.
func countJumps(t *testing.T, ipt *IPTable, chain string) int {
	t.Helper()

	output, err := ipt.Raw("-S", "FORWARD")
	if err != nil {
		t.Fatal(err)
	}

	count := 0
	expected := "-A FORWARD -j " + chain

	for _, line := range strings.Split(string(output), "\n") {
		if line == expected {
			count++
		}
	}

	return count
}

// assertJumpFirst verifies that the jump is the first rule in FORWARD.
func assertJumpFirst(t *testing.T, ipt *IPTable, chain string) {
	t.Helper()

	output, err := ipt.Raw("-S", "FORWARD")
	if err != nil {
		t.Fatal(err)
	}

	expected := "-A FORWARD -j " + chain

	for _, line := range strings.Split(string(output), "\n") {
		if strings.HasPrefix(line, "-A FORWARD ") {
			if line != expected {
				t.Fatalf(
					"expected first FORWARD rule %q, got %q",
					expected, line,
				)
			}
			return
		}
	}

	t.Fatal("no rules found in FORWARD chain")
}

// removeTestChain removes all jumps to the test chain,
// then flushes and deletes the chain.
func removeTestChain(t *testing.T, ipt *IPTable, chain string) {
	t.Helper()

	for ipt.Exists(Filter, "FORWARD", "-j", chain) {
		if _, err := ipt.Raw("-D", "FORWARD", "-j", chain); err != nil {
			t.Error(err)
			break
		}
	}

	if _, err := ipt.Raw("-F", chain); err != nil {
		t.Error(err)
	}

	if _, err := ipt.Raw("-X", chain); err != nil {
		t.Error(err)
	}
}

// TestEnsureJumpRuleRemovesDuplicates verifies that EnsureJumpRule
// removes all existing duplicate jumps before inserting one.
func TestEnsureJumpRuleRemovesDuplicates(t *testing.T) {
	ipt := GetIptable(IPv4)

	const chain = "TEST-DUP-USER"

	if _, err := ipt.Raw("-N", chain); err != nil {
		t.Fatal(err)
	}

	defer removeTestChain(t, ipt, chain)

	// Insert two identical jumps.
	for i := 0; i < 2; i++ {
		if _, err := ipt.Raw("-I", "FORWARD", "-j", chain); err != nil {
			t.Fatal(err)
		}
	}

	// Verify the initial condition.
	if count := countJumps(t, ipt, chain); count != 2 {
		t.Fatalf("expected 2 initial jumps, found %d", count)
	}

	// EnsureJumpRule should remove duplicates.
	if err := ipt.EnsureJumpRule(Filter, "FORWARD", chain); err != nil {
		t.Fatal(err)
	}

	// Exactly one jump must remain.
	if count := countJumps(t, ipt, chain); count != 1 {
		t.Fatalf("expected 1 jump, found %d", count)
	}

	// The remaining jump must be first.
	assertJumpFirst(t, ipt, chain)
}

// TestEnsureJumpRuleConcurrent verifies that concurrent calls
// to EnsureJumpRule do not create duplicate jumps.
func TestEnsureJumpRuleConcurrent(t *testing.T) {
	ipt := GetIptable(IPv4)

	const chain = "TEST-RACE-USER"

	if _, err := ipt.Raw("-N", chain); err != nil {
		t.Fatal(err)
	}

	defer removeTestChain(t, ipt, chain)

	const workers = 20

	var wg sync.WaitGroup

	start := make(chan struct{})
	errors := make(chan error, workers)

	// Launch concurrent calls.
	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			if err := ipt.EnsureJumpRule(
				Filter,
				"FORWARD",
				chain,
			); err != nil {
				errors <- err
			}
		}()
	}

	// Release all goroutines simultaneously.
	close(start)

	wg.Wait()
	close(errors)

	// Verify that every call succeeded.
	for err := range errors {
		t.Errorf("EnsureJumpRule failed: %v", err)
	}

	// Exactly one jump must remain.
	if count := countJumps(t, ipt, chain); count != 1 {
		t.Fatalf("expected 1 jump, found %d", count)
	}

	// The remaining jump must be first.
	assertJumpFirst(t, ipt, chain)
}
