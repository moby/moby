package daemon

import (
	"testing"

	containertypes "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/v2/daemon/config"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestMergeAndVerifyLogConfigNilConfig(t *testing.T) {
	d := &Daemon{defaultLogConfig: containertypes.LogConfig{Type: "json-file", Config: map[string]string{"max-file": "1"}}}
	cfg := containertypes.LogConfig{Type: d.defaultLogConfig.Type}
	if err := d.mergeAndVerifyLogConfig(&cfg); err != nil {
		t.Fatal(err)
	}
}

func TestDefaultLogConfig(t *testing.T) {
	cfg := &config.Config{
		CommonConfig: config.CommonConfig{
			LogConfig: config.LogConfig{
				Type: "json-file",
				Config: map[string]string{
					"max-file": "3",
					"max-size": "50m",
				},
			},
		},
	}

	logConfig, err := defaultLogConfig(cfg)
	assert.NilError(t, err)
	assert.Check(t, is.DeepEqual(cfg.LogConfig.Config, logConfig.Config))
	assert.Check(t, is.Equal(cfg.LogConfig.Type, logConfig.Type))
}

func TestDefaultLogConfigRejectsMaxCount(t *testing.T) {
	cfg := &config.Config{
		CommonConfig: config.CommonConfig{
			LogConfig: config.LogConfig{
				Type:   "json-file",
				Config: map[string]string{"max-count": "3"},
			},
		},
	}

	_, err := defaultLogConfig(cfg)
	assert.ErrorContains(t, err, "unknown log opt 'max-count' for json-file log driver")
}
