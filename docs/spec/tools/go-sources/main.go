// Command go-sources reads the daemon's Go sources for docs/spec/src/ext/go_sources.py: the
// settings that the fields of its Go structs give, the flags of dockerd, the iptables and nftables
// names that libnetwork creates, and string literals.
//
//	go-sources daemon REPO DIR ROOT
//	go-sources cluster REPO DIR ROOT[=FIELD,...]...
//	go-sources flags REPO DIR...
//	go-sources chains REPO DIR...
//	go-sources strings DIR...
//	go-sources options DIR...
//
// daemon prints the daemon.json keys of the struct ROOT of the package in DIR, by the rules of
// encoding/json: the name in a field's json tag, or the field's name without one. An embedded
// struct without a name in its tag adds its fields, from the package of the repository REPO that
// the declaring file imports. A field tagged "-" and an unexported field give no key.
//
// cluster prints the fields of each ROOT of the package in DIR other than the FIELDs, as paths.
// A field that holds a struct of the package by value is no setting itself: its fields are, after
// its name and a dot. An embedded struct of the package adds its fields, other than the FIELDs.
//
// daemon and cluster print one setting on each line. flags, chains, strings and options read the
// Go files under the DIRs, tests left out, and print one JSON value:
//
//   - flags prints the names of the flags that a pflag FlagSet defines, and their shorthands, such
//     as "-D".
//   - chains prints {"ipt-chain": [...], "nft-chain": [...], "nft-table": [...]}: the names of the
//     iptables chains, nftables chains and nftables tables that the code creates on linux.
//
// flags and chains type-check each package with go/types, for each platform with the files that
// its build constraints select, and the packages of the repository REPO that it imports
// (typed.go).
//
//   - strings prints the interpreted string literals.
//   - options prints {"names": [...], "suffixes": [...]}: the string literals, the names that
//     concatenations make, and the suffixes of those concatenations, for the :drvopt: role.
//
// Every reader works on the syntax tree, so that text in a comment is no call and no literal.
// daemon, cluster, strings and options parse the sources with go/parser, without type-checking,
// and read every Go file of a package other than its tests, whatever its build constraints, so
// that a struct gives the fields of each platform's definition.
package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) > 1 && slices.Contains([]string{"flags", "chains", "strings", "options"}, os.Args[1]) {
		if err := sources(os.Args[1], os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	keys, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, k := range keys {
		fmt.Println(k)
	}
}

func run(args []string) ([]string, error) {
	if len(args) < 4 || (args[0] == "daemon" && len(args) != 4) {
		return nil, errors.New("usage: go-sources daemon REPO DIR ROOT | go-sources cluster REPO DIR ROOT[=FIELD,...]...")
	}
	r, err := newRepo(args[1])
	if err != nil {
		return nil, err
	}
	keys := map[string]struct{}{}
	switch args[0] {
	case "daemon":
		err = r.daemonKeys(args[2], args[3], keys)
	case "cluster":
		roots := map[string][]string{}
		for _, a := range args[3:] {
			root, fields, _ := strings.Cut(a, "=")
			roots[root] = nil
			if fields != "" {
				roots[root] = strings.Split(fields, ",")
			}
		}
		err = r.clusterKeys(args[2], roots, keys)
	default:
		err = fmt.Errorf("unknown kind %q: daemon or cluster", args[0])
	}
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(keys))
	for k := range keys {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, nil
}

// definition is one declaration of a struct type, and the file that declares it.
type definition struct {
	st       *ast.StructType
	file     *ast.File
	filename string
}

// pkg is the struct types of a Go package, each with the declarations of the type in the
// package's files: a platform's file can declare a type of its own.
type pkg struct {
	dir     string
	name    string
	structs map[string][]definition
}

type repo struct {
	root    string
	modules map[string]string // the directory of each Go module, by module path
	parsed  map[string]*pkg
}

func newRepo(root string) (*repo, error) {
	r := &repo{root: root, modules: map[string]string{}, parsed: map[string]*pkg{}}
	gomods, err := filepath.Glob(filepath.Join(root, "*", "go.mod"))
	if err != nil {
		return nil, err
	}
	for _, gomod := range append([]string{filepath.Join(root, "go.mod")}, gomods...) {
		data, err := os.ReadFile(gomod) //nolint:gosec // G703: the repository is an argument of the program
		if errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(string(data), "\n") {
			line, _, _ = strings.Cut(line, "//")
			if f := strings.Fields(line); len(f) == 2 && f[0] == "module" {
				r.modules[strings.Trim(f[1], `"`)] = filepath.Dir(gomod)
				break
			}
		}
	}
	return r, nil
}

// load parses the package in dir, once.
func (r *repo) load(dir string) (*pkg, error) {
	if p, ok := r.parsed[dir]; ok {
		return p, nil
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	names := map[string]int{}
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
		names[f.Name.Name]++
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s: no Go files", dir)
	}
	// A file of another package, such as a generator that a build constraint ignores, is not read.
	p := &pkg{dir: dir, structs: map[string][]definition{}}
	for n, c := range names {
		if c > names[p.name] || (c == names[p.name] && n < p.name) {
			p.name = n
		}
	}
	for _, f := range files {
		if f.Name.Name != p.name {
			continue
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, s := range gd.Specs {
				ts := s.(*ast.TypeSpec)
				if st, ok := ts.Type.(*ast.StructType); ok {
					p.structs[ts.Name.Name] = append(p.structs[ts.Name.Name], definition{st, f, fset.Position(f.Package).Filename})
				}
			}
		}
	}
	r.parsed[dir] = p
	return p, nil
}

// dir is the directory of the package with the import path ip, or "" for a package that the
// repository does not hold, such as one of the standard library.
func (r *repo) dir(ip string) string {
	best := ""
	for m := range r.modules {
		if (ip == m || strings.HasPrefix(ip, m+"/")) && len(m) > len(best) {
			best = m
		}
	}
	if best != "" {
		return filepath.Join(r.modules[best], filepath.FromSlash(strings.TrimPrefix(ip[len(best):], "/")))
	}
	if v := filepath.Join(r.root, "vendor", filepath.FromSlash(ip)); isDir(v) {
		return v
	}
	return ""
}

func isDir(p string) bool {
	fi, err := os.Stat(p) //nolint:gosec // G703: the repository is an argument of the program
	return err == nil && fi.IsDir()
}

// resolve gives the package and the name of the type that the expression x names in the file of
// d, a struct of p, with no pointer: a nil package for a type of a package that the repository
// does not hold. An import is scoped to its file, so the file's imports name the package.
func (r *repo) resolve(p *pkg, d definition, x ast.Expr) (*pkg, string, error) {
	if s, ok := x.(*ast.StarExpr); ok {
		x = s.X
	}
	switch t := x.(type) {
	case *ast.Ident:
		return p, t.Name, nil
	case *ast.SelectorExpr:
		alias, ok := t.X.(*ast.Ident)
		if !ok {
			break
		}
		for _, spec := range d.file.Imports {
			ip, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return nil, "", err
			}
			name := guessName(ip)
			if spec.Name != nil {
				name = spec.Name.Name
			}
			// A package of the repository is loaded only for its name, or when the name matches.
			var other *pkg
			if dir := r.dir(ip); dir != "" && (spec.Name == nil || name == alias.Name) {
				if other, err = r.load(dir); err != nil {
					return nil, "", err
				}
				if spec.Name == nil {
					name = other.name
				}
			}
			if name == alias.Name {
				return other, t.Sel.Name, nil
			}
		}
		return nil, "", fmt.Errorf("%s: %s names a package that the file does not import", d.filename,
			types.ExprString(x))
	default:
	}
	return nil, "", fmt.Errorf("%s: cannot read the type %s", p.dir, types.ExprString(x))
}

