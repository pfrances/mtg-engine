package engine

import (
	"iter"
	"math/bits"

	"mtg-engine/model"
)

// rulesEffect is a continuous effect in force that affects the rules of the game rather than objects (613.11): a resolution's (611.2), or one that a static ability in force
// of a permanent generates (604.2, 611.3), granted or not (113.7), a keyword ability being one (113.3d). Its rules are read from its source, for its "you" (109.5), through a view that each question builds:
// none is kept, as a view kept past the question would tie a clone to this game (#127).
type rulesEffect struct {
	ref  ruleRef // who has it: the origin, the source, the effect or the static ability; casting adds the index and the form
	you  PlayerID
	mods []model.ScopedRulesMod
}

// rulesEffects returns the continuous effects in force that affect the rules of the game (613.11): the resolutions' in the order they were created (their timestamp order),
// then, for each permanent in the order it entered the battlefield, those of its static abilities in force and of its keyword abilities in force (one effect for each keyword that changes the rules,
// [model.KeywordsWithRules], whose rules are [model.Keyword.Rules]). An effect without rules isn't one.
// It is the one walk over what applies the rules, so that a question about them (casting, the size of a hand, blocking) reads them all the same way.
func (g *Game) rulesEffects() iter.Seq[rulesEffect] {
	return func(yield func(rulesEffect) bool) {
		for i := range g.effects {
			e := &g.effects[i]
			if len(e.rules) > 0 && !yield(rulesEffect{ref: ruleRef{origin: originEffect, source: e.source, effect: e.id}, you: e.you, mods: e.rules}) {
				return
			}
		}
		for p := range g.permanentsInForce() {
			for i := range p.abilities {
				h := &p.abilities[i]
				if s, ok := h.def.(*staticDef); ok && s.zones.Has(zoneBattlefield) && len(s.rules) > 0 && !yield(rulesEffect{ref: ruleRef{origin: originStatic, source: p.id, key: h.key}, you: g.controller(p.id), mods: s.rules}) {
					return
				}
			}
			for rest := p.keywords & model.KeywordsWithRules; rest != 0; rest &= rest - 1 {
				k := model.Keyword(bits.TrailingZeros64(uint64(rest)))
				if !yield(rulesEffect{ref: ruleRef{origin: originKeyword, source: p.id}, you: g.controller(p.id), mods: k.Rules()}) {
					return
				}
			}
		}
	}
}
