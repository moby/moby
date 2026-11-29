// Package appcompat classifies application components for Android/Termux.
// It is a conservative static planner: metadata can identify known incompatibilities,
// but it cannot prove that an arbitrary application will run without a smoke test.
package appcompat

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

type Mode string
const (
	Native Mode = "native"
	Userspace Mode = "userspace-compat"
	Unsupported Mode = "unsupported"
)
type Kind string
const (
	StaticWeb Kind = "static-web"
	NodeApp Kind = "node"
	LinuxELF Kind = "linux-elf"
	AndroidAPK Kind = "android-apk"
	OCIImage Kind = "oci-image"
)
type Requirements struct {
	Privileged bool
	Mounts bool
	KernelModules bool
	Namespaces bool
	Cgroups bool
	HostNetworkAdmin bool
	SeccompProfile bool
}
type Component struct {
	Name string
	Kind Kind
	OS string
	Architecture string
	LibC string
	Entrypoint []string
	Requires Requirements
}
type App struct {
	ID string
	Name string
	Components []Component
}
type Host struct {
	OS string
	Architecture string
	Android bool
	Bionic bool
	HasNode bool
	HasPRoot bool
	HasQEMUx86_64 bool
	HasQEMUARM bool
	KernelFeatures map[string]bool
}
type ComponentResult struct {
	Name string
	Mode Mode
	Backend string
	Reasons []string
	Warnings []string
	Isolation bool
}
type AppResult struct {
	AppID string
	Installable bool
	Mode Mode
	Components []ComponentResult
	Warnings []string
}

// DetectHost checks the current process environment and executable presence.
// Kernel feature support must come from active compatibility probes.
func DetectHost() Host {
	_, nodeErr := exec.LookPath("node")
	_, prootErr := exec.LookPath("proot")
	_, qemuXErr := exec.LookPath("qemu-x86_64")
	_, qemuARMErr := exec.LookPath("qemu-aarch64")
	return Host{
		OS: runtime.GOOS, Architecture: runtime.GOARCH,
		Android: runtime.GOOS == "android", Bionic: runtime.GOOS == "android",
		HasNode: nodeErr == nil, HasPRoot: prootErr == nil,
		HasQEMUx86_64: qemuXErr == nil, HasQEMUARM: qemuARMErr == nil,
		KernelFeatures: map[string]bool{},
	}
}

// Classify evaluates each component separately. Userspace compatibility is
// never treated as kernel isolation or as a substitute for missing kernel APIs.
func Classify(app App, host Host) AppResult {
	result := AppResult{AppID: app.ID, Installable: len(app.Components) > 0, Mode: Native}
	if len(app.Components) == 0 {
		result.Installable, result.Mode = false, Unsupported
		result.Warnings = append(result.Warnings, "No components declared; inspect the image or provide an app manifest.")
		return result
	}
	for _, component := range app.Components {
		cr := classifyComponent(component, host)
		result.Components = append(result.Components, cr)
		if cr.Mode == Unsupported {
			result.Mode, result.Installable = Unsupported, false
		} else if cr.Mode == Userspace && result.Mode != Unsupported {
			result.Mode = Userspace
		}
	}
	result.Warnings = append(result.Warnings,
		"Static classification is a prediction, not proof. Run a smoke test before enabling an app.",
		"Userspace compatibility does not emulate missing Linux kernel features or create a container security boundary.")
	return result
}

func classifyComponent(c Component, h Host) ComponentResult {
	r := ComponentResult{Name: c.Name, Mode: Unsupported, Backend: "none"}
	if r.Name == "" { r.Name = string(c.Kind) }
	if c.Requires.Privileged || c.Requires.Mounts || c.Requires.KernelModules ||
		c.Requires.Namespaces || c.Requires.Cgroups || c.Requires.HostNetworkAdmin ||
		c.Requires.SeccompProfile {
		r.Reasons = append(r.Reasons, "The component declares privileged host/kernel requirements unavailable to promise on unrooted Termux.")
		return r
	}
	switch c.Kind {
	case StaticWeb:
		r.Mode, r.Backend = Native, "Umbrel Android web-service host"
		r.Reasons = append(r.Reasons, "Static web assets can be served from app-owned storage without a Linux container.")
	case NodeApp:
		if !h.HasNode {
			r.Reasons = append(r.Reasons, "Node.js is not installed in the host runtime.")
			return r
		}
		if !architectureMatches(c.Architecture, h.Architecture) {
			r.Reasons = append(r.Reasons, "The component architecture does not match the Android host.")
			return r
		}
		r.Mode, r.Backend = Native, "Termux Node.js process supervisor"
		r.Reasons = append(r.Reasons, "Node.js component matches the host architecture.")
	case AndroidAPK:
		r.Reasons = append(r.Reasons, "APK installation belongs to Android's package manager, not the Linux service runtime.")
	case LinuxELF:
		if c.OS != "" && c.OS != "linux" {
			r.Reasons = append(r.Reasons, fmt.Sprintf("Target OS %q is not Linux.", c.OS))
			return r
		}
		if architectureMatches(c.Architecture, h.Architecture) && (c.LibC == "static" || (h.Bionic && c.LibC == "bionic")) {
			r.Mode, r.Backend = Native, "Android-compatible ELF process"
			r.Reasons = append(r.Reasons, "ELF architecture and libc metadata match the host.")
			break
		}
		if h.HasPRoot && (c.LibC == "glibc" || c.LibC == "musl") {
			if architectureMatches(c.Architecture, h.Architecture) {
				r.Mode, r.Backend = Userspace, "PRoot Linux userspace rootfs"
				r.Reasons = append(r.Reasons, "PRoot may provide userspace libraries and path translation; syscalls still use the Android kernel.")
			} else if c.Architecture == "amd64" && h.HasQEMUx86_64 {
				r.Mode, r.Backend = Userspace, "QEMU user-mode + PRoot rootfs"
				r.Reasons = append(r.Reasons, "QEMU translates CPU instructions and PRoot supplies userspace files; Linux syscall compatibility remains unproven.")
			} else {
				r.Reasons = append(r.Reasons, "No matching CPU compatibility backend is available.")
			}
		} else {
			r.Reasons = append(r.Reasons, "Architecture/libc is not directly compatible and no verified userspace backend is available.")
		}
	case OCIImage:
		r.Reasons = append(r.Reasons, "An OCI image is layers and metadata, not an execution backend; inspect and classify every executable component.")
	default:
		r.Reasons = append(r.Reasons, "Unknown component type; fail closed instead of guessing.")
	}
	if r.Mode != Unsupported && (c.Requires.Namespaces || c.Requires.Cgroups || c.Requires.Mounts || c.Requires.HostNetworkAdmin) {
		r.Mode, r.Backend = Unsupported, "none"
		r.Reasons = append(r.Reasons, "A required kernel feature is not available in the selected execution mode.")
	}
	if r.Mode == Userspace {
		r.Isolation = false
		r.Warnings = append(r.Warnings, "Userspace compatibility is not a container security boundary.")
	}
	if r.Mode == Native {
		r.Isolation = false
		r.Warnings = append(r.Warnings, "The process remains inside the existing Android app sandbox; no per-app kernel isolation is created.")
	}
	return r
}

func architectureMatches(artifact, host string) bool {
	if artifact == "" || artifact == "all" || artifact == "noarch" { return true }
	normalize := func(v string) string {
		v = strings.ToLower(v)
		switch v {
		case "aarch64", "arm64v8": return "arm64"
		case "x86_64", "x64": return "amd64"
		case "i386", "i686": return "386"
		}
		return v
	}
	return normalize(artifact) == normalize(host)
}
