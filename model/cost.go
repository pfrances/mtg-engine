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

// PROTOTYPE (explore/options): how a card may be cast is put together from three sources, each a piece of the rules or of the card's text.
//
//   - The rules give every card the default way: from its owner's hand, for its mana cost (601.2a-b, 117.1a).
//   - An ability of the card adds an alternative cost (118.9): warp is one, Warp(cost) (702.185a). It says nothing of zones: by default, a cost is for the hand.
//   - An ability of the card, or an effect of the game, lets it be cast from another zone (601.2a): Timeline Culler's second ability,
//     "You may cast this card from your graveyard using its warp ability", is one, printed apart from warp, and the delayed trigger of warp is another.
//
// The engine combines them into the ways a card can be cast now, which it lists at each priority (Game.Actions).

// WarpCost names the alternative cost of warp (702.185a).
const WarpCost = "warp"

// AlternativeCost is a cost a spell may be cast for rather than its mana cost (118.9), named so that a permission can refer to it: "using its warp ability".
type AlternativeCost struct {
	Name string
	Cost Cost
}

// Warp returns "Warp [cost]" (702.185a): an alternative cost, for which the card is cast from its owner's hand; the engine exiles the permanent at the next end step.
func Warp(cost Cost) AlternativeCost { return AlternativeCost{Name: WarpCost, Cost: cost} }

// CastPermission is "You may cast this card from [zone]" (601.2a), for one of its costs: Using is the name of an alternative cost, or "" for its mana cost.
type CastPermission struct {
	From  Zone
	Using string
}

// CostStage is when a cost modifier applies as the total cost is determined (601.2f): increases, then reductions.
type CostStage int

const (
	CostIncrease CostStage = iota
	CostReduction
)

// CostModifier changes the total cost of a spell as it is determined (601.2f). It reads the game from the caster's side, so that the cost can be computed
// for any card a player could cast, each time they receive priority, without a cache: it is recomputed whenever it is asked.
type CostModifier interface {
	Stage() CostStage
	Modify(v View, c Cost) Cost
}

type thisCostsLess struct {
	generic int
	cond    func(v View) bool
}

// ThisCostsLess returns "This spell costs {generic} less to cast if [condition]": only generic mana is reduced, never below 0 (601.2f).
func ThisCostsLess(generic int, condition func(v View) bool) CostModifier {
	return thisCostsLess{generic: generic, cond: condition}
}

func (r thisCostsLess) Stage() CostStage { return CostReduction }

func (r thisCostsLess) Modify(v View, c Cost) Cost {
	if r.cond == nil || r.cond(v) {
		c.Mana.Generic = max(c.Mana.Generic-r.generic, 0)
	}
	return c
}
