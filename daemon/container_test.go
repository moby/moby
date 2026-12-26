package daemon

import (
	"testing"

	containertypes "github.com/moby/moby/api/types/container"
	"gotest.tools/v3/assert"
)

func TestValidateHealthCheckTest(t *testing.T) {
	tests := []struct {
		doc         string
		test        []string
		expectedErr string
	}{
		{doc: "not set"},
		{doc: "empty", test: []string{}},
		{doc: "CMD", test: []string{"CMD", "true"}},
		{doc: "CMD-SHELL", test: []string{"CMD-SHELL", "exit 0"}},
		{doc: "NONE", test: []string{"NONE"}},
		{
			doc:         "missing type",
			test:        []string{"pg_isready", "-U", "postgres"},
			expectedErr: `invalid healthcheck test ("pg_isready"): must be one of "CMD", "CMD-SHELL", or "NONE"`,
		},
		{
			doc:         "lowercase type",
			test:        []string{"cmd", "true"},
			expectedErr: `invalid healthcheck test ("cmd"): must be one of "CMD", "CMD-SHELL", or "NONE"`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.doc, func(t *testing.T) {
			err := validateContainerConfig(&containertypes.Config{
				Healthcheck: &containertypes.HealthConfig{Test: tc.test},
			})
			if tc.expectedErr != "" {
				assert.Error(t, err, tc.expectedErr)
				return
			}
			assert.NilError(t, err)
		})
	}
}
