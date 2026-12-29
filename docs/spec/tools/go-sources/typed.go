package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// importer type-checks the packages of the repository's own modules, and the vendored packages of
// typed, from the repository's sources, for one platform. It reads any other import as an empty
// package.
type importer struct {
	r     *repo
	typed map[string]bool
	goos  string
	fset  *token.FileSet
	cache map[string]*types.Package
}

func (im *importer) Import(path string) (*types.Package, error) {
	if p, ok := im.cache[path]; ok {
		return p, nil
	}
	dir := im.r.dir(path)
	if dir == "" || !(im.typed[path] || im.r.inModule(path)) {
		p := types.NewPackage(path, guessName(path))
		p.MarkComplete()
		im.cache[path] = p
		return p, nil
	}
	files, err := platformFiles(im.fset, dir, im.goos)
	if err != nil {
		return nil, err
	}
	p, _ := im.check(path, files, nil)
	im.cache[path] = p
	return p, nil
}

// check type-checks files as the package path. The errors of the empty packages that stand for
// other imports are expected and ignored: the checker still types each expression that it can.
func (im *importer) check(path string, files []*ast.File, info *types.Info) (*types.Package, error) {
	conf := types.Config{Importer: im, Error: func(error) {}, FakeImportC: true}
	return conf.Check(path, im.fset, files, info)
}

// platformFiles parses the Go files of the package in dir that the build constraints select for
// goos, tests left out.
func platformFiles(fset *token.FileSet, dir, goos string) ([]*ast.File, error) {
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = goos, "amd64", true
	entries, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	names := map[string]int{}
	for _, p := range entries {
		name := filepath.Base(p)
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		if ok, err := ctx.MatchFile(dir, name); err != nil || !ok {
			continue
		}
		f, _ := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if f != nil {
			files = append(files, f)
			names[f.Name.Name]++
		}
	}
	// A file of another package, such as a generator that a build constraint ignores, is not read.
	best := ""
	for n, c := range names {
		if c > names[best] || (c == names[best] && n < best) {
			best = n
		}
	}
	out := files[:0]
	for _, f := range files {
		if f.Name.Name == best {
			out = append(out, f)
		}
	}
	return out, nil
}

// typedFile is a file of a type-checked package, with the types that go/types gives it.
type typedFile struct {
	*ast.File
	info *types.Info
}

// str is the constant string value of x, if it has one.
func (f typedFile) str(x ast.Expr) (string, bool) {
	tv := f.info.Types[x]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}

// callee is the function or method that call calls, if go/types knows it.
func (f typedFile) callee(call *ast.CallExpr) *types.Func {
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.SelectorExpr:
		if sel := f.info.Selections[fun]; sel != nil {
			fn, _ := sel.Obj().(*types.Func)
			return fn
		}
		fn, _ := f.info.Uses[fun.Sel].(*types.Func)
		return fn
	case *ast.Ident:
		fn, _ := f.info.Uses[fun].(*types.Func)
		return fn
	}
	return nil
}

// isNamed reports whether t, or the type it points to, is the type pkg.name.
func isNamed(t types.Type, pkg, name string) bool {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	n, _ := t.(*types.Named)
	return n != nil && n.Obj().Name() == name && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == pkg
}

// param is the index of fn's parameter called name, or -1.
func param(fn *types.Func, name string) int {
	sig := fn.Type().(*types.Signature)
	for i := range sig.Params().Len() {
		if sig.Params().At(i).Name() == name {
			return i
		}
	}
	return -1
}

// inModule reports whether the package path is in one of the repository's own modules.
func (r *repo) inModule(path string) bool {
	for m := range r.modules {
		if path == m || strings.HasPrefix(path, m+"/") {
			return true
		}
	}
	return false
}

// importPath is the import path of the package in dir, by the modules of the repository, or dir
// outside them.
func (r *repo) importPath(dir string) string {
	best, bestDir := "", ""
	for m, d := range r.modules {
		if rel, err := filepath.Rel(d, dir); err == nil && rel != ".." && !strings.HasPrefix(rel, "../") && len(d) > len(bestDir) {
			best, bestDir = m, d
			if rel != "." {
				best = m + "/" + filepath.ToSlash(rel)
			}
		}
	}
	if best == "" {
		return dir
	}
	return best
}

