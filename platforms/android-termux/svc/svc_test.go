package svc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fast() *Supervisor {
	s := New()
	s.Backoff, s.StopGrace = 50*time.Millisecond, 500*time.Millisecond
	return s
}

func wait(t *testing.T, cond func() bool) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("timeout")
}

func TestStartStopAndLogs(t *testing.T) {
	log := filepath.Join(t.TempDir(), "l", "a.log")
	s := fast()
	if err := s.Start([]Spec{{Name: "a", Argv: []string{"sh", "-c", "echo hello; sleep 30"}, LogPath: log}}); err != nil {
		t.Fatal(err)
	}
	wait(t, func() bool { b, _ := os.ReadFile(log); return strings.Contains(string(b), "hello") })
	if st := s.Status()[0]; st.State != Running || st.PID == 0 {
		t.Fatalf("want running: %+v", st)
	}
	s.Stop()
}

func TestRestartOnFailure(t *testing.T) {
	s := fast()
	_ = s.Start([]Spec{{Name: "f", Argv: []string{"sh", "-c", "exit 3"}, Restart: "on-failure"}})
	wait(t, func() bool { return s.Status()[0].Restarts >= 2 })
	s.Stop()
}

func TestNoRestartPolicy(t *testing.T) {
	s := fast()
	_ = s.Start([]Spec{{Name: "n", Argv: []string{"sh", "-c", "exit 1"}, Restart: "no"}})
	wait(t, func() bool { return s.Status()[0].State == Failed })
	time.Sleep(200 * time.Millisecond)
	if r := s.Status()[0].Restarts; r != 0 {
		t.Fatalf("restarts=%d", r)
	}
	s.Stop()
}

func TestStopKillsStubbornProcess(t *testing.T) {
	s := fast()
	_ = s.Start([]Spec{{Name: "k", Argv: []string{"sh", "-c", "trap '' TERM; while true; do sleep 1; done"}}})
	time.Sleep(200 * time.Millisecond)
	done := make(chan struct{})
	go func() { s.Stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Stop hung")
	}
}

func TestStopOrderIsReverse(t *testing.T) {
	dir := t.TempDir()
	s := fast()
	mk := func(n string) Spec {
		return Spec{Name: n, Argv: []string{"sh", "-c", "trap 'echo " + n + " >> " + dir + "/o; exit 0' TERM; while true; do sleep 0.1; done"}}
	}
	_ = s.Start([]Spec{mk("db"), mk("web")})
	time.Sleep(300 * time.Millisecond)
	s.Stop()
	b, _ := os.ReadFile(dir + "/o")
	if strings.TrimSpace(string(b)) != "web\ndb" {
		t.Fatalf("order: %q", b)
	}
}

func TestBadCommand(t *testing.T) {
	if err := fast().Start([]Spec{{Name: "x", Argv: []string{"/no/such/bin"}}}); err == nil {
		t.Fatal("expected error")
	}
}


func TestStopAfterFailedLaunchDoesNotHang(t *testing.T) {
	s := fast()
	err := s.Start([]Spec{{Name: "missing", Argv: []string{"/no/such/executable"}}})
	if err == nil {
		t.Fatal("expected launch failure")
	}
	done := make(chan struct{})
	go func() {
		s.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Stop hung after a launch failed before watcher startup")
	}
}
