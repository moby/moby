package compose

import "strings"

// Tier says how a service can run on Android without root.
type Tier string

const (
	Native  Tier = "NATIVE"  // PRoot rootfs, runs as a plain process
	Adapt   Tier = "ADAPT"   // runs after automatic changes
	Emulate Tier = "EMULATE" // needs the QEMU VM (real kernel) or qemu-user
)

type Verdict struct {
	Tier    Tier
	Reasons []string
}

// Classify decides the tier for a service. It never claims isolation.
func Classify(s *Service) Verdict {
	v := Verdict{Tier: Native}
	up := func(t Tier, why string) {
		v.Reasons = append(v.Reasons, why)
		if t == Emulate || (t == Adapt && v.Tier == Native) {
			v.Tier = t
		}
	}
	if s.Privileged {
		up(Emulate, "privileged needs a real kernel")
	}
	if len(s.Devices) > 0 {
		up(Emulate, "host devices are not exposed to Termux")
	}
	if s.NetworkMode != "" && s.NetworkMode != "default" {
		up(Adapt, "network_mode "+s.NetworkMode+" is not implemented by the Termux runner")
	}
	if len(s.Ports) > 0 {
		up(Adapt, "port publishing is not implemented by the Termux runner")
	}
	if s.User != "" {
		up(Adapt, "container user switching is not implemented; processes run as the Termux app user")
	}
	for _, c := range s.CapAdd {
		up(Adapt, "cap_add "+c+" is ignored (no capabilities without root)")
	}
	for _, p := range s.Ports {
		host := strings.Split(p, ":")
		if len(host) >= 2 {
			h := host[len(host)-2]
			if n := atoi(h); n > 0 && n < 1024 {
				up(Adapt, "port "+h+" is privileged; remapped above 1024")
			}
		}
	}
	for _, vol := range s.Volumes {
		if strings.HasPrefix(vol, "/var/run/docker.sock") || strings.Contains(vol, "docker.sock") {
			up(Emulate, "needs a Docker socket (runs inside the VM)")
		}
	}
	if strings.Contains(s.Platform, "amd64") || strings.Contains(s.Platform, "x86") {
		up(Emulate, "x86 image: runs with qemu-user")
	}
	if s.Build {
		up(Adapt, "build: needs the image builder")
	}
	if len(s.Unsupported) > 0 {
		up(Adapt, "ignored keys: "+strings.Join(s.Unsupported, ", "))
	}
	return v
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}
