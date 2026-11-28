package compat

import "testing"

func TestBuildPlanDoesNotPretendPRootIsIsolation(t *testing.T) {
	s := Snapshot{
		GOOS: "android", GOARCH: "arm64", Android: true,
		CapEff: "0000000000000000", Seccomp: "2",
		Tools:      map[string]ProbeResult{"proot": {Available: true, Detail: "/usr/bin/proot"}},
		Namespaces: map[string]ProbeResult{"mnt": {Detail: "permission denied"}},
	}
	p := BuildPlan(s)
	foundRootFS, foundPID, foundSecurity := false, false, false
	for _, d := range p.Decisions {
		switch d.Feature {
		case "rootfs-path-view":
			foundRootFS = d.Mode == Userspace && !d.Isolation
		case "pid-namespace-creation":
			foundPID = d.Mode == Unsupported
		case "container-security-boundary":
			foundSecurity = d.Mode == Unsupported
		}
	}
	if !foundRootFS || !foundPID || !foundSecurity {
		t.Fatalf("unsafe or incomplete plan: %+v", p.Decisions)
	}
	if len(p.Warnings) == 0 {
		t.Fatal("expected warning for zero capabilities/seccomp")
	}
}

func TestBuildPlanWithoutPRoot(t *testing.T) {
	p := BuildPlan(Snapshot{GOOS: "android", GOARCH: "arm64", Android: true, Tools: map[string]ProbeResult{}})
	for _, d := range p.Decisions {
		if d.Feature == "rootfs-path-view" && d.Mode != Unsupported {
			t.Fatalf("expected rootfs path view to be unsupported without PRoot, got %s", d.Mode)
		}
	}
}

func TestProbeNamespaceCreationRejectsUnknownName(t *testing.T) {
	got := ProbeNamespaceCreation("not-a-namespace")
	if got.Available {
		t.Fatal("unknown namespace must not be reported available")
	}
}
