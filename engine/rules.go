package engine

import (
	"iter"
	"math/bits"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// rulesEffect is a continuous effect in force that affects the rules of the game rather than objects (613.11): a resolution's (611.2), or one that a static ability in force
// of a permanent generates (604.2, 611.3), granted or not (113.7), a keyword ability being one (113.3d). Its rules are read from its source, for its "you" (109.5), through a view that each question builds:
// none is kept, as a view kept past the question would tie a clone to this game (#127).
type rulesEffect struct {
	ref   ruleRef // who has it: the origin, the source, the effect or the static ability; casting adds the index and the form
	you   PlayerID
	stamp layers.Stamp // its place in timestamp order (613.7), which orders the rules other than those of costs, which 601.2f orders (613.11)
	mods  []model.ScopedRulesMod
}

// rulesEffects returns the continuous effects in force that affect the rules of the game (613.11): the resolutions' in the order they were created (their timestamp order),
// then, for each permanent in the order it entered the battlefield, those of its static abilities in force and of its keyword abilities in force (one effect for each keyword that changes the rules,
// [model.KeywordsWithRules], whose rules are [model.Keyword.Rules]). An effect without rules isn't one.
// That order isn't timestamp order, which a question whose rules apply in that order sorts them by (613.11): a resolution's effect has its own timestamp (613.7b),
// a static ability's effect the later of its permanent's and the grant's (613.7a), and a keyword's its permanent's, granted or not: the characteristics keep no grant of a keyword,
// and no question orders the rules of keywords, which are restrictions on blocking ([model.KeywordsWithRules]) that apply in any order.
// It is the one walk over what applies the rules, so that a question about them (casting, activating, blocking, the players) reads them all the same way.
func (g *Game) rulesEffects() iter.Seq[rulesEffect] {
	return func(yield func(rulesEffect) bool) {
		for i := range g.effects {
			e := &g.effects[i]
			if len(e.rules) > 0 && !yield(rulesEffect{ref: ruleRef{origin: originEffect, source: e.Source, effect: e.ID}, you: e.You, stamp: layers.EffectStamp(e.Timestamp), mods: e.rules}) {
				return
			}
		}
		for p := range g.permanentsInForce() {
			at := g.objects.byID[p.id].Timestamp
			for i := range p.abilities {
				h := &p.abilities[i]
				if s, ok := h.Def.(*cardtext.StaticDef); ok && s.Zones.Has(zoneBattlefield) && len(s.Rules) > 0 &&
					!yield(rulesEffect{ref: ruleRef{origin: originStatic, source: p.id, key: h.Key}, you: g.controller(p.id), stamp: layers.StaticStamp(at, h.GrantedAt, false), mods: s.Rules}) {
					return
				}
			}
			for rest := p.keywords & model.KeywordsWithRules; rest != 0; rest &= rest - 1 {
				k := model.Keyword(bits.TrailingZeros64(uint64(rest)))
				if !yield(rulesEffect{ref: ruleRef{origin: originKeyword, source: p.id}, you: g.controller(p.id), stamp: layers.StaticStamp(at, 0, false), mods: k.Rules()}) {
					return
				}
			}
		}
	}
}

// rulesEffectsInto appends to dst the continuous effects in force that affect the rules of the game ([Game.rulesEffects]): the one walk a call that asks about the rules in force makes.
// The caller gives a buffer on its stack, which the list doesn't outlive: var buf [32]rulesEffect; effects := g.rulesEffectsInto(buf[:0]).
// A board with more than 32 such effects spills to the heap.
func (g *Game) rulesEffectsInto(dst []rulesEffect) []rulesEffect {
	for e := range g.rulesEffects() {
		dst = append(dst, e)
	}
	return dst
}

// rule is a modification of the rules in force (613.11) of one kind: who has it, the objects it is about (611.2c), and what it says, with the view its filters read:
// from its source, for its "you" (109.5). A rule is read only through a pointer into the slice [rulesOf] grew, &s[i]: a filter takes the view as a [model.View],
// which escapes, and a pointer into a slice already on the heap costs nothing more, where a rule copied to a local would be moved to the heap for each read.
// ref.index is its place among the rules of its kind its holder has, which only casting reads: the permission a spell was cast through is the same one later.
// A rule is read within the call that collected it: its view would tie a clone of the game to this one if it were kept (#127).
type rule[T any] struct {
	ref   ruleRef
	view  view
	stamp layers.Stamp // its effect's place in timestamp order (613.7)
	scope model.Scope
	mod   T
}

// rulesOf returns the rules of the kind T among the effects, in their order: the one way a question gets the rules in force, which needs no list of the other kinds.
// It allocates nothing when no rule of the kind is in force.
func rulesOf[T model.RulesMod](g *Game, effects []rulesEffect) []rule[T] {
	var s []rule[T]
	for i := range effects {
		e := &effects[i]
		index := 0
		for _, r := range e.mods {
			m, ok := r.Mod.(T)
			if !ok {
				continue
			}
			ref := e.ref
			ref.index, index = index, index+1
			s = append(s, rule[T]{ref: ref, view: g.viewValue(e.ref.source, e.you), stamp: e.stamp, scope: r.Scope, mod: m})
		}
	}
	return s
}

// rulesInForceOf returns the rules of the kind T in force, listing the effects in a buffer of its stack: for a question about one kind, asked through a port.
func rulesInForceOf[T model.RulesMod](g *Game) []rule[T] {
	var buf [32]rulesEffect
	return rulesOf[T](g, g.rulesEffectsInto(buf[:0]))
}

// lazyObject is an object as a scope reads it (611.2c), built when a rule in force first has to be told whether the filter of its scope matches it:
// a call that finds no such rule builds nothing. What a scope reads of the object before its filter, its ID and its zone, which no layer changes, needs no characteristics,
// which off the battlefield may be computed with the whole battlefield's (see [layers.Layers.CharacteristicsIn]).
type lazyObject struct {
	g     *Game
	id    ObjectID
	obj   model.Object
	built bool
}

// lazyObject returns the object, to be built when a rule asks.
func (g *Game) lazyObject(id ObjectID) lazyObject { return lazyObject{g: g, id: id} }

// builtObject returns the object, built already, as a scope reads it: its game is nil, which nothing reads once the object is built.
func builtObject(o model.Object) lazyObject { return lazyObject{id: o.ID, obj: o, built: true} }

// covers reports whether the scope of a rule, as the view of the rule's source reads it, covers the object (611.2c, third sentence; 611.3a): every object for a nil scope,
// the objects of a [model.TheseObjects], and for a [model.Matching] the objects in its zones ([cardtext.ZonesOf]) that match its filter, seen from the source of the view, for its "you".
func (l *lazyObject) covers(v *view, scope model.Scope) bool {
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
			l.obj, l.built = l.g.objectWith(l.id, l.g.characteristics(l.id)), true
		}
		return s.Filter.Matches(v, l.obj)
	}
	return false
}

// zone returns the zone the object is in, as [Game.objectWith] builds it.
func (l *lazyObject) zone() model.Zone {
	if l.built {
		return l.obj.Zone
	}
	return l.g.objects.byID[l.id].Zone
}