// guessName is the name of the package of a path outside the repository, by the convention that it
// is the last element of the path, without a major version.
func guessName(ip string) string {
	elems := strings.Split(ip, "/")
	name := elems[len(elems)-1]
	if len(elems) > 1 && len(name) > 1 && name[0] == 'v' && strings.Trim(name[1:], "0123456789") == "" {
		name = elems[len(elems)-2]
	}
	if i := strings.Index(name, ".v"); i > 0 {
		name = name[:i]
	}
	return strings.ReplaceAll(name, "-", "_")
}

// jsonTag is the json tag of a field, and whether the field has one.
func jsonTag(f *ast.Field) (string, bool) {
	if f.Tag == nil {
		return "", false
	}
	tag, err := strconv.Unquote(f.Tag.Value)
	if err != nil {
		return "", false
	}
	return reflect.StructTag(tag).Lookup("json")
}

type seenKey struct{ dir, name string }

func (r *repo) daemonKeys(dir, root string, keys map[string]struct{}) error {
	p, err := r.load(dir)
	if err != nil {
		return err
	}
	if _, ok := p.structs[root]; !ok {
		return fmt.Errorf("%s: no struct %s", dir, root)
	}
	var walk func(p *pkg, name string, seen []seenKey) error
	walk = func(p *pkg, name string, seen []seenKey) error {
		k := seenKey{p.dir, name}
		if slices.Contains(seen, k) {
			return nil
		}
		seen = append(slices.Clip(seen), k)
		for _, d := range p.structs[name] {
			for _, f := range d.st.Fields.List {
				tag, _ := jsonTag(f)
				tagName, _, _ := strings.Cut(tag, ",")
				if tag == "-" {
					continue
				}
				if len(f.Names) > 0 {
					for _, n := range f.Names {
						if !n.IsExported() {
							continue
						}
						if tagName != "" {
							keys[tagName] = struct{}{}
						} else {
							keys[n.Name] = struct{}{}
						}
					}
					continue
				}
				if tagName != "" {
					keys[tagName] = struct{}{}
					continue
				}
				other, typeName, err := r.resolve(p, d, f.Type)
				if err != nil {
					return err
				}
				if other == nil || other.structs[typeName] == nil {
					return fmt.Errorf("%s: %s embeds %s, which is not a struct that the repository declares",
						p.dir, name, types.ExprString(f.Type))
				}
				if err := walk(other, typeName, seen); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walk(p, root, nil)
}

func (r *repo) clusterKeys(dir string, roots map[string][]string, keys map[string]struct{}) error {
	p, err := r.load(dir)
	if err != nil {
		return err
	}
	var walk func(name, prefix string, leaveOut, seen []string) error
	walk = func(name, prefix string, leaveOut, seen []string) error {
		defs, ok := p.structs[name]
		if !ok {
			return fmt.Errorf("%s: no struct %s", dir, name)
		}
		if slices.Contains(seen, name) {
			return nil
		}
		seen = append(slices.Clip(seen), name)
		for _, d := range defs {
			for _, f := range d.st.Fields.List {
				if tag, _ := jsonTag(f); tag == "-" {
					continue
				}
				if len(f.Names) == 0 {
					t := f.Type
					if s, ok := t.(*ast.StarExpr); ok {
						t = s.X
					}
					if err := walk(types.ExprString(t), prefix, leaveOut, seen); err != nil {
						return err
					}
					continue
				}
				id, byValue := f.Type.(*ast.Ident)
				for _, n := range f.Names {
					if !n.IsExported() || slices.Contains(leaveOut, n.Name) {
						continue
					}
					if byValue && p.structs[id.Name] != nil {
						if err := walk(id.Name, prefix+n.Name+".", nil, seen); err != nil {
							return err
						}
					} else {
						keys[prefix+n.Name] = struct{}{}
					}
				}
			}
		}
		return nil
	}
	for root, leaveOut := range roots {
		if err := walk(root, "", leaveOut, nil); err != nil {
			return err
		}
	}
	return nil
}
