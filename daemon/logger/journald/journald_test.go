//go:build linux

package journald

import (
	"testing"

	"github.com/moby/moby/v2/daemon/logger"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestSanitizeKeyMod(t *testing.T) {
	entries := map[string]string{
		"io.kubernetes.pod.name":      "IO_KUBERNETES_POD_NAME",
		"io?.kubernetes.pod.name":     "IO__KUBERNETES_POD_NAME",
		"?io.kubernetes.pod.name":     "IO_KUBERNETES_POD_NAME",
		"io123.kubernetes.pod.name":   "IO123_KUBERNETES_POD_NAME",
		"_io123.kubernetes.pod.name":  "IO123_KUBERNETES_POD_NAME",
		"__io123_kubernetes.pod.name": "IO123_KUBERNETES_POD_NAME",
	}
	for k, v := range entries {
		if sanitizeKeyMod(k) != v {
			t.Fatalf("Failed to sanitize %s, got %s, expected %s", k, sanitizeKeyMod(k), v)
		}
	}
}

func TestNewJournaldExtraAttributesDoNotOverrideDriverFields(t *testing.T) {
	info := logger.Info{
		ContainerID:        "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		ContainerName:      "/test-container",
		ContainerImageName: "test-image:latest",
		ContainerLabels: map[string]string{
			"container_id":   "spoofed-id",
			"container_name": "/spoofed-name",
			"image_name":     "spoofed-image",
			"custom":         "value",
		},
		ContainerEnv: []string{"CONTAINER_TAG=spoofed-tag"},
		Config: map[string]string{
			"labels-regex": ".*",
			"env-regex":    ".*",
		},
	}

	j, err := newJournald(info)
	assert.NilError(t, err)

	assert.Check(t, is.Equal(j.vars[fieldContainerID], info.ContainerID[:12]))
	assert.Check(t, is.Equal(j.vars[fieldContainerIDFull], info.ContainerID))
	assert.Check(t, is.Equal(j.vars[fieldContainerName], "test-container"))
	assert.Check(t, is.Equal(j.vars[fieldImageName], info.ImageName()))
	assert.Check(t, is.Equal(j.vars[fieldContainerTag], info.ID()))
	assert.Check(t, is.Equal(j.vars["CUSTOM"], "value"))
}
