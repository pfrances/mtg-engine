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

// WarpAbility is "Warp [cost]" (702.185a): the card may be cast from its owner's hand for the cost rather than its mana cost, and then goes to exile at the next end step,
// from which its owner may cast it for its mana cost on a later turn.
type WarpAbility struct {
	Cost          Cost
	fromGraveyard bool
}

// Warp returns "Warp [cost]" (702.185a).
func Warp(cost Cost) *WarpAbility { return &WarpAbility{Cost: cost} }

// FromGraveyard adds "You may cast this card from your graveyard using its warp ability."
func (w *WarpAbility) FromGraveyard() *WarpAbility {
	c := *w
	c.fromGraveyard = true
	return &c
}

// CastsFromGraveyard reports whether the card may be cast from its owner's graveyard for its warp cost.
func (w *WarpAbility) CastsFromGraveyard() bool { return w.fromGraveyard }

// CostReduction is "This spell costs {N} less to cast if [condition]" (601.2f). The condition is read as the spell is cast, from the caster's side: it is a leaf function of the [View],
// which the engine can call for any card in a hand without a game of its own to run, so that what a player can afford is known before they cast.
type CostReduction struct {
	Generic int
	If      func(v View) bool
}

// ThisCostsLess returns "This spell costs {generic} less to cast if [condition]": only generic mana is reduced, never below 0 (601.2f).
func ThisCostsLess(generic int, condition func(v View) bool) CostReduction {
	return CostReduction{Generic: generic, If: condition}
}
