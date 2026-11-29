// Package svc supervises long-running processes: ordered start, reverse
// ordered stop, restart policies with backoff, and per-service log files.
// It provides NO isolation; it only starts and watches processes.
package svc

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

type Spec struct {
	Name    string
	Argv    []string // already wrapped (e.g. by proot) by the caller
	Env     []string
	Dir     string
	Restart string // "no", "on-failure", "always", "unless-stopped"
	LogPath string
}

type State string

const (
	Stopped State = "stopped"
	Running State = "running"
	Failed  State = "failed"
)

type Status struct {
	Name     string
	State    State
	PID      int
	Restarts int
	LastExit int
}

type proc struct {
	spec     Spec
	mu       sync.Mutex
	st       Status
	cancel   context.CancelFunc
	done     chan struct{}
	cmd      *exec.Cmd
	stopping bool
}

type Supervisor struct {
	Backoff   time.Duration // delay before a restart (default 1s)
	StopGrace time.Duration // SIGTERM to SIGKILL delay (default 10s)
	mu        sync.Mutex
	procs     map[string]*proc
	order     []string
}

func New() *Supervisor {
	return &Supervisor{Backoff: time.Second, StopGrace: 10 * time.Second, procs: map[string]*proc{}}
}

// Start launches specs in the given order.
func (s *Supervisor) Start(specs []Spec) error {
	for _, sp := range specs {
		if len(sp.Argv) == 0 {
			return fmt.Errorf("svc: %s has no command", sp.Name)
		}
		s.mu.Lock()
		if _, ok := s.procs[sp.Name]; ok {
			s.mu.Unlock()
			return fmt.Errorf("svc: %s already started", sp.Name)
		}
		ctx, cancel := context.WithCancel(context.Background())
		p := &proc{spec: sp, cancel: cancel, done: make(chan struct{}), st: Status{Name: sp.Name}}
		s.procs[sp.Name] = p
		s.order = append(s.order, sp.Name)
		s.mu.Unlock()
		if err := s.launch(ctx, p); err != nil {
			cancel()
			// No watcher was started, so close done here. Stop() must never
			// wait forever for a goroutine that does not exist.
			close(p.done)
			return err
		}
		go s.watch(ctx, p)
	}
	return nil
}

func (s *Supervisor) launch(ctx context.Context, p *proc) error {
	cmd := exec.Command(p.spec.Argv[0], p.spec.Argv[1:]...)
	cmd.Env = p.spec.Env
	cmd.Dir = p.spec.Dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if p.spec.LogPath != "" {
		if err := os.MkdirAll(filepath.Dir(p.spec.LogPath), 0o755); err != nil {
			return err
		}
		f, err := os.OpenFile(p.spec.LogPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return err
		}
		cmd.Stdout, cmd.Stderr = f, f
		if err := cmd.Start(); err != nil {
			_ = f.Close()
			p.mu.Lock()
			p.st.State = Failed
			p.mu.Unlock()
			return fmt.Errorf("svc: start %s: %w", p.spec.Name, err)
		}
		// The child has inherited its output descriptors; close the parent's copy.
		_ = f.Close()
	} else if err := cmd.Start(); err != nil {
		p.mu.Lock()
		p.st.State = Failed
		p.mu.Unlock()
		return fmt.Errorf("svc: start %s: %w", p.spec.Name, err)
	}
	p.mu.Lock()
	p.cmd = cmd
	p.st.State, p.st.PID = Running, cmd.Process.Pid
	p.mu.Unlock()
	return nil
}

func (s *Supervisor) watch(ctx context.Context, p *proc) {
	defer close(p.done)
	for {
		p.mu.Lock()
		cmd := p.cmd
		p.mu.Unlock()
		err := cmd.Wait()
		code := 0
		if err != nil {
			code = -1
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			}
		}
		p.mu.Lock()
		p.st.LastExit, p.st.PID = code, 0
		stopping := p.stopping
		p.mu.Unlock()
		if stopping || ctx.Err() != nil || !shouldRestart(p.spec.Restart, code) {
			p.mu.Lock()
			if code != 0 && !stopping {
				p.st.State = Failed
			} else {
				p.st.State = Stopped
			}
			p.mu.Unlock()
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(s.Backoff):
		}
		if err := s.launch(ctx, p); err != nil {
			p.mu.Lock()
			p.st.State = Failed
			p.st.PID = 0
			p.mu.Unlock()
			return
		}
		p.mu.Lock()
		p.st.Restarts++
		p.mu.Unlock()
	}
}

func shouldRestart(policy string, code int) bool {
	switch policy {
	case "always", "unless-stopped":
		return true
	case "on-failure":
		return code != 0
	}
	return false
}

// Stop ends all services in reverse start order.
func (s *Supervisor) Stop() {
	s.mu.Lock()
	order := append([]string(nil), s.order...)
	s.mu.Unlock()
	for i := len(order) - 1; i >= 0; i-- {
		s.stopOne(s.procs[order[i]])
	}
	s.mu.Lock()
	s.procs, s.order = map[string]*proc{}, nil
	s.mu.Unlock()
}

func (s *Supervisor) stopOne(p *proc) {
	p.mu.Lock()
	p.stopping = true
	cmd := p.cmd
	p.mu.Unlock()
	p.cancel()
	if cmd != nil && cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
	select {
	case <-p.done:
	case <-time.After(s.StopGrace):
		if cmd != nil && cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		<-p.done
	}
}

// Status returns a snapshot, in start order.
func (s *Supervisor) Status() []Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Status
	for _, n := range s.order {
		p := s.procs[n]
		p.mu.Lock()
		out = append(out, p.st)
		p.mu.Unlock()
	}
	return out
}
