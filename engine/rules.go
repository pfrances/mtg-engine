package engine

import (
	"math/bits"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// rulesEffectsInto appends to dst the continuous effects in force that affect the rules of the game (613.11): the resolutions' in the order they were created (their timestamp order),
// then, for each permanent in the order it entered the battlefield, those of its static abilities in force and of its keyword abilities in force (one effect for each keyword that changes the rules,
// [model.KeywordsWithRules], whose rules are [model.Keyword.Rules]). An effect without rules isn't one.
// That order isn't timestamp order, which a question whose rules apply in that order sorts them by (613.11): a resolution's effect has its own timestamp (613.7b),
// a static ability's effect the later of its permanent's and the grant's (613.7a), and a keyword's its permanent's, granted or not: the characteristics keep no grant of a keyword,
// and no question orders the rules of keywords, which are restrictions on blocking ([model.KeywordsWithRules]) that apply in any order.
// It is the one walk over what applies the rules, so that a question about them (casting, activating, blocking, the players) reads them all the same way.
// The caller gives a buffer on its stack, which the list doesn't outlive: var buf [32]rules.Effect; effects := g.rulesEffectsInto(buf[:0]).
// A board with more than 32 such effects spills to the heap.
func (g *Game) rulesEffectsInto(dst []rules.Effect) []rules.Effect {
	dst = g.effects.appendRulesEffects(dst)
	for p := range g.permanentsInForce() {
		at := g.objects.Object(p.id).Timestamp
		for i := range p.abilities {
			h := &p.abilities[i]
			if s, ok := h.Def.(*cardtext.StaticDef); ok && s.Zones.Has(zoneBattlefield) && len(s.Rules) > 0 {
				dst = append(dst, rules.Effect{Ref: rules.Ref{Origin: rules.OriginStatic, Source: p.id, Key: h.Key}, You: g.controller(p.id), Stamp: layers.StaticStamp(at, h.GrantedAt, false), Mods: s.Rules})
			}
		}
		for rest := p.keywords & model.KeywordsWithRules; rest != 0; rest &= rest - 1 {
			k := model.Keyword(bits.TrailingZeros64(uint64(rest)))
			dst = append(dst, rules.Effect{Ref: rules.Ref{Origin: rules.OriginKeyword, Source: p.id}, You: g.controller(p.id), Stamp: layers.StaticStamp(at, 0, false), Mods: k.Rules()})
		}
	}
	return dst
}

// rulesInForceOf returns the rules of the kind T in force, listing the effects in a buffer of its stack: for a question about one kind, asked through a port.
func rulesInForceOf[T model.RulesMod](g *Game) []rules.Rule[T] {
	var buf [32]rules.Effect
	return rules.Of[T]((*rulesPort)(g), g.rulesEffectsInto(buf[:0]))
}

// lazyObject returns the object, to be built when a rule asks.
func (g *Game) lazyObject(id ObjectID) rules.LazyObject { return rules.Lazy((*rulesPort)(g), id) }
