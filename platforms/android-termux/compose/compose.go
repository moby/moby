// Package compose reads a useful subset of docker-compose.yml and decides,
// per service, how it can run on Android/Termux (no root).
package compose

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Service struct {
	Name        string
	Image       string
	Command     []string
	Entrypoint  []string
	Environment map[string]string
	Ports       []string
	Volumes     []string
	DependsOn   []string
	Restart     string
	User        string
	WorkingDir  string
	Privileged  bool
	CapAdd      []string
	NetworkMode string
	Devices     []string
	Build       bool
	ConfigOnly  bool // no image/build: never started (e.g. Umbrel app_proxy)
	Platform    string
	Unsupported []string // keys seen but not implemented
}

type Project struct {
	Name     string
	Services map[string]*Service
}

var known = map[string]bool{
	"image": true, "command": true, "entrypoint": true, "environment": true,
	"ports": true, "volumes": true, "depends_on": true, "restart": true,
	"user": true, "working_dir": true, "privileged": true, "cap_add": true,
	"network_mode": true, "devices": true, "build": true, "platform": true,
	"container_name": true, "hostname": true, "stop_grace_period": true,
	"labels": true, "expose": true, "extra_hosts": true, "networks": true,
	"env_file": true, "healthcheck": true, "init": true, "tty": true,
	"stdin_open": true, "pull_policy": true, "logging": true,
}

var varRe = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(?::?-([^}]*))?\}|\$\$`)

// Interpolate expands ${VAR}, ${VAR:-default} and $$ using env.
func Interpolate(s string, env map[string]string) string {
	return varRe.ReplaceAllStringFunc(s, func(m string) string {
		if m == "$$" {
			return "$"
		}
		sub := varRe.FindStringSubmatch(m)
		if v, ok := env[sub[1]]; ok && v != "" {
			return v
		}
		return sub[2]
	})
}

func strList(n *yaml.Node, env map[string]string) []string {
	var out []string
	switch n.Kind {
	case yaml.ScalarNode:
		out = strings.Fields(Interpolate(n.Value, env))
	case yaml.SequenceNode:
		for _, c := range n.Content {
			out = append(out, Interpolate(c.Value, env))
		}
	}
	return out
}

func envMap(n *yaml.Node, env map[string]string) map[string]string {
	out := map[string]string{}
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			out[n.Content[i].Value] = Interpolate(n.Content[i+1].Value, env)
		}
	case yaml.SequenceNode:
		for _, c := range n.Content {
			k, v, _ := strings.Cut(Interpolate(c.Value, env), "=")
			out[k] = v
		}
	}
	return out
}

// Parse reads compose YAML. env supplies variables for interpolation.
func Parse(data []byte, env map[string]string) (*Project, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("compose: invalid yaml: %w", err)
	}
	if len(root.Content) == 0 || root.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("compose: top level must be a mapping")
	}
	p := &Project{Services: map[string]*Service{}}
	top := root.Content[0]
	for i := 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value != "services" {
			continue
		}
		sv := top.Content[i+1]
		for j := 0; j+1 < len(sv.Content); j += 2 {
			s, err := parseService(sv.Content[j].Value, sv.Content[j+1], env)
			if err != nil {
				return nil, err
			}
			p.Services[s.Name] = s
		}
	}
	if len(p.Services) == 0 {
		return nil, fmt.Errorf("compose: no services defined")
	}
	for _, s := range p.Services {
		for _, d := range s.DependsOn {
			if _, ok := p.Services[d]; !ok {
				return nil, fmt.Errorf("compose: service %q depends on unknown service %q", s.Name, d)
			}
		}
	}
	return p, nil
}

func parseService(name string, n *yaml.Node, env map[string]string) (*Service, error) {
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("compose: service %q must be a mapping", name)
	}
	s := &Service{Name: name, Environment: map[string]string{}}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i].Value, n.Content[i+1]
		switch k {
		case "image":
			s.Image = Interpolate(v.Value, env)
		case "command":
			s.Command = strList(v, env)
		case "entrypoint":
			s.Entrypoint = strList(v, env)
		case "environment":
			s.Environment = envMap(v, env)
		case "ports":
			s.Ports = strList(v, env)
		case "volumes":
			s.Volumes = strList(v, env)
		case "depends_on":
			if v.Kind == yaml.MappingNode {
				for j := 0; j+1 < len(v.Content); j += 2 {
					s.DependsOn = append(s.DependsOn, v.Content[j].Value)
				}
			} else {
				s.DependsOn = strList(v, env)
			}
			sort.Strings(s.DependsOn)
		case "restart":
			s.Restart = v.Value
		case "user":
			s.User = Interpolate(v.Value, env)
		case "working_dir":
			s.WorkingDir = v.Value
		case "privileged":
			s.Privileged = v.Value == "true"
		case "cap_add":
			s.CapAdd = strList(v, env)
		case "network_mode":
			s.NetworkMode = v.Value
		case "devices":
			s.Devices = strList(v, env)
		case "build":
			s.Build = true
		case "platform":
			s.Platform = v.Value
		}
		if !known[k] {
			s.Unsupported = append(s.Unsupported, k)
		}
	}
	s.ConfigOnly = s.Image == "" && !s.Build
	return s, nil
}

// Order returns service names so dependencies come first.
func (p *Project) Order() ([]string, error) {
	var names []string
	for n := range p.Services {
		names = append(names, n)
	}
	sort.Strings(names)
	state := map[string]int{}
	var out []string
	var visit func(string) error
	visit = func(n string) error {
		switch state[n] {
		case 1:
			return fmt.Errorf("compose: dependency cycle at %q", n)
		case 2:
			return nil
		}
		state[n] = 1
		for _, d := range p.Services[n].DependsOn {
			if err := visit(d); err != nil {
				return err
			}
		}
		state[n] = 2
		out = append(out, n)
		return nil
	}
	for _, n := range names {
		if err := visit(n); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// ReadFile is a convenience wrapper around Parse.
func ReadFile(path string, env map[string]string) (*Project, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b, env)
}
