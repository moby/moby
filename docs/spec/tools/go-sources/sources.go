package main

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// files parses every Go file under dirs, tests left out, whatever its build constraints. A file
// that does not parse gives the declarations that the parser could read, and a directory that
// does not exist holds none.
func files(dirs []string) ([]*ast.File, error) {
	fset := token.NewFileSet()
	var out []*ast.File
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if p == dir && errors.Is(err, fs.ErrNotExist) {
				return filepath.SkipDir
			}
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			f, _ := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
			if f != nil {
				out = append(out, f)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// stringLit is the value of x, an interpreted string literal: no raw string, whose text is not
// a name.
func stringLit(x ast.Expr) (string, bool) {
	lit, ok := x.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING || !strings.HasPrefix(lit.Value, `"`) {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

// lastName is the name that x, an identifier or a qualified identifier such as opts.FlagTLS,
// ends with.
func lastName(x ast.Expr) string {
	switch t := x.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	default:
		return ""
	}
}

// definitions calls f for each name set to a value: each name of a const or var declaration, and
// each identifier that an assignment with "=" sets. A field, such as t.Prefix, is not a name.
func definitions(parsed []*ast.File, f func(name string, value ast.Expr)) {
	for _, file := range parsed {
		ast.Inspect(file, func(n ast.Node) bool {
			switch s := n.(type) {
			case *ast.ValueSpec:
				for i, name := range s.Names {
					if i < len(s.Values) {
						f(name.Name, s.Values[i])
					}
				}
			case *ast.AssignStmt:
				if s.Tok != token.ASSIGN || len(s.Lhs) != len(s.Rhs) {
					break
				}
				for i, lhs := range s.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						f(id.Name, s.Rhs[i])
					}
				}
			default:
			}
			return true
		})
	}
}

// stringsOf prints the interpreted string literals of the Go files under dirs.
func stringsOf(dirs []string) ([]string, error) {
	parsed, err := files(dirs)
	if err != nil {
		return nil, err
	}
	out := map[string]struct{}{}
	for _, f := range parsed {
		ast.Inspect(f, func(n ast.Node) bool {
			if x, ok := n.(ast.Expr); ok {
				if s, ok := stringLit(x); ok {
					out[s] = struct{}{}
				}
			}
			return true
		})
	}
	return sorted(out), nil
}

// concat is a concatenation of a name and a literal that starts with ".", such as
// DriverPrefix + ".mtu", and the name that it sets, if any.
type concat struct{ target, prefix, suffix string }

// options gives the names of the options that the Go files under dirs define: their string
// literals; and the values of their concatenations of a named string and a literal that starts
// with ".", such as DriverPrefix + ".mtu", where DriverPrefix is Prefix + ".driver" and Prefix is
// "com.docker.network", that start with "com.docker."; and the suffixes of those concatenations,
// such as ".overlay.vxlanid_list". A name has each value that some package gives it.
func options(dirs []string) (names, suffixes []string, _ error) {
	literals, err := stringsOf(dirs)
	if err != nil {
		return nil, nil, err
	}
	parsed, _ := files(dirs)
	values := map[string]map[string]struct{}{}
	add := func(name, value string) {
		if values[name] == nil {
			values[name] = map[string]struct{}{}
		}
		values[name][value] = struct{}{}
	}
	var concats []concat
	split := func(x ast.Expr) (string, string, bool) {
		b, ok := x.(*ast.BinaryExpr)
		if !ok || b.Op != token.ADD {
			return "", "", false
		}
		s, ok := stringLit(b.Y)
		if !ok || !strings.HasPrefix(s, ".") || lastName(b.X) == "" {
			return "", "", false
		}
		return lastName(b.X), s, true
	}
	assigned := map[ast.Expr]bool{}
	definitions(parsed, func(name string, value ast.Expr) {
		if s, ok := stringLit(value); ok {
			add(name, s)
		} else if prefix, suffix, ok := split(value); ok {
			concats = append(concats, concat{name, prefix, suffix})
			assigned[value] = true
		}
	})
	// a concatenation that sets no name, such as one passed to a function
	for _, f := range parsed {
		ast.Inspect(f, func(n ast.Node) bool {
			if x, ok := n.(ast.Expr); ok && !assigned[x] {
				if prefix, suffix, ok := split(x); ok {
					concats = append(concats, concat{"", prefix, suffix})
				}
			}
			return true
		})
	}
	nameSet, suffixSet := map[string]struct{}{}, map[string]struct{}{}
	for _, l := range literals {
		nameSet[l] = struct{}{}
	}
	for range 4 { // a concatenation of a concatenation, a few levels deep
		for _, c := range concats {
			for _, v := range sorted(values[c.prefix]) {
				if c.target != "" {
					add(c.target, v+c.suffix)
				}
				// only the concatenations that make Docker's own options, not file names
				// such as path + ".hash"
				if strings.HasPrefix(v, "com.docker.") {
					nameSet[v+c.suffix] = struct{}{}
					suffixSet[c.suffix] = struct{}{}
				}
			}
		}
	}
	return sorted(nameSet), sorted(suffixSet), nil
}

func sorted(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// sources prints, as JSON, what the reader kind gives for the Go files under dirs.
func sources(kind string, dirs []string) error {
	if len(dirs) == 0 || ((kind == "flags" || kind == "chains") && len(dirs) < 2) {
		return errors.New("usage: go-sources flags REPO DIR... | go-sources chains REPO DIR... | go-sources strings DIR... | go-sources options DIR...")
	}
	var v any
	var err error
	switch kind {
	case "flags":
		v, err = flags(dirs[0], dirs[1:])
	case "chains":
		var ipt, nftChains, nftTables []string
		ipt, nftChains, nftTables, err = chains(dirs[0], dirs[1:])
		v = map[string][]string{"ipt-chain": ipt, "nft-chain": nftChains, "nft-table": nftTables}
	case "strings":
		v, err = stringsOf(dirs)
	default:
		var names, suffixes []string
		names, suffixes, err = options(dirs)
		v = map[string][]string{"names": names, "suffixes": suffixes}
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(v)
}