// typedWalk type-checks each package under dirs for each of platforms, with the packages of the
// repository at repoRoot and the vendored packages of typed type-checked from its sources and every
// other import an empty package, and calls visit with the files of each platform.
func typedWalk(repoRoot string, dirs, platforms, typed []string, visit func([]typedFile)) error {
	r, err := newRepo(repoRoot)
	if err != nil {
		return err
	}
	if len(r.modules) == 0 {
		return fmt.Errorf("%s has no go.mod: it is not the repository", repoRoot)
	}
	var pkgDirs []string
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if p == dir && errors.Is(err, fs.ErrNotExist) {
				return filepath.SkipDir
			}
			if err != nil {
				return err
			}
			if d.IsDir() {
				pkgDirs = append(pkgDirs, p)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	typedSet := map[string]bool{}
	for _, t := range typed {
		typedSet[t] = true
	}
	for _, goos := range platforms {
		var all []typedFile
		im := &importer{r: r, typed: typedSet, goos: goos, fset: token.NewFileSet(), cache: map[string]*types.Package{}}
		for _, dir := range pkgDirs {
			files, err := platformFiles(im.fset, dir, goos)
			if err != nil {
				return err
			}
			if len(files) == 0 {
				continue
			}
			info := &types.Info{
				Types:      map[ast.Expr]types.TypeAndValue{},
				Defs:       map[*ast.Ident]types.Object{},
				Uses:       map[*ast.Ident]types.Object{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			_, _ = im.check(r.importPath(dir), files, info)
			for _, f := range files {
				all = append(all, typedFile{f, info})
			}
		}
		visit(all)
	}
	return nil
}

// flags gives the names of the flags that the packages under dirs define on a pflag FlagSet, and
// their shorthands, such as "-D", on any of linux, windows, darwin and freebsd: the constant values
// of the name and shorthand arguments of each call of a FlagSet method with a name and a usage
// parameter, such as StringVarP(p *string, name, shorthand string, value string, usage string).
// repoRoot holds the vendored pflag and cobra.
func flags(repoRoot string, dirs []string) ([]string, error) {
	const pflag = "github.com/spf13/pflag"
	out := map[string]struct{}{}
	err := typedWalk(repoRoot, dirs, []string{"linux", "windows", "darwin", "freebsd"},
		[]string{pflag, "github.com/spf13/cobra"}, func(files []typedFile) {
			for _, f := range files {
				ast.Inspect(f.File, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					fn := f.callee(call)
					if fn == nil {
						return true
					}
					recv := fn.Type().(*types.Signature).Recv()
					if recv == nil || !isNamed(recv.Type(), pflag, "FlagSet") || param(fn, "usage") < 0 {
						return true
					}
					if i := param(fn, "name"); i >= 0 && i < len(call.Args) {
						if s, ok := f.str(call.Args[i]); ok && s != "" {
							out[s] = struct{}{}
						}
					}
					if i := param(fn, "shorthand"); i >= 0 && i < len(call.Args) {
						if s, ok := f.str(call.Args[i]); ok && s != "" {
							out["-"+s] = struct{}{}
						}
					}
					return true
				})
			}
		})
	return sorted(out), err
}

// forwarders gives the functions of files that pass one of their parameters, unchanged, as the
// argument of a parameter of a function of creators, such as a method with a name parameter that
// creates the table of that name, as their key and the indexes of those parameters, with
// creators: calls of them create the same things.
func forwarders(files []typedFile, creators map[string][]int) map[string][]int {
	out := maps.Clone(creators)
	for changed := true; changed; {
		changed = false
		for _, f := range files {
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				fn, _ := f.info.Defs[fd.Name].(*types.Func)
				if fn == nil {
					continue
				}
				if _, ok := out[fn.FullName()]; ok {
					continue
				}
				params := fn.Type().(*types.Signature).Params()
				// a parameter that the function assigns is not passed unchanged
				assigned := map[types.Object]bool{}
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					if as, ok := n.(*ast.AssignStmt); ok {
						for _, l := range as.Lhs {
							if id, ok := ast.Unparen(l).(*ast.Ident); ok {
								assigned[f.info.Uses[id]] = true
							}
						}
					}
					return true
				})
				var idx []int
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					callee := f.callee(call)
					if callee == nil {
						return true
					}
					for _, i := range out[callee.FullName()] {
						if i >= len(call.Args) {
							continue
						}
						id, ok := ast.Unparen(call.Args[i]).(*ast.Ident)
						if !ok || assigned[f.info.Uses[id]] {
							continue
						}
						for j := range params.Len() {
							if f.info.Uses[id] == params.At(j) && !slices.Contains(idx, j) {
								idx = append(idx, j)
							}
						}
					}
					return true
				})
				if len(idx) > 0 {
					out[fn.FullName()] = idx
					changed = true
				}
			}
		}
	}
	return out
}

