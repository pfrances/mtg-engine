package engine

import (
	"iter"

	"mtg-engine/model"
)

// rulesEffect is a continuous effect in force that affects the rules of the game rather than objects (613.11): a resolution's (611.2), or one that a static ability in force
// of a permanent generates (604.2, 611.3), granted or not (113.7). Its rules are read from its source, for its "you" (109.5), through a view that each question builds:
// none is kept, as a view kept past the question would tie a clone to this game (#127).
type rulesEffect struct {
	ref  ruleRef // who has it: the origin, the source, the effect or the static ability; casting adds the index and the form
	you  PlayerID
	mods []model.ScopedRulesMod
}

// rulesEffects returns the continuous effects in force that affect the rules of the game (613.11): the resolutions' in the order they were created (their timestamp order),
// then those of the static abilities in force, in the order the permanents entered the battlefield. An effect without rules isn't one.
// It is the one walk over what applies the rules, so that a question about them (casting, the size of a hand, blocking) reads them all the same way.
func (g *Game) rulesEffects() iter.Seq[rulesEffect] {
	return func(yield func(rulesEffect) bool) {
		for i := range g.effects {
			e := &g.effects[i]
			if len(e.rules) > 0 && !yield(rulesEffect{ref: ruleRef{origin: originEffect, source: e.source, effect: e.id}, you: e.you, mods: e.rules}) {
				return
			}
		}
		for s := range g.staticsInForce() {
			if len(s.s.rules) > 0 && !yield(rulesEffect{ref: ruleRef{origin: originStatic, source: s.holder, key: s.key}, you: g.controller(s.holder), mods: s.s.rules}) {
				return
			}
		}
	}
}
