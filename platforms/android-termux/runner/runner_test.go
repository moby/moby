package runner

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/v2/platforms/android-termux/oci"
	"github.com/moby/moby/v2/platforms/android-termux/svc"
)

func TestParseVolume(t *testing.T) {
	b, err := ParseVolume("/h/data:/data:ro", "/d")
	if err != nil || b.Host != "/h/data" || b.Guest != "/data" || !b.ReadOnly {
		t.Fatalf("%+v %v", b, err)
	}
	b, _ = ParseVolume("pgdata:/var/lib/pg", "/d")
	if b.Host != "/d/volumes/pgdata" {
		t.Fatalf("named volume: %+v", b)
	}
	for _, bad := range []string{"x", "../a:/b", "a/b:/c", ":/x", "/a:rel"} {
		if _, err := ParseVolume(bad, "/d"); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestArgvAndEnv(t *testing.T) {
	img := ImageConfig{Entrypoint: []string{"/ep"}, Cmd: []string{"a"}}
	if a, _ := Argv(img, nil, nil); strings.Join(a, " ") != "/ep a" {
		t.Fatal(a)
	}
	if a, _ := Argv(img, nil, []string{"b"}); strings.Join(a, " ") != "/ep b" {
		t.Fatal(a)
	}
	if a, _ := Argv(img, []string{"/x"}, nil); strings.Join(a, " ") != "/x" {
		t.Fatalf("entrypoint override must drop image cmd: %v", a)
	}
	if _, err := Argv(ImageConfig{}, nil, nil); err == nil {
		t.Fatal("empty must fail")
	}
	e := MergeEnv([]string{"A=1", "B=2"}, map[string]string{"B": "9", "C": "3"})
	if strings.Join(e, ",") != "A=1,B=9,C=3" {
		t.Fatal(e)
	}
}

func TestCommandLine(t *testing.T) {
	tmp := t.TempDir()
	rootfs := filepath.Join(tmp, "rootfs")
	if err := os.MkdirAll(rootfs, 0o755); err != nil {
		t.Fatal(err)
	}
	a, err := Command(Options{Rootfs: rootfs, FakeRoot: true, Features: Features{KillOnExit: true}, WorkingDir: "/app",
		Binds: []Bind{{Host: filepath.Join(tmp, "v"), Guest: "/data"}}, Argv: []string{"/bin/x"}})
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Join(a, " ")
	for _, want := range []string{"-r " + rootfs, "-0", "-w /app", ":/data", "--kill-on-exit"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in %s", want, s)
		}
	}
	if _, err := os.Stat(filepath.Join(tmp, "v")); err != nil {
		t.Fatal("bind dir must be created")
	}
}

func layerWith(t *testing.T, files map[string][]byte) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for n, data := range files {
		_ = tw.WriteHeader(&tar.Header{Name: n, Mode: 0o755, Size: int64(len(data)), Typeflag: tar.TypeReg})
		_, _ = tw.Write(data)
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

// End to end on this machine: layer -> rootfs -> PRoot -> supervisor -> log.
func TestEndToEndProot(t *testing.T) {
	proot, e1 := exec.LookPath("proot")
	bb, e2 := os.ReadFile("/usr/bin/busybox")
	if e1 != nil || e2 != nil {
		t.Skip("needs proot and a static /usr/bin/busybox")
	}
	tmp := t.TempDir()
	l, err := oci.OpenLayout(filepath.Join(tmp, "oci"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := l.PutBlob(bytes.NewReader(layerWith(t, map[string][]byte{"bin/busybox": bb})), "")
	if err != nil {
		t.Fatal(err)
	}
	rf := filepath.Join(tmp, "rootfs")
	if err := BuildRootfs(l, []oci.Descriptor{d}, rf); err != nil {
		t.Fatal(err)
	}
	if err := BuildRootfs(l, []oci.Descriptor{d}, rf); err != nil { // cached rebuild
		t.Fatal(err)
	}
	host := filepath.Join(tmp, "vol")
	feat, err := Detect(proot)
	if err != nil {
		t.Fatal(err)
	}
	argv, err := Command(Options{ProotPath: proot, Features: feat, Rootfs: rf, FakeRoot: true,
		Binds: []Bind{{Host: host, Guest: "/data"}},
		Argv:  []string{"/bin/busybox", "sh", "-c", "echo persisted > /data/f; echo $GREETING"}})
	if err != nil {
		t.Fatal(err)
	}
	// Ask PRoot for its syscall/bind trace on failure diagnosis.
	argv = append(argv[:1], append([]string{"-v", "9"}, argv[1:]...)...)
	log := filepath.Join(tmp, "log")
	s := svc.New()
	if err := s.Start([]svc.Spec{{Name: "app", Argv: argv, Env: append(os.Environ(), "GREETING=ola"), LogPath: log}}); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	for i := 0; i < 100; i++ {
		if b, _ := os.ReadFile(filepath.Join(host, "f")); string(b) == "persisted\n" {
			if lb, _ := os.ReadFile(log); strings.Contains(string(lb), "ola") {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	b, _ := os.ReadFile(log)
	t.Fatalf("volume or env not working; argv=%q rootfs_data=%v host_data=%v log: %s", argv, exists(filepath.Join(rf, "data")), exists(host), b)
}


func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
