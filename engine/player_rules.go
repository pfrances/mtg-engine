package engine

import (
	"slices"

	"mtg-engine/engine/internal/rules"

	"mtg-engine/model"
)

// isRuledFor reports whether a rule of the kind T in force is about the player ([rules.About]), listing the effects in a buffer of its stack.
func isRuledFor[T model.PlayerRule](g *Game, p PlayerID) bool {
	var buf [32]rules.Effect
	return rules.About[T]((*rulesPort)(g), g.rulesEffectsInto(buf[:0]), p)
}

// normalMaximumHandSize is a player's maximum hand size when no rule in force changes it (402.2).
const normalMaximumHandSize = 7

// maximumHandSize returns the player's maximum hand size (402.2): seven cards, changed by each rule in force about their maximum hand size, in timestamp order (613.11),
// a static ability's that its permanent has (613.1f) and a resolution's alike. A maximum below 0 is 0 (107.1b): under Jin-Gitaxias, Core Augur the whole hand is discarded.
// None of the rules about it depend on one another (613.8): what each is about and what it does read nothing another changes.
func (g *Game) maximumHandSize(p PlayerID) model.HandSize {
	var buf [32]rules.Effect
	held := rules.Of[model.HandSizeRule]((*rulesPort)(g), g.rulesEffectsInto(buf[:0]))
	slices.SortStableFunc(held, func(a, b rules.Rule[model.HandSizeRule]) int { return a.Stamp.Compare(b.Stamp) }) // the walk has the resolutions' first
	size := model.HandSize{Cards: normalMaximumHandSize}
	for i := range held {
		if r := &held[i]; r.Mod.About(r.View, p) {
			size = r.Mod.Apply(size)
		}
	}
	size.Cards = max(size.Cards, 0)
	return size
}

// playerKeywords returns the keyword abilities the player has: those every rule in force about them gives them (613.10), Leyline of Sanctity's hexproof.
// No rule takes one away, so their order doesn't matter. It allocates nothing when no such rule is in force.
func (g *Game) playerKeywords(p PlayerID) model.KeywordSet {
	var buf [32]rules.Effect
	held := rules.Of[model.PlayerKeywords]((*rulesPort)(g), g.rulesEffectsInto(buf[:0]))
	var k model.KeywordSet
	for i := range held {
		if r := &held[i]; r.Mod.About(r.View, p) {
			k |= r.Mod.Keywords
		}
	}
	return k
}

// spending returns how player p may spend mana to pay a cost, by the rules about spending mana among those in force (609.4b): Chromatic Orrery's.
// Each rule about them applies (609.4a), so the broader says how they may spend it ([model.SpendAsThough.Or]).
// It is the one reader of those rules, for a spell ([Game.payable]), an activated ability ([activationRules.payable]) and a payment as a spell or ability resolves alike.
func spending(spend []rules.Rule[model.SpendMana], p PlayerID) model.SpendAsThough {
	var s model.SpendAsThough
	for i := range spend {
		if r := &spend[i]; r.Mod.About(r.View, p) {
			s = s.Or(r.Mod.AsThough)
		}
	}
	return s
}

// spendingNow is [spending] for a call that has walked no rules in force: a payment as a spell or ability resolves (608.2d). It allocates nothing when no such rule is in force.
func (g *Game) spendingNow(p PlayerID) model.SpendAsThough {
	var buf [32]rules.Effect
	return spending(rules.Of[model.SpendMana]((*rulesPort)(g), g.rulesEffectsInto(buf[:0])), p)
}
