package daemon

import (
	"context"
	"errors"
	"runtime"
	"slices"

	"github.com/containerd/containerd/v2/core/containers"
	coci "github.com/containerd/containerd/v2/pkg/oci"
	"github.com/containerd/log"
	dconfig "github.com/moby/moby/v2/daemon/config"
	"github.com/moby/moby/v2/daemon/container"
	"github.com/moby/profiles/seccomp"
	"github.com/opencontainers/runtime-spec/specs-go"
)

const supportsSeccomp = true

var goArchToSeccompArch = map[string]specs.Arch{
	"386":         specs.ArchX86,
	"amd64":       specs.ArchX86_64,
	"arm":         specs.ArchARM,
	"arm64":       specs.ArchAARCH64,
	"loong64":     specs.ArchLOONGARCH64,
	"mips":        specs.ArchMIPS,
	"mips64":      specs.ArchMIPS64,
	"mips64p32":   specs.ArchMIPS64N32,
	"mips64le":    specs.ArchMIPSEL64,
	"mips64p32le": specs.ArchMIPSEL64N32,
	"mipsle":      specs.ArchMIPSEL,
	"ppc":         specs.ArchPPC,
	"ppc64":       specs.ArchPPC64,
	"ppc64le":     specs.ArchPPC64LE,
	"riscv64":     specs.ArchRISCV64,
	"s390":        specs.ArchS390,
	"s390x":       specs.ArchS390X,
}

func withNativeSeccompArch(profile *specs.LinuxSeccomp, goarch string) *specs.LinuxSeccomp {
	if profile == nil {
		return nil
	}
	arch, ok := goArchToSeccompArch[goarch]
	if !ok || slices.Contains(profile.Architectures, arch) {
		return profile
	}
	profile.Architectures = append(profile.Architectures, arch)
	return profile
}

// WithSeccomp sets the seccomp profile
func WithSeccomp(daemon *Daemon, c *container.Container) coci.SpecOpts {
	return func(ctx context.Context, _ coci.Client, _ *containers.Container, s *coci.Spec) error {
		if c.SeccompProfile == dconfig.SeccompProfileUnconfined {
			return nil
		}
		if c.HostConfig.Privileged {
			var err error
			if c.SeccompProfile != "" {
				s.Linux.Seccomp, err = seccomp.LoadProfile(c.SeccompProfile, s)
			}
			return err
		}
		sysInfo, err := daemon.RawSysInfo()
		if err != nil {
			return err
		}
		if !sysInfo.Seccomp {
			if c.SeccompProfile != "" && c.SeccompProfile != dconfig.SeccompProfileDefault {
				return errors.New("seccomp is not enabled in your kernel, cannot run a custom seccomp profile")
			}
			log.G(ctx).Warn("seccomp is not enabled in your kernel, running container without default profile")
			c.SeccompProfile = dconfig.SeccompProfileUnconfined
			return nil
		}
		if s.Linux == nil {
			s.Linux = &specs.Linux{}
		}
		switch {
		case c.SeccompProfile == dconfig.SeccompProfileDefault:
			s.Linux.Seccomp, err = seccomp.GetDefaultProfile(s)
			s.Linux.Seccomp = withNativeSeccompArch(s.Linux.Seccomp, runtime.GOARCH)
		case c.SeccompProfile != "":
			s.Linux.Seccomp, err = seccomp.LoadProfile(c.SeccompProfile, s)
		case daemon.seccompProfile != nil:
			s.Linux.Seccomp, err = seccomp.LoadProfile(string(daemon.seccompProfile), s)
		case daemon.seccompProfilePath == dconfig.SeccompProfileUnconfined:
			c.SeccompProfile = dconfig.SeccompProfileUnconfined
		default:
			s.Linux.Seccomp, err = seccomp.GetDefaultProfile(s)
			s.Linux.Seccomp = withNativeSeccompArch(s.Linux.Seccomp, runtime.GOARCH)
		}
		return err
	}
}
