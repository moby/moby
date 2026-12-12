//go:build !linux

package daemon

import "github.com/moby/moby/v2/daemon/config"

// appArmorSupported returns true if AppArmor is supported and accessible on the host.
func appArmorSupported() bool {
	return false
}

func (daemon *Daemon) loadDefaultAppArmorProfileIfMissing() error {
	return nil
}

func (daemon *Daemon) installDefaultAppArmorProfile() error {
	return nil
}

func (daemon *Daemon) setupAppArmorProfile(*config.Config) error {
	return nil
}
