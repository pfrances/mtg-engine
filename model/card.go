package model

import "slices"

// Characteristics are the characteristics of an object other than its abilities (109.3).
type Characteristics struct {
	Name         string
	ManaCost     ManaCost
	Supertypes   SupertypeSet
	Types        TypeSet
	Subtypes     List[string]
	Keywords     KeywordSet
	Toxic        int // the total toxic value (702.164b)
	Restrictions RestrictionSet
	Power        int
	Toughness    int
}

// CopiableValues are what is printed on a face of a card (707.2), or what defines a token (111.3). Nothing changes them once built.
type CopiableValues struct {
	Characteristics

	// Triggered are its triggered abilities (113.3c), in the order printed.
	Triggered []TriggeredAbility

	// AlternativeCosts are the costs it may be cast for rather than its mana cost through any permission (118.9): evoke, dash. Warp is a permission (Own).
	AlternativeCosts []AlternativeCost
	// Own are its abilities that say how it itself may or may not be cast (601.3), which function in every zone it could be cast from (113.6e-f):
	// "You may cast this card from your graveyard", "Cast this spell only before ...".
	Own CastRules
	// Static are its static abilities that permit or prohibit casting spells while it is on the battlefield (601.3, 611.3): Lurrus, Drannith Magistrate.
	Static CastRules
	// Cast is what it does to its own cost as it is cast (601.2f); nil leaves the cost as it is.
	Cast CastFunc
	// OptionalCosts are the additional costs its caster may choose to pay (601.2b), each with what it allows: Rout's {2} for casting it as though it had flash.
	OptionalCosts []OptionalCost
	// Grants are its static abilities that give objects keywords while it is on the battlefield (613.1f): Teferi, Mage of Zhalfir's flash.
	Grants []KeywordGrant
	// Losses are its static abilities that have objects lose all abilities while it is on the battlefield (613.1f): Dress Down.
	Losses []AbilityLoss
	// SpellCosts are its static abilities that change what spells cost while it is on the battlefield (611.3).
	SpellCosts []SpellCostEffect
	// TotalCosts are its static abilities that apply to the total cost of spells once it is determined, while it is on the battlefield (601.2f): Trinisphere.
	TotalCosts []TotalCostEffect
	// AdditionalCost is what it costs besides its mana cost or alternative cost (118.8): "As an additional cost to cast this spell, ...".
	AdditionalCost Cost

	spell   Effect
	isSpell bool // it is built as an instant or sorcery
}

// Spell returns what the spell ability does (113.3a); ok is false for what isn't an instant or sorcery.
func (v *CopiableValues) Spell() (spell Effect, ok bool) {
	return v.spell, v.isSpell
}

// OracleCard is a card as the Oracle card reference has it (108.1), the same for every copy: the copiable values of each of its faces, the front one first.
// A constructor builds it, [OracleCard.Check] says whether it is one the rules know, and nothing changes it afterward.
type OracleCard struct {
	faces []CopiableValues
	forms []CastForm // the forms it may be cast in besides itself (601.3e)
	split bool       // a split card, cast as one half or fused, never as itself (709.3)
	err   error      // why it isn't a card the rules know, if a constructor found it isn't
}

// Permanent returns the card that becomes a permanent as it resolves (608.3a), which is the engine's to do: it has no spell ability (113.3a).
// Its types are among the permanent types (110.4).
func Permanent(v CopiableValues) *OracleCard {
	v.spell, v.isSpell = Effect{}, false
	return newCard(v)
}

// Instant returns the instant whose spell ability (113.3a) has the effect.
func Instant(v CopiableValues, spell Effect) *OracleCard {
	return newSpell(v, CardTypeInstant, spell)
}

// Sorcery returns the sorcery whose spell ability (113.3a) has the effect.
func Sorcery(v CopiableValues, spell Effect) *OracleCard {
	return newSpell(v, CardTypeSorcery, spell)
}

func newSpell(v CopiableValues, t CardType, spell Effect) *OracleCard {
	v.Types |= NewTypeSet(t)
	v.spell, v.isSpell = spell, true
	return newCard(v)
}

func newCard(v CopiableValues) *OracleCard {
	v.Triggered = slices.Clone(v.Triggered)
	return &OracleCard{faces: []CopiableValues{v}}
}

// Front returns the copiable values of the front face, the only ones a single-faced card has.
func (c *OracleCard) Front() CopiableValues {
	v := c.faces[0]
	v.Triggered = slices.Clone(v.Triggered)
	return v
}