// chains gives the names of the iptables chains, nftables chains and nftables tables that the
// packages under dirs create on linux, by the types that go/types gives the code that creates
// them: the constant name of
//   - an iptables chain: the name argument of IPTable.NewChain, or the argument after "-N" of an
//     IPTable.Raw, RawCombinedOutput or RawCombinedOutputNative call;
//   - an nftables chain: the Name of a BaseChain or Chain composite literal of libnetwork's
//     nftables package;
//   - an nftables table: the name argument of that package's NewTable.
//
// A call of a function that passes its own parameter as one of those arguments counts as well,
// such as osl's Namespace.ApplyNFTable for NewTable. A name built at run time, such as a chain of
// each network, is none.
func chains(repoRoot string, dirs []string) (ipt, nftChains, nftTables []string, err error) {
	const (
		iptPkg = "github.com/moby/moby/v2/daemon/libnetwork/iptables"
		nftPkg = "github.com/moby/moby/v2/daemon/libnetwork/internal/nftables"
	)
	i, c, t := map[string]struct{}{}, map[string]struct{}{}, map[string]struct{}{}
	add := func(m map[string]struct{}, f typedFile, x ast.Expr) {
		if s, ok := f.str(x); ok && s != "" {
			m[s] = struct{}{}
		}
	}
	err = typedWalk(repoRoot, dirs, []string{"linux"}, nil, func(files []typedFile) {
		tables := forwarders(files, map[string][]int{nftPkg + ".NewTable": {1}})
		newChains := forwarders(files, map[string][]int{"(" + iptPkg + ".IPTable).NewChain": {0}})
		raw := map[string]bool{}
		for _, m := range []string{"Raw", "RawCombinedOutput", "RawCombinedOutputNative"} {
			raw["("+iptPkg+".IPTable)."+m] = true
		}
		for _, f := range files {
			ast.Inspect(f.File, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CompositeLit:
					tv, ok := f.info.Types[n]
					if !ok || !(isNamed(tv.Type, nftPkg, "BaseChain") || isNamed(tv.Type, nftPkg, "Chain")) {
						return true
					}
					for _, e := range n.Elts {
						if kv, ok := e.(*ast.KeyValueExpr); ok {
							if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "Name" {
								add(c, f, kv.Value)
							}
						}
					}
				case *ast.CallExpr:
					fn := f.callee(n)
					if fn == nil {
						return true
					}
					key := fn.FullName()
					for _, p := range tables[key] {
						if p < len(n.Args) {
							add(t, f, n.Args[p])
						}
					}
					for _, p := range newChains[key] {
						if p < len(n.Args) {
							add(i, f, n.Args[p])
						}
					}
					if raw[key] {
						for k := 0; k+1 < len(n.Args); k++ {
							if s, ok := f.str(n.Args[k]); ok && s == "-N" {
								add(i, f, n.Args[k+1])
							}
						}
					}
				}
				return true
			})
		}
	})
	return sorted(i), sorted(c), sorted(t), err
}
