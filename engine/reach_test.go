package engine_test

import (
	"go/importer"
	"go/token"
	"go/types"
	"testing"
)

// TestRule608_2_WhatACardIsGivenDoesNotLeadToTheGame checks 608.2c, 117.1: a card, which is given a [engine.View] or a [engine.Ctx], gets no [engine.Game] from it,
// on which it could have a player act as if they had priority while something resolves: neither by a field or a method, nor by a function of the package it gives it to,
// generic or not, nor by what any of these gives.
func TestRule608_2_WhatACardIsGivenDoesNotLeadToTheGame(t *testing.T) {
	t.Parallel()

	pkg, err := importer.ForCompiler(token.NewFileSet(), "source", nil).Import("mtg-engine/engine")
	if err != nil {
		t.Fatalf("type-checking the engine: %v", err)
	}
	r := reach{pkg: pkg, seen: map[string]string{}}
	for _, name := range []string{"View", "Ctx"} {
		r.add(pkg.Scope().Lookup(name).Type(), name)
	}
	if len(r.seen) < 10 {
		t.Errorf("only %d types were reached, want those of the methods too: %v", len(r.seen), r.seen)
	}
	for _, name := range []string{"Game", "Chooser", "ResolveCtx", "object", "card"} {
		if path, ok := r.seen["mtg-engine/engine."+name]; ok {
			t.Errorf("a card reaches engine.%s: %s", name, path)
		}
	}
}

// reach is the named types a value leads to outside of its package, with how.
type reach struct {
	pkg  *types.Package
	seen map[string]string
}

func (r *reach) add(typ types.Type, path string) {
	switch typ := types.Unalias(typ).(type) {
	case *types.Pointer:
		r.add(typ.Elem(), path)
	case *types.Slice:
		r.add(typ.Elem(), path)
	case *types.Array:
		r.add(typ.Elem(), path)
	case *types.Map:
		r.add(typ.Key(), path)
		r.add(typ.Elem(), path)
	case *types.Chan:
		r.add(typ.Elem(), path)
	case *types.Signature:
		r.addSignature(typ, path)
	case *types.Struct:
		for f := range typ.Fields() {
			if f.Exported() {
				r.add(f.Type(), path+"."+f.Name())
			}
		}
	case *types.Named:
		r.addNamed(typ, path)
	}
}

func (r *reach) addNamed(typ *types.Named, path string) {
	name := types.TypeString(typ, nil)
	if _, ok := r.seen[name]; ok {
		return
	}
	r.seen[name] = path
	r.add(typ.Underlying(), path)
	methods := types.NewMethodSet(types.NewPointer(typ)) // what an embedded type promotes too
	for m := range methods.Methods() {
		if m.Obj().Exported() {
			r.add(m.Type(), path+"."+m.Obj().Name()+"()")
		}
	}
	for _, name := range r.pkg.Scope().Names() {
		f, ok := r.pkg.Scope().Lookup(name).(*types.Func)
		if !ok || !f.Exported() {
			continue
		}
		for p := range f.Signature().Params().Variables() {
			if types.Identical(p.Type(), typ) && isGiven(typ) {
				r.addTuple(f.Signature().Results(), path+" -> "+name+"()")
			}
		}
	}
}

// isGiven reports whether the type is one of those a card can't make a value of.
func isGiven(typ *types.Named) bool { return typ.Obj().Name() == "View" || typ.Obj().Name() == "Ctx" }

// addSignature adds what a function gives, and what it gives a function given to it.
func (r *reach) addSignature(sig *types.Signature, path string) {
	r.addTuple(sig.Results(), path)
	for p := range sig.Params().Variables() {
		if f, ok := p.Type().Underlying().(*types.Signature); ok {
			r.addTuple(f.Params(), path)
		}
	}
}

func (r *reach) addTuple(tuple *types.Tuple, path string) {
	for v := range tuple.Variables() {
		r.add(v.Type(), path)
	}
}
