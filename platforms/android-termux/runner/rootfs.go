// Package runner turns an OCI image plus a compose service into a PRoot
// command line. PRoot gives a different root directory, NOT container
// isolation: processes share the phone's network, PID space and memory.
package runner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/moby/moby/v2/platforms/android-termux/oci"
)

// ImageConfig holds the fields of an OCI image config that matter at run time.
type ImageConfig struct {
	Env        []string
	Entrypoint []string
	Cmd        []string
	WorkingDir string
	User       string
}

// ReadImageConfig parses the config blob of a pulled image.
func ReadImageConfig(l *oci.Layout, d oci.Descriptor) (ImageConfig, error) {
	var out ImageConfig
	r, err := l.ReadBlob(d.Digest)
	if err != nil {
		return out, err
	}
	defer r.Close()
	var raw struct {
		Config struct {
			Env        []string
			Entrypoint []string
			Cmd        []string
			WorkingDir string
			User       string
		} `json:"config"`
	}
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return out, fmt.Errorf("runner: bad image config: %w", err)
	}
	c := raw.Config
	return ImageConfig{Env: c.Env, Entrypoint: c.Entrypoint, Cmd: c.Cmd, WorkingDir: c.WorkingDir, User: c.User}, nil
}

// BuildRootfs unpacks all layers, in order, into dest. If dest already
// holds a finished build for the same layers it is reused.
func BuildRootfs(l *oci.Layout, layers []oci.Descriptor, dest string) error {
	marker := filepath.Join(dest, ".tme-layers")
	want := ""
	for _, ly := range layers {
		want += ly.Digest + "\n"
	}
	if b, err := os.ReadFile(marker); err == nil && string(b) == want {
		return nil
	}
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	limits := oci.UnpackLimits{MaxEntries: 2_000_000, MaxBytes: 8 << 30}
	for _, ly := range layers {
		r, err := l.ReadBlob(ly.Digest)
		if err != nil {
			return err
		}
		err = oci.UnpackLayer(r, dest, limits)
		r.Close()
		if err != nil {
			return fmt.Errorf("runner: layer %s: %w", ly.Digest, err)
		}
	}
	return os.WriteFile(marker, []byte(want), 0o644)
}

// Argv resolves what to run: compose entrypoint/command win over the image's.
func Argv(img ImageConfig, entrypoint, command []string) ([]string, error) {
	ep, cmd := img.Entrypoint, img.Cmd
	if entrypoint != nil {
		ep = entrypoint
		if command == nil {
			cmd = nil
		}
	}
	if command != nil {
		cmd = command
	}
	out := append(append([]string{}, ep...), cmd...)
	if len(out) == 0 {
		return nil, fmt.Errorf("runner: image and service define no command")
	}
	return out, nil
}

// MergeEnv layers image env under service env; service wins.
func MergeEnv(imgEnv []string, svc map[string]string) []string {
	m := map[string]string{}
	var keys []string
	for _, e := range imgEnv {
		k, v, _ := strings.Cut(e, "=")
		if _, ok := m[k]; !ok {
			keys = append(keys, k)
		}
		m[k] = v
	}
	for k, v := range svc {
		if _, ok := m[k]; !ok {
			keys = append(keys, k)
		}
		m[k] = v
	}
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k+"="+m[k])
	}
	return out
}
