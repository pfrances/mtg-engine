package rules

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// objects is what reading the scope of a rule asks of the game about an object.
type objects interface {
	Zone(id model.ObjectID) model.Zone // no layer changes it, so reading it computes no characteristics
	Object(id model.ObjectID) model.Object
}

// LazyObject is an object as a scope reads it (611.2c), built when a rule in force first has to be told whether the filter of its scope matches it:
// a call that finds no such rule builds nothing. What a scope reads of the object before its filter, its ID and its zone, which no layer changes, needs no characteristics,
// which off the battlefield may be computed with the whole battlefield's.
type LazyObject struct {
	g     objects
	id    model.ObjectID
	obj   model.Object
	built bool
}

// Lazy returns the object, to be built when a rule asks.
func Lazy(g objects, id model.ObjectID) LazyObject { return LazyObject{g: g, id: id} }

// Is reports whether it is the object with the ID; the zero LazyObject is none.
func (l *LazyObject) Is(id model.ObjectID) bool { return l.g != nil && l.id == id }

// Covers reports whether the scope of the rule, as the view of its source reads it, covers the object, built already ([LazyObject.CoveredBy]).
func (r *Rule[T]) Covers(o model.Object) bool {
	l := LazyObject{id: o.ID, obj: o, built: true} // its game is nil, which nothing reads once the object is built
	return l.CoveredBy(r.View, r.Scope)
}

// CoveredBy reports whether the scope of a rule, as the view of the rule's source reads it, covers the object (611.2c, third sentence; 611.3a): every object for a nil scope,
// the objects of a [model.TheseObjects], and for a [model.Matching] the objects in its zones ([cardtext.ZonesOf]) that match its filter, seen from the source of the view, for its "you".
func (l *LazyObject) CoveredBy(v model.View, scope model.Scope) bool {
	switch s := scope.(type) {
	case nil:
		return true
	case model.TheseObjects:
		return slices.Contains(s, l.id)
	case model.Matching:
		if !cardtext.ZonesOf(s).Has(l.zone()) {
			return false
		}
		if !l.built {
			l.obj, l.built = l.g.Object(l.id), true
		}
		return s.Filter.Matches(v, l.obj)
	}
	return false
}

// zone returns the zone the object is in.
func (l *LazyObject) zone() model.Zone {
	if l.built {
		return l.obj.Zone
	}
	return l.g.Zone(l.id)
}
