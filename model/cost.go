package model

// Cost is what a card says it costs besides, or instead of, its mana cost (118.8, 118.9): a mana cost, life to pay, and an object to sacrifice or choose.
// It has no function of the game in it, so that the engine can read what a spell needs, and list what a player can cast, before a spell is on the stack.
type Cost struct {
	Mana ManaCost
	Life int // "pay N life" (119.4)
	// Sacrifice is "sacrifice a [filter]" (701.21a): one permanent its caster controls that matches. The caster names it as they announce the spell and it is sacrificed as they pay (601.2h).
	Sacrifice *ObjectFilter
	// Choose is "choose a [filter]" among the permanents and the cards in exile: nothing is paid, but what the spell does may use the one chosen, [View.Paid].
	Choose *ObjectFilter
}

// PROTOTYPE (explore/cast-func): every spell has one function, Cast, that returns the costs it can be cast for now, from where it is (601.2a-f):
// none if it can't be. The card knows where it is; what it can't know is which cost its caster picks (601.2b), so it gives them all.
// A card whose text says nothing about it uses DefaultCast: from its owner's hand, for its mana cost. A card whose text changes it writes its own,
// usually starting from the default. The game state it reads holds the continuous effects that change costs (Thalia), which the default applies;
// the rule that the cost can't go below {0} (601.2f) is the model's, Cost.Total, which the engine applies once, at the very end.

// WarpCost names the alternative cost of warp (702.185a).
const WarpCost = "warp"

// CastCost is one cost a card can be cast for: its mana cost, named "", or an alternative cost (118.9). The generic mana may be below 0: Cost.Total floors it.
type CastCost struct {
	Name string
	Cost Cost
}

// CastFunc returns the costs the card the game state is seen from (View.Source) can be cast for now, from the zone it is in; none if it can't be cast.
type CastFunc func(gs View) []CastCost

// DefaultCast is how a card is cast when its text says nothing about it: from its owner's hand, or from where an effect permits (warp's exile),
// for its mana cost, with the continuous effects of the game on it.
func DefaultCast(gs View) []CastCost {
	me := gs.Object(gs.Source())
	if me.Zone != ZoneHand && !gs.Permitted() {
		return nil
	}
	return []CastCost{{Cost: gs.WithCostEffects(Cost{Mana: me.ManaCost})}}
}

// Warp returns how a card with "Warp [cost]" is cast (702.185a): as the default, and from its owner's hand for the cost too.
func Warp(cost Cost) CastFunc {
	return func(gs View) []CastCost {
		costs := DefaultCast(gs)
		if gs.Object(gs.Source()).Zone == ZoneHand {
			costs = append(costs, CastCost{Name: WarpCost, Cost: gs.WithCostEffects(cost)})
		}
		return costs
	}
}

// Total returns the cost as it is paid: generic mana below 0 counts as 0 (601.2f).
func (c Cost) Total() Cost {
	c.Mana.Generic = max(c.Mana.Generic, 0)
	return c
}

// SpellCostEffect is a static ability of a permanent that changes what spells cost (601.2f, 611.3): "Noncreature spells cost {1} more to cast."
// Spells says which spells, seen from the permanent's side; Generic is what it adds (negative to reduce).
type SpellCostEffect struct {
	Spells  func(v View, spell Object) bool
	Generic int
}
