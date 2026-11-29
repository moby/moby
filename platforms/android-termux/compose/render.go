package compose

import (
	"go.yaml.in/yaml/v3"
)

// Render merges compose files like `docker compose -f a -f b config`:
// variables are expanded, maps merge, lists append, command/entrypoint and
// scalars are replaced by later files. Output is YAML. (Approximation of
// Docker's normalisation: key order is sorted and short syntaxes are kept.)
func Render(files [][]byte, env map[string]string) ([]byte, error) {
	merged := map[string]any{}
	for _, f := range files {
		var m map[string]any
		if err := yaml.Unmarshal(f, &m); err != nil {
			return nil, err
		}
		merged = deepMerge(merged, expand(m, env).(map[string]any), "")
	}
	delete(merged, "version") // Docker ignores and drops it
	return yaml.Marshal(merged)
}

func expand(v any, env map[string]string) any {
	switch t := v.(type) {
	case string:
		return Interpolate(t, env)
	case map[string]any:
		for k, x := range t {
			t[k] = expand(x, env)
		}
		return t
	case []any:
		for i, x := range t {
			t[i] = expand(x, env)
		}
		return t
	}
	return v
}

func deepMerge(a, b map[string]any, key string) map[string]any {
	for k, bv := range b {
		av, ok := a[k]
		if !ok {
			a[k] = bv
			continue
		}
		switch bt := bv.(type) {
		case map[string]any:
			if am, ok := av.(map[string]any); ok {
				a[k] = deepMerge(am, bt, k)
				continue
			}
		case []any:
			if al, ok := av.([]any); ok && k != "command" && k != "entrypoint" {
				a[k] = append(al, bt...)
				continue
			}
		}
		a[k] = bv
	}
	return a
}
