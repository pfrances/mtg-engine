package engine

import (
	"cmp"
	"slices"

	"mtg-engine/model"
)

// isRuledFor reports whether a rule of the kind T in force is about the player: "You can't lose life" of a permanent they control, or "Players can't gain life".
// It allocates nothing when no rule of the kind is in force.
func isRuledFor[T model.PlayerRule](g *Game, p PlayerID) bool {
	var buf [32]rulesEffect
	rules := rulesOf[T](g, g.rulesEffectsInto(buf[:0]))
	for i := range rules {
		if r := &rules[i]; r.mod.About(&r.view, p) {
			return true
		}
	}
	return false
}

// normalMaximumHandSize is a player's maximum hand size when no rule in force changes it (402.2).
const normalMaximumHandSize = 7

// maximumHandSize returns the player's maximum hand size (402.2): seven cards, changed by each rule in force about their maximum hand size, in timestamp order (613.11),
// a static ability's that its permanent has (613.1f) and a resolution's alike. A maximum below 0 is 0 (107.1b): under Jin-Gitaxias, Core Augur the whole hand is discarded.
// None of the rules about it depend on one another (613.8): what each is about and what it does read nothing another changes.
func (g *Game) maximumHandSize(p PlayerID) model.HandSize {
	var buf [32]rulesEffect
	rules := rulesOf[model.HandSizeRule](g, g.rulesEffectsInto(buf[:0]))
	slices.SortStableFunc(rules, func(a, b rule[model.HandSizeRule]) int { return cmp.Compare(a.at, b.at) }) // the walk has the resolutions' first
	size := model.HandSize{Cards: normalMaximumHandSize}
	for i := range rules {
		if r := &rules[i]; r.mod.About(&r.view, p) {
			size = r.mod.Apply(size)
		}
	}
	size.Cards = max(size.Cards, 0)
	return size
}

// playerKeywords returns the keyword abilities the player has: those every rule in force about them gives them (613.10), Leyline of Sanctity's hexproof.
// No rule takes one away, so their order doesn't matter. It allocates nothing when no such rule is in force.
func (g *Game) playerKeywords(p PlayerID) model.KeywordSet {
	var buf [32]rulesEffect
	rules := rulesOf[model.PlayerKeywords](g, g.rulesEffectsInto(buf[:0]))
	var k model.KeywordSet
	for i := range rules {
		if r := &rules[i]; r.mod.About(&r.view, p) {
			k |= r.mod.Keywords
		}
	}
	return k
}

// spending returns how player p may spend mana to pay a cost, by the rules about spending mana among those in force (609.4b): Chromatic Orrery's.
// Each rule about them applies (609.4a), so the broader says how they may spend it ([model.SpendAsThough.Or]).
// It is the one reader of those rules, for a spell ([Game.payable]), an activated ability ([activationRules.payable]) and a payment as a spell or ability resolves alike.
func spending(rules []rule[model.SpendMana], p PlayerID) model.SpendAsThough {
	var s model.SpendAsThough
	for i := range rules {
		if r := &rules[i]; r.mod.About(&r.view, p) {
			s = s.Or(r.mod.AsThough)
		}
	}
	return s
}

// spendingNow is [spending] for a call that has walked no rules in force: a payment as a spell or ability resolves (608.2d). It allocates nothing when no such rule is in force.
func (g *Game) spendingNow(p PlayerID) model.SpendAsThough {
	var buf [32]rulesEffect
	return spending(rulesOf[model.SpendMana](g, g.rulesEffectsInto(buf[:0])), p)
}
