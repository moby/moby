// Package compat detects Android/Termux host capabilities and builds an
// explicit execution plan. It never pretends userspace emulation is a kernel
// isolation boundary.
package compat

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Availability string

const (
	Native      Availability = "native"
	Userspace   Availability = "userspace-compat"
	Unsupported Availability = "unsupported"
)

type ProbeResult struct {
	Available bool   `json:"available"`
	Detail    string `json:"detail"`
}

type Snapshot struct {
	GOOS       string                  `json:"goos"`
	GOARCH     string                  `json:"goarch"`
	Android    bool                    `json:"android"`
	UID        int                     `json:"uid"`
	Seccomp    string                  `json:"seccomp,omitempty"`
	CapEff     string                  `json:"cap_eff,omitempty"`
	Namespaces map[string]ProbeResult  `json:"namespaces"`
	Tools      map[string]ProbeResult  `json:"tools"`
}

type Decision struct {
	Feature     string       `json:"feature"`
	Mode        Availability `json:"mode"`
	Backend     string       `json:"backend"`
	Isolation   bool         `json:"isolation"`
	Explanation string       `json:"explanation"`
}

type Plan struct {
	Host     Snapshot   `json:"host"`
	Decisions []Decision `json:"decisions"`
	Warnings []string   `json:"warnings"`
}

// Detect performs read-only inspection. Namespace links only prove visibility;
// they do not prove permission to create namespaces.
func Detect() Snapshot {
	s := Snapshot{
		GOOS: runtime.GOOS, GOARCH: runtime.GOARCH,
		Android: runtime.GOOS == "android",
		UID: os.Getuid(),
		Namespaces: map[string]ProbeResult{},
		Tools: map[string]ProbeResult{},
	}
	if b, err := os.ReadFile("/proc/self/status"); err == nil {
		sc := bufio.NewScanner(strings.NewReader(string(b)))
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "Seccomp:") { s.Seccomp = strings.TrimSpace(strings.TrimPrefix(line, "Seccomp:")) }
			if strings.HasPrefix(line, "CapEff:") { s.CapEff = strings.TrimSpace(strings.TrimPrefix(line, "CapEff:")) }
		}
	}
	for _, ns := range []string{"user", "mnt", "pid", "net", "ipc", "uts", "cgroup"} {
		target, err := os.Readlink("/proc/self/ns/" + ns)
		s.Namespaces[ns] = ProbeResult{Available: err == nil, Detail: target}
		if err != nil { s.Namespaces[ns] = ProbeResult{Detail: err.Error()} }
	}
	for _, tool := range []string{"proot", "unshare", "containerd", "runc", "crun"} {
		path, err := exec.LookPath(tool)
		s.Tools[tool] = ProbeResult{Available: err == nil, Detail: path}
		if err != nil { s.Tools[tool] = ProbeResult{Detail: "not found"} }
	}
	return s
}

// ProbeNamespaceCreation actively checks whether unshare can create a namespace.
// It runs only a child process executing "true"; it does not mount or configure
// networking. Callers must opt into this probe explicitly.
func ProbeNamespaceCreation(name string) ProbeResult {
	argsByName := map[string][]string{
		"user": {"--user", "--map-root-user"},
		"mnt":  {"--mount"},
		"pid":  {"--pid", "--fork"},
		"net":  {"--net"},
		"ipc":  {"--ipc"},
		"uts":  {"--uts"},
	}
	args, ok := argsByName[name]
	if !ok { return ProbeResult{Detail: "unknown namespace"} }
	unshare, err := exec.LookPath("unshare")
	if err != nil { return ProbeResult{Detail: "unshare executable not found"} }
	args = append(args, "true")
	cmd := exec.Command(unshare, args...)
	done := make(chan error, 1)
	go func() { done <- cmd.Run() }()
	select {
	case err := <-done:
		if err == nil { return ProbeResult{Available: true, Detail: "creation succeeded"} }
		return ProbeResult{Detail: err.Error()}
	case <-time.After(4 * time.Second):
		_ = cmd.Process.Kill()
		return ProbeResult{Detail: "probe timed out"}
	}
}

// BuildPlan chooses the least expensive truthful backend for each feature.
// It deliberately refuses to emulate security boundaries that userspace
// tools cannot provide.
func BuildPlan(s Snapshot) Plan {
	p := Plan{Host: s}
	p.Decisions = []Decision{
		{Feature: "process-execution", Mode: Native, Backend: "Android process API", Isolation: false, Explanation: "Run ordinary app-owned processes; these remain in the Termux/Android app sandbox."},
	}
	if s.Tools["proot"].Available {
		p.Decisions = append(p.Decisions, Decision{Feature: "rootfs-path-view", Mode: Userspace, Backend: "PRoot", Isolation: false, Explanation: "Can translate filesystem paths and provide a chroot-like view; it does not create a kernel container or isolate processes."})
	} else {
		p.Decisions = append(p.Decisions, Decision{Feature: "rootfs-path-view", Mode: Unsupported, Backend: "none", Explanation: "Install/provide PRoot before using userspace rootfs path translation."})
	}
	p.Decisions = append(p.Decisions,
		Decision{Feature: "mount-namespace", Mode: Unsupported, Backend: "none", Isolation: false, Explanation: "A userspace path view is not a mount namespace; do not claim mount isolation."},
		Decision{Feature: "pid-namespace", Mode: Unsupported, Backend: "none", Isolation: false, Explanation: "PRoot does not provide a private PID namespace; processes share the host PID namespace."},
		Decision{Feature: "network-namespace-and-bridge", Mode: Unsupported, Backend: "none", Isolation: false, Explanation: "No bridge/NAT/network namespace is assumed without kernel permission and network administration capabilities."},
		Decision{Feature: "cgroup-resource-limits", Mode: Unsupported, Backend: "none", Isolation: false, Explanation: "Visible cgroups do not prove delegated write access; do not promise container resource limits."},
		Decision{Feature: "container-security-boundary", Mode: Unsupported, Backend: "none", Isolation: false, Explanation: "No kernel namespace/capability boundary has been established; never label a PRoot process as a secure container."},
	)
	if s.Android && s.CapEff == "0000000000000000" {
		p.Warnings = append(p.Warnings, "The app has no effective Linux capabilities; privileged mount/network/cgroup operations must not be assumed.")
	}
	if s.Seccomp != "" && s.Seccomp != "0" {
		p.Warnings = append(p.Warnings, "A seccomp filter is active for this process; this does not prove permission to install additional container seccomp filters.")
	}
	return p
}

// Summary returns a compact human-readable view for diagnostics.
func (p Plan) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Android compatibility plan (%s/%s)\n", p.Host.GOOS, p.Host.GOARCH)
	for _, d := range p.Decisions {
		fmt.Fprintf(&b, "- %s: %s via %s (isolation=%s)\n", d.Feature, d.Mode, d.Backend, strconv.FormatBool(d.Isolation))
	}
	for _, w := range p.Warnings { fmt.Fprintf(&b, "WARNING: %s\n", w) }
	return b.String()
}
