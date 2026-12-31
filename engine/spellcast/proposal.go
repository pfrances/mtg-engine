package spellcast

import (
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// Way is one way a card can be cast now: from the zone it is in, for its mana cost (0) or the alternative cost of that kind (601.2a-b, 118.9),
// in the form that says which of its sets of characteristics the spell has (601.3e): its normal ones, a half of a split card, [model.FormFused], its Adventure, [model.FormPrototyped], the back face of a modal double-faced card (712.8b).
type Way struct {
	From            model.Zone
	AlternativeCost model.AlternativeCostKind
	Form            model.Form
}

// Proposal is how a player casts a card, as they choose it (601.2a-b): the way, the permission they cast it through (601.3),
// the additional cost they pay when the card has them choose one, by index, and the optional costs they pay once, by index into the card's: Rout's {2} for flash. engine.Game.Actions lists each a card may be cast with now,
// and engine.CastChoices hands the one chosen back to engine.Game.CastSpell; the value of X, and how many times each cost paid any number of times is paid,
// are chosen apart (601.2b).
type Proposal struct {
	// Way is the zone the card is cast from, the cost and the form. A zero From in engine.CastChoices is the zone the card is in.
	Way Way
	// Via is the permission; the zero Permission in engine.CastChoices is the only one that allows the way, the additional cost and the optional costs.
	Via      Permission
	Optional []int
	// AdditionalChoice is which of the card's [model.CopiableValues.AdditionalCostChoice] they pay (118.8): Bitter Triumph's 3 life. 0 for a card without that choice.
	AdditionalChoice int
}

// Permission names a permission to cast spells in force (601.3), the one a player casts a spell through: they choose it, as it has consequences
// (Kess exiles the spell, Lurrus is used up for the turn). The zero Permission is "the only one that allows it".
// It is plain data, which names the same permission in a clone and in a game played again.
type Permission struct {
	ref     rules.Ref // the rule's, without the key of the static ability it is of
	ability model.AbilityID
}

// Through returns the Permission that names a rule in force, by its ref without a key and its static ability ([rules.Rule.Plain]).
func Through(ref rules.Ref, ability model.AbilityID) Permission {
	return Permission{ref: ref, ability: ability}
}

// Source returns the object the permission comes from: the card itself, a permanent, the spell or ability that created it; 0 for the rules of the game.
func (p Permission) Source() model.ObjectID { return p.ref.Source }
