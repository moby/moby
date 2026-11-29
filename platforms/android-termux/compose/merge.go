package compose

// ParseFiles reads several compose files like `docker compose -f a -f b`:
// later files override scalars and add to maps and lists.
func ParseFiles(files [][]byte, env map[string]string) (*Project, error) {
	var out *Project
	for _, f := range files {
		p, err := Parse(f, env)
		if err != nil {
			return nil, err
		}
		if out == nil {
			out = p
			continue
		}
		for name, s := range p.Services {
			if old, ok := out.Services[name]; ok {
				merge(old, s)
			} else {
				out.Services[name] = s
			}
		}
	}
	return out, nil
}

func merge(a, b *Service) {
	set := func(dst *string, v string) {
		if v != "" {
			*dst = v
		}
	}
	set(&a.Image, b.Image)
	set(&a.Restart, b.Restart)
	set(&a.User, b.User)
	set(&a.WorkingDir, b.WorkingDir)
	set(&a.NetworkMode, b.NetworkMode)
	set(&a.Platform, b.Platform)
	if b.Command != nil {
		a.Command = b.Command
	}
	if b.Entrypoint != nil {
		a.Entrypoint = b.Entrypoint
	}
	for k, v := range b.Environment {
		a.Environment[k] = v
	}
	a.Ports = append(a.Ports, b.Ports...)
	a.Volumes = append(a.Volumes, b.Volumes...)
	a.CapAdd = append(a.CapAdd, b.CapAdd...)
	a.Devices = append(a.Devices, b.Devices...)
	a.DependsOn = append(a.DependsOn, b.DependsOn...)
	a.Unsupported = append(a.Unsupported, b.Unsupported...)
	a.Privileged = a.Privileged || b.Privileged
	a.Build = a.Build || b.Build
	a.ConfigOnly = a.Image == "" && !a.Build
}
