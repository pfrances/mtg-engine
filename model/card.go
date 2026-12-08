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
	// Loyalty is the loyalty printed on a planeswalker card (209.1, 306.5a), which it enters the battlefield with that many loyalty counters (306.5b); 0 for another card.
	Loyalty int
	// ColorIndicator is the colors of its color indicator (204), which a face without a mana cost usually has: the back face of a nonmodal double-faced card.
	ColorIndicator Colors
}

// CopiableValues are what is printed on a face of a card (707.2), or what defines a token (111.3). Nothing changes them once built.
type CopiableValues struct {
	Characteristics

	// Oracle is its Oracle text (108.1), exactly as the Oracle card reference words it, reminder text included: each paragraph is an ability (113.2c),
	// which an ability built from it names as its own, [TriggeredAbility.Paragraph]. "" for what has none written down.
	Oracle string

	// Partners are its partner abilities (702.124a), which function before the game begins: they say which cards may be their owner's two commanders (903.3).
	Partners []PartnerAbility

	// Abilities are its abilities (113.1a), in the order printed: every kind of ability, which the engine reads from here.
	// TODO(#108): the fields below that hold abilities move here.
	Abilities []Ability

	// Triggered are its triggered abilities (113.3c), in the order printed.
	Triggered []TriggeredAbility

	// Activated are its activated abilities (113.3b, 602.1) that aren't mana abilities, in the order printed.
	Activated []ActivatedAbility

	// ManaAbility is its "{T}: Add ..." mana ability (605.1a); the zero value is no mana ability.
	ManaAbility ManaAbility
	// AlternativeCosts are the costs it may be cast for rather than its mana cost through any permission (118.9): evoke, dash. Warp is a permission (Own).
	AlternativeCosts []AlternativeCost
	// Own are its abilities that say how it itself may or may not be cast (601.3), which function in every zone it could be cast from (113.6e-f):
	// "You may cast this card from your graveyard", "Cast this spell only before ...".
	Own CastRules
	// Statics are its static abilities that apply while it is on the battlefield and has them (604.2, 611.3).
	Statics Statics
	// SelfGrants are what it gives itself as long as a condition holds, which function on the stack (113.6e): "This spell has flash as long as you control a Merfolk".
	SelfGrants []SelfGrant
	// Cast is what it does to its own cost as it is cast (601.2f); nil leaves the cost as it is.
	Cast CastFunc
	// OptionalCosts are the additional costs its caster may choose to pay (601.2b), each with what it allows: Rout's {2} for casting it as though it had flash.
	OptionalCosts []OptionalCost
	// Enchant is its enchant ability, "Enchant [permanent]" (702.5a), which an Aura has: what the Aura spell targets (303.4a) and what the Aura can enchant (303.4c).
	// nil for what isn't an Aura.
	Enchant *ObjectFilter
	// AdditionalCost is what it costs besides its mana cost or alternative cost (118.8): "As an additional cost to cast this spell, ...".
	AdditionalCost Cost
	// Replacements are the replacement effects its own abilities generate, which apply to it only, wherever it is (113.6b, 113.6h) while it has them (613.1f):
	// [ExileInsteadOfGraveyard], [EntersTapped]. Each one's Applies says which of its zone changes it watches for.
	// Those of a permanent that apply to other objects too are [Statics].Replacements.
	Replacements []Replacement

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
	v.Partners = slices.Clone(v.Partners)
	v.Triggered = slices.Clone(v.Triggered)
	for i := range v.Triggered {
		v.Triggered[i] = v.Triggered[i].printedIn(v.Oracle)
	}
	v.Abilities = slices.Clone(v.Abilities)
	for i, a := range v.Abilities {
		if t, ok := a.(TriggeredAbility); ok {
			v.Abilities[i] = t.printedIn(v.Oracle)
		}
	}
	return &OracleCard{faces: []CopiableValues{v}}
}

// Front returns the copiable values of the front face, the only ones a single-faced card has.
func (c *OracleCard) Front() CopiableValues {
	v := c.faces[0]
	v.Partners = slices.Clone(v.Partners)
	v.Triggered = slices.Clone(v.Triggered)
	v.Abilities = slices.Clone(v.Abilities)
	return v
}
