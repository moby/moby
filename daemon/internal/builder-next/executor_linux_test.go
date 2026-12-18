package buildkit

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestBuildContainerOOMScoreAdj(t *testing.T) {
	tests := []struct {
		name               string
		inUserNS           bool
		currentOOMScoreAdj int
		expected           int
	}{
		{
			name:               "rootful daemon with protected score",
			currentOOMScoreAdj: -500,
			expected:           0,
		},
		{
			name:               "rootful daemon with positive score",
			currentOOMScoreAdj: 100,
			expected:           0,
		},
		{
			name:               "user namespace with protected score",
			inUserNS:           true,
			currentOOMScoreAdj: -500,
			expected:           0,
		},
		{
			name:               "user namespace with neutral score",
			inUserNS:           true,
			currentOOMScoreAdj: 0,
			expected:           0,
		},
		{
			name:               "user namespace with positive score",
			inUserNS:           true,
			currentOOMScoreAdj: 100,
			expected:           100,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, buildContainerOOMScoreAdj(tc.inUserNS, tc.currentOOMScoreAdj), tc.expected)
		})
	}
}
