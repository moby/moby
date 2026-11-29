package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/v2/platforms/android-termux/oci"
)

// Full CLI flow on this machine with a locally built image (no network).
func TestUpPsDownOffline(t *testing.T) {
	bb, err := os.ReadFile("/usr/bin/busybox")
	if _, e := exec.LookPath("proot"); err != nil || e != nil {
		t.Skip("needs proot and /usr/bin/busybox")
	}
	tmp := t.TempDir()
	data := filepath.Join(tmp, "data")
	l, _ := oci.OpenLayout(filepath.Join(data, "oci"))
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "bin/busybox", Mode: 0o755, Size: int64(len(bb)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(bb)
	tw.Close()
	gz.Close()
	layer, _ := l.PutBlob(&buf, "")
	cfg, _ := l.PutBlob(strings.NewReader(`{"config":{"Env":["FROM_IMAGE=yes"]}}`), "")
	res, _ := json.Marshal(oci.PullResult{Reference: "test/bb:1", Config: cfg, Layers: []oci.Descriptor{layer}})
	cache := filepath.Join(data, "images", "test_bb_1.json")
	_ = os.MkdirAll(filepath.Dir(cache), 0o755)
	_ = os.WriteFile(cache, res, 0o644)

	yml := filepath.Join(tmp, "c.yml")
	_ = os.WriteFile(yml, []byte(`
services:
  app_proxy:
    environment: {A: b}
  app:
    image: test/bb:1
    restart: on-failure
    volumes: ["d:/data"]
    command: ["/bin/busybox","sh","-c","echo $FROM_IMAGE-$MINE > /data/out; while true; do sleep 1; done"]
    environment: {MINE: ok}
  vm:
    image: test/bb:1
    privileged: true
`), 0o644)

	bin := filepath.Join(tmp, "tc")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	args := func(c string) []string {
		return []string{c, "-f", yml, "-p", "t", "--data", data}
	}
	out, _ := exec.Command(bin, args("check")...).CombinedOutput()
	if !strings.Contains(string(out), "CONFIG-ONLY") || !strings.Contains(string(out), "EMULATE") {
		t.Fatalf("check output: %s", out)
	}
	// docker-style invocation: global flags BEFORE the subcommand
	rendered, err := exec.Command(bin, "--project-name", "t", "--file", yml, "config").CombinedOutput()
	if err != nil || !strings.Contains(string(rendered), "image: test/bb:1") {
		t.Fatalf("config yaml: %v %s", err, rendered)
	}
	imgs, _ := exec.Command(bin, "-f", yml, "config", "--images").CombinedOutput()
	if !strings.Contains(string(imgs), "test/bb:1") {
		t.Fatalf("config --images: %s", imgs)
	}
	up := exec.Command(bin, args("up")...)
	outFile, _ := os.Create(filepath.Join(tmp, "up.out"))
	defer outFile.Close()
	up.Stdout, up.Stderr = outFile, outFile
	readOut := func() string { b, _ := os.ReadFile(outFile.Name()); return string(b) }
	if err := up.Start(); err != nil {
		t.Fatal(err)
	}
	vol := filepath.Join(data, "projects", "t", "volumes", "d", "out")
	ok := false
	for i := 0; i < 100 && !ok; i++ {
		b, _ := os.ReadFile(vol)
		ok = string(b) == "yes-ok\n"
		time.Sleep(100 * time.Millisecond)
	}
	if !ok {
		_ = up.Process.Kill()
		t.Fatalf("service did not write volume; output:\n%s", readOut())
	}
	time.Sleep(2500 * time.Millisecond) // let state.json refresh
	ps, _ := exec.Command(bin, args("ps")...).CombinedOutput()
	if !strings.Contains(string(ps), "app") || !strings.Contains(string(ps), "running") {
		t.Fatalf("ps: %s", ps)
	}
	if !strings.Contains(readOut(), "SKIP  vm") {
		t.Fatalf("privileged service must be skipped, got:\n%s", readOut())
	}
	if out, err := exec.Command(bin, args("down")...).CombinedOutput(); err != nil {
		t.Fatalf("down: %v %s", err, out)
	}
	_ = up.Wait()
}
