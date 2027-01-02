package model

// ManaAbility is a mana ability (605.1a): an activated ability without a target that adds mana as it resolves, and isn't a loyalty ability. Its zero value is no mana ability.
// It is an element of [CopiableValues].Abilities or a [GrantAbility].
type ManaAbility struct {
	// Cost is its cost: {T} is Cost.Tap, and "Sacrifice this permanent" Cost.SacrificeSelf (701.21a), one of which it has; it may ask mana, but no {X} or Phyrexian mana, and life besides.
	Cost Cost
	Kind ManaAbilityKind
	Mana Mana // the mana a ManaAbilityKindFixed ability adds
	// Among are the permanents a ManaAbilityKindColorAmong ability takes its colors from, its controller being "you" (109.5); nil for another kind.
	Among  *ObjectFilter
	Damage int // the damage it deals to its controller as it adds the mana
	// Amount returns how many times it adds what its kind says, as it resolves (608.2h): "for each charge counter on [this permanent]", or "X mana of any one color".
	// Nil is once, and 0 or less adds nothing (107.1b).
	Amount func(View) int
	// Terms are what the mana it adds carries besides its type, such as a restriction on spending it (106.6).
	Terms ManaTerms
	// Condition is what it takes to activate it, "Activate only if ..." (602.5b); nil for no condition.
	Condition func(View) bool
}

// TriggeredManaAbility is the triggered mana ability "Whenever you tap a permanent for [TapsFor], add an additional [Adds]" (605.1b): as its controller activates a mana ability
// that taps a permanent (106.12) and produces mana of the type (106.12a), they add its mana at once, without the stack (605.4a).
// It is an element of [CopiableValues].Abilities or a [GrantAbility].
type TriggeredManaAbility struct {
	TapsFor Color
	Adds    Mana
}

// AddsMana returns the mana ability "{T}: Add [mana]", which adds the same mana each time.
func AddsMana(mana Mana) ManaAbility {
	return ManaAbility{Cost: Cost{Tap: true}, Kind: ManaAbilityKindFixed, Mana: mana}
}
