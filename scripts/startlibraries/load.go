package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

// listed is what go list tells of a package of the module.
type listed struct {
	ImportPath   string   `json:"ImportPath"`
	Dir          string   `json:"Dir"`
	Export       string   `json:"Export"`
	GoFiles      []string `json:"GoFiles"`
	TestGoFiles  []string `json:"TestGoFiles"`
	XTestGoFiles []string `json:"XTestGoFiles"`
	TestImports  []string `json:"TestImports"`
	XTestImports []string `json:"XTestImports"`
}

// unit is the files that make one package as its tests are built: a package with its internal tests, or its external tests.
type unit struct {
	path  string
	files []*ast.File
	info  *types.Info
}

// load type-checks every package of the module in dir with its tests, from source, what they import coming from its export data, which is built from the packages
// without their tests: so a tree whose tests no longer compile, as after PlayerStart.Library changes type, is still typed.
func load(fset *token.FileSet, dir string) ([]unit, error) {
	modules, err := goList(dir, "-json=ImportPath,Dir,GoFiles,TestGoFiles,XTestGoFiles,TestImports,XTestImports", "./...")
	if err != nil {
		return nil, err
	}
	imports := []string{"./..."}
	for _, p := range modules {
		imports = append(imports, p.TestImports...)
		imports = append(imports, p.XTestImports...)
	}
	slices.Sort(imports)
	deps, err := goList(dir, append([]string{"-export", "-deps", "-json=ImportPath,Export"}, slices.Compact(imports)...)...)
	if err != nil {
		return nil, err
	}
	exports := map[string]string{}
	for _, p := range deps {
		exports[p.ImportPath] = p.Export
	}
	exported := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) { return os.Open(exports[path]) })

	var units []unit
	for _, p := range modules {
		tested, err := parse(fset, p.Dir, slices.Concat(p.GoFiles, p.TestGoFiles))
		if err != nil {
			return nil, err
		}
		var self *types.Package
		if len(tested) > 0 {
			pkg, info := check(fset, exported, p.ImportPath, tested)
			units = append(units, unit{path: p.ImportPath, files: tested, info: info})
			self = pkg
		}
		external, err := parse(fset, p.Dir, p.XTestGoFiles)
		if err != nil {
			return nil, err
		}
		if len(external) > 0 {
			_, info := check(fset, withPackage{Importer: exported, path: p.ImportPath, pkg: self}, p.ImportPath+"_test", external)
			units = append(units, unit{path: p.ImportPath + "_test", files: external, info: info})
		}
	}
	return units, nil
}

// goList runs go list in dir, which goes past a package that doesn't compile.
func goList(dir string, args ...string) ([]listed, error) {
	cmd := exec.CommandContext(context.Background(), "go", append([]string{"list", "-e"}, args...)...) //nolint:gosec // the arguments are those above
	cmd.Dir, cmd.Stderr = dir, os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	var pkgs []listed
	for d := json.NewDecoder(bytes.NewReader(out)); ; {
		var p listed
		if err := d.Decode(&p); errors.Is(err, io.EOF) {
			return pkgs, nil
		} else if err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		pkgs = append(pkgs, p)
	}
}

func parse(fset *token.FileSet, dir string, names []string) ([]*ast.File, error) {
	var files []*ast.File
	for _, name := range names {
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("parsing: %w", err)
		}
		files = append(files, f)
	}
	return files, nil
}

// check type-checks the files of the package of the path, going past its errors, which are what a tree to rewrite is rewritten for.
func check(fset *token.FileSet, imp types.Importer, path string, files []*ast.File) (*types.Package, *types.Info) {
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	config := types.Config{Importer: imp, Error: func(error) {}}
	pkg, _ := config.Check(path, fset, files, info)
	return pkg, info
}

// withPackage imports the package of the path as checked from source, with what its internal tests export to its external ones.
type withPackage struct {
	types.Importer

	path string
	pkg  *types.Package
}

func (w withPackage) Import(path string) (*types.Package, error) {
	if path == w.path && w.pkg != nil {
		return w.pkg, nil
	}
	return w.Importer.Import(path)
}
