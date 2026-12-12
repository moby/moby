package daemon

// Define constants for native driver
const (
	unconfinedAppArmorProfile = "unconfined"
	defaultAppArmorProfile    = "docker-default"
)

// DefaultApparmorProfile returns the name of the default AppArmor
// profile, or an empty string if AppArmor is not supported or
// accessible on the host.
func DefaultApparmorProfile() string {
	if appArmorSupported() {
		return defaultAppArmorProfile
	}
	return ""
}
