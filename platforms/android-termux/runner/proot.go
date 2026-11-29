package runner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Bind is one host path exposed inside the rootfs.
type Bind struct {
	Host, Guest string
	ReadOnly    bool
}

// ParseVolume turns "src:dst[:ro]" into a Bind. A src that is not an
// absolute path is a named volume stored under dataDir/volumes.
func ParseVolume(spec, dataDir string) (Bind, error) {
	parts := strings.Split(spec, ":")
	if len(parts) < 2 || parts[0] == "" || !strings.HasPrefix(parts[1], "/") {
		return Bind{}, fmt.Errorf("runner: unsupported volume %q", spec)
	}
	b := Bind{Host: parts[0], Guest: parts[1]}
	if len(parts) > 2 {
		for _, o := range strings.Split(parts[2], ",") {
			if o == "ro" {
				b.ReadOnly = true
			}
		}
	}
	if !filepath.IsAbs(b.Host) {
		if strings.ContainsAny(b.Host, `/\`) || b.Host == "." || b.Host == ".." {
			return Bind{}, fmt.Errorf("runner: bad named volume %q", b.Host)
		}
		b.Host = filepath.Join(dataDir, "volumes", b.Host)
	}
	return b, nil
}

// Options describes one PRoot launch.
type Options struct {
	ProotPath  string // default "proot"
	Rootfs     string
	Binds      []Bind
	WorkingDir string
	FakeRoot   bool   // -0: pretend to be uid 0 (files stay owned by the app user)
	QemuUser   string // e.g. "qemu-x86_64" for x86 images; empty = native
	Features   Features
	Argv       []string
}

// Command builds the full argv for PRoot. It creates host bind directories.
func Command(o Options) ([]string, error) {
	if o.Rootfs == "" || len(o.Argv) == 0 {
		return nil, fmt.Errorf("runner: rootfs and argv are required")
	}
	p := o.ProotPath
	if p == "" {
		p = "proot"
	}
	args := []string{p}
	if o.Features.KillOnExit {
		args = append(args, "--kill-on-exit")
	}
	if o.Features.Link2Symlink {
		args = append(args, "--link2symlink")
	}
	args = append(args, "-r", o.Rootfs)
	if o.FakeRoot {
		args = append(args, "-0")
	}
	if o.QemuUser != "" {
		args = append(args, "-q", o.QemuUser)
	}
	for _, d := range []string{"/dev", "/proc", "/sys"} {
		args = append(args, "-b", d)
	}
	for _, b := range o.Binds {
		if !filepath.IsAbs(b.Guest) {
			return nil, fmt.Errorf("runner: guest bind path must be absolute: %q", b.Guest)
		}
		guest := filepath.Clean(b.Guest)
		if guest == "/" || guest == "/.." || strings.HasPrefix(guest, "/../") {
			return nil, fmt.Errorf("runner: unsafe guest bind path %q", b.Guest)
		}
		// PRoot requires the destination directory to exist inside the rootfs.
		root, err := filepath.Abs(o.Rootfs)
		if err != nil { return nil, err }
		if st, err := os.Lstat(root); err == nil {
			if st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
				return nil, fmt.Errorf("runner: rootfs must be a real directory: %q", root)
			}
		} else if os.IsNotExist(err) {
			if err := os.MkdirAll(root, 0o755); err != nil { return nil, err }
		} else { return nil, err }
		target := filepath.Join(root, strings.TrimPrefix(guest, string(filepath.Separator)))
		rel, err := filepath.Rel(root, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("runner: guest bind escapes rootfs: %q", b.Guest)
		}
		cur := root
		for _, part := range strings.Split(rel, string(filepath.Separator)) {
			if part == "" || part == "." { continue }
			cur = filepath.Join(cur, part)
			st, statErr := os.Lstat(cur)
			if statErr == nil {
				if st.Mode()&os.ModeSymlink != 0 { return nil, fmt.Errorf("runner: guest bind path crosses symlink: %q", cur) }
				if !st.IsDir() { return nil, fmt.Errorf("runner: guest bind destination is not a directory: %q", cur) }
				continue
			}
			if !os.IsNotExist(statErr) { return nil, statErr }
			if err := os.Mkdir(cur, 0o755); err != nil && !os.IsExist(err) { return nil, err }
		}
		if err := os.MkdirAll(b.Host, 0o755); err != nil { return nil, err }
		// The guest path is validated and created above, so use a regular bind.
		// The ! suffix is only needed to prevent symlink dereferencing; symlinks are rejected here.
		args = append(args, "-b", b.Host+":"+guest)
	}
	wd := o.WorkingDir
	if wd == "" {
		wd = "/"
	}
	args = append(args, "-w", wd)
	return append(args, o.Argv...), nil
}

// Features lists optional PRoot flags. Old builds (5.1.0) lack them.
type Features struct{ KillOnExit, Link2Symlink bool }

// Detect asks the proot binary which optional flags it understands.
func Detect(proot string) (Features, error) {
	if proot == "" {
		proot = "proot"
	}
	out, err := exec.Command(proot, "--help").CombinedOutput()
	if err != nil && len(out) == 0 {
		return Features{}, fmt.Errorf("runner: cannot run %s: %w", proot, err)
	}
	h := string(out)
	return Features{
		KillOnExit:   strings.Contains(h, "--kill-on-exit"),
		Link2Symlink: strings.Contains(h, "--link2symlink"),
	}, nil
}
