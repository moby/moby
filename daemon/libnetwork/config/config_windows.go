package config

// PlatformConfig defines platform-specific configuration.
type PlatformConfig struct {
	UseWindowsHCN bool
}

// OptionUseWindowsHCN configures Windows network drivers to update HCN
// namespaces instead of using legacy HCS network modifications.
func OptionUseWindowsHCN(enabled bool) Option {
	return func(c *Config) {
		c.UseWindowsHCN = enabled
	}
}
