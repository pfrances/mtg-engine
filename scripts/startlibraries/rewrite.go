package main

import (
	"bytes"
	"cmp"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strconv"
)

const enginePath = "mtg-engine/engine"

// rewritten is a file once rewritten.
type rewritten struct {
	src     []byte
	sites   int      // the libraries wrapped
	refused []string // where one is that the rewrite leaves to its author, and why
}

// rewriter gathers what to insert in a file, or replace in it, for each library it writes that isn't yet an engine.Library.
type rewriter struct {
	fset    *token.FileSet
	info    *types.Info
	engine  string // what names engine in the file, with its dot; empty in engine itself
	edits   []edit
	sites   int
	refused []string
}

// edit replaces the bytes of the source from start to end with text.
type edit struct {
	start, end int
	text       string
}

// rewriteFile returns the source of the file of the package of the path, with every library it gives a PlayerStart made an engine.Library.
func rewriteFile(fset *token.FileSet, f *ast.File, src []byte, info *types.Info, path string) (rewritten, error) {
	name, imported := engineName(f)
	r := &rewriter{fset: fset, info: info}
	if path != enginePath && name != "." {
		r.engine = name + "."
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			r.literal(n)
		case *ast.AssignStmt:
			r.assignment(n)
		}
		return true
	})
	if len(r.edits) == 0 {
		return rewritten{src: src, refused: r.refused}, nil
	}
	if path != enginePath && !imported {
		r.importEngine(f)
	}
	out, err := format.Source(apply(src, r.edits))
	if err != nil {
		return rewritten{}, fmt.Errorf("formatting %s: %w", filepath.Base(fset.Position(f.Pos()).Filename), err)
	}
	return rewritten{src: out, sites: r.sites, refused: r.refused}, nil
}

// engineName returns what the file names engine, and whether it imports it.
func engineName(f *ast.File) (string, bool) {
	for _, spec := range f.Imports {
		if path, err := strconv.Unquote(spec.Path.Value); err == nil && path == enginePath {
			if spec.Name != nil {
				return spec.Name.Name, true
			}
			return "engine", true
		}
	}
	return "engine", false
}

// literal rewrites the library of a PlayerStart literal.
func (r *rewriter) literal(lit *ast.CompositeLit) {
	if !isPlayerStart(r.info.TypeOf(lit)) {
		return
	}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			r.refuse(lit, "a PlayerStart without field names")
			return
		}
		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Library" {
			r.value(kv.Value)
		}
	}
}

// assignment rewrites what is assigned to the library of a PlayerStart.
func (r *rewriter) assignment(s *ast.AssignStmt) {
	for i, lhs := range s.Lhs {
		sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Library" || !isPlayerStart(r.info.TypeOf(sel.X)) {
			continue
		}
		if len(s.Rhs) != len(s.Lhs) {
			r.refuse(s, "a library from a call of several values")
			continue
		}
		r.value(s.Rhs[i])
	}
}

// value wraps what is given as a library, unless it is a Library already.
func (r *rewriter) value(v ast.Expr) {
	if id, ok := v.(*ast.Ident); ok && id.Name == "nil" {
		r.replace(v.Pos(), v.End(), r.engine+"Library{}")
		r.sites++
		return
	}
	t := r.info.TypeOf(v)
	switch {
	case t != nil && isEngine(t, "Library"):
		return
	case t == nil || !isStrings(t):
		r.refuse(v, "a library of unknown type")
		return
	}
	open := r.engine + "NewLibrary("
	if lit, ok := ast.Unparen(v).(*ast.CompositeLit); ok && lit == v && isPlainStrings(lit) {
		r.replace(lit.Pos(), lit.Lbrace+1, open)
		r.replace(lit.Rbrace, lit.End(), ")")
	} else {
		r.replace(v.Pos(), v.Pos(), open)
		r.replace(v.End(), v.End(), "...)")
	}
	r.sites++
}

// importEngine imports engine in a file that doesn't, in the group of the module's packages if it has one.
func (r *rewriter) importEngine(f *ast.File) {
	spec := "\n\t" + strconv.Quote(enginePath)
	i := slices.IndexFunc(f.Decls, isImport)
	if i < 0 {
		r.replace(f.Name.End(), f.Name.End(), "\n\nimport "+strconv.Quote(enginePath))
		return
	}
	decl := f.Decls[i].(*ast.GenDecl) //nolint:errcheck // isImport has told
	for _, s := range slices.Backward(decl.Specs) {
		if isOfModule(s) {
			r.replace(s.End(), s.End(), spec)
			return
		}
	}
	if decl.Rparen.IsValid() {
		r.replace(decl.Rparen, decl.Rparen, spec+"\n")
		return
	}
	only := decl.Specs[0]
	r.replace(only.Pos(), only.Pos(), "(\n\t")
	r.replace(only.End(), only.End(), "\n"+spec+"\n)")
}

func isImport(d ast.Decl) bool {
	decl, ok := d.(*ast.GenDecl)
	return ok && decl.Tok == token.IMPORT
}

func isOfModule(s ast.Spec) bool {
	spec, ok := s.(*ast.ImportSpec)
	return ok && len(spec.Path.Value) > len(`"mtg-engine/`) && spec.Path.Value[:len(`"mtg-engine/`)] == `"mtg-engine/`
}

func (r *rewriter) replace(start, end token.Pos, text string) {
	r.edits = append(r.edits, edit{start: r.fset.Position(start).Offset, end: r.fset.Position(end).Offset, text: text})
}

func (r *rewriter) refuse(n ast.Node, why string) {
	p := r.fset.Position(n.Pos())
	r.refused = append(r.refused, fmt.Sprintf("%s:%d:%d: %s", p.Filename, p.Line, p.Column, why))
}

// apply returns the source with the edits, which don't overlap, made.
func apply(src []byte, edits []edit) []byte {
	slices.SortStableFunc(edits, func(a, b edit) int { return cmp.Compare(a.start, b.start) })
	var out bytes.Buffer
	done := 0
	for _, e := range edits {
		out.Write(src[done:e.start])
		out.WriteString(e.text)
		done = e.end
	}
	out.Write(src[done:])
	return out.Bytes()
}

// isPlayerStart reports whether the type is engine's PlayerStart, or a pointer to it.
func isPlayerStart(t types.Type) bool {
	if t == nil {
		return false
	}
	if p, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	return isEngine(t, "PlayerStart")
}

// isEngine reports whether the type is engine's type of the name, told by its path, as each check of a package has its own engine.
func isEngine(t types.Type, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Name() == name && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == enginePath
}

// isStrings reports whether a value of the type is a slice of strings.
func isStrings(t types.Type) bool {
	s, ok := t.Underlying().(*types.Slice)
	return ok && types.Identical(s.Elem(), types.Typ[types.String])
}

// isPlainStrings reports whether the literal is a []string that gives no element an index, so that its elements can be arguments.
func isPlainStrings(lit *ast.CompositeLit) bool {
	array, ok := lit.Type.(*ast.ArrayType)
	if !ok || array.Len != nil {
		return false
	}
	return !slices.ContainsFunc(lit.Elts, func(e ast.Expr) bool {
		_, keyed := e.(*ast.KeyValueExpr)
		return keyed
	})
}
