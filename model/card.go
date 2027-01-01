package model

import (
	"fmt"
	"slices"
)

// Characteristics are the characteristics of an object other than its abilities (109.3).
type Characteristics struct {
	Name         string
	ManaCost     ManaCost
	Supertypes   SupertypeSet
	Types        TypeSet
	Subtypes     List[string]
	Keywords     KeywordSet
	Restrictions RestrictionSet
	// Power and Toughness are 0 both for what is 0 and for what has none, such as a noncreature permanent (208.3).
	Power     int
	Toughness int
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

	// StationPTBox reports whether a station symbol of its text box has a power and toughness box (722.2b), which is printed on it though its Power and Toughness are 0 (722.2c):
	// a Spacecraft card with one can be a commander (903.3).
	StationPTBox bool

	// MayBeCommander reports whether it has an ability that states it can be its owner's commander (903.3a), which functions before the game begins (113.6n):
	// "[name] can be your commander.".
	MayBeCommander bool

	// MayBeginOnBattlefield reports whether its owner may begin the game with it on the battlefield from their opening hand (103.6a), an ability that functions as the game starts:
	// "If this card is in your opening hand, you may begin the game with it on the battlefield.". Only a permanent card may (110.4).
	MayBeginOnBattlefield bool

	// Abilities are its abilities (113.1a), in the order printed: every kind of ability, which the engine reads from here.
	Abilities []Ability

	// AlternativeCosts are the costs it may be cast for rather than its mana cost through any permission (118.9): bestow, whose cost [CopiableValues.CostsThrough] gives with the mana cost,
	// and the costs its text has its caster pay "rather than" its mana cost ([RatherThanPayingManaCost]).
	// Warp is a permission (Own).
	AlternativeCosts []AlternativeCost
	// Own are its abilities that say how it itself may or may not be cast (601.3), which function in every zone it could be cast from (113.6e-f):
	// "You may cast this card from your graveyard", "Cast this spell only before ...".
	Own CastRules
	// Cast is what it does to its own cost as it is cast (601.2f); nil leaves the cost as it is.
	Cast CastFunc
	// OptionalCosts are the additional costs its caster may choose to pay (601.2b), each with what it allows: Rout's {2} for casting it as though it had flash, kicker (702.33a).
	OptionalCosts []OptionalCost
	// Enchant is its enchant ability, "Enchant [permanent]" (702.5a), which an Aura has: what the Aura spell targets (303.4a) and what the Aura can enchant (303.4c).
	// nil for what isn't an Aura.
	Enchant *ObjectFilter
	// AdditionalCost is what it costs besides its mana cost or alternative cost (118.8): "As an additional cost to cast this spell, ...".
	AdditionalCost Cost
	// AdditionalCostChoice are the additional costs of which its caster pays one, choosing which as they cast it (601.2b, 118.8): "discard a card or pay 3 life".
	// A card with them has no AdditionalCost.
	AdditionalCostChoice []Cost
	// Escalate is its escalate cost, paid for each mode chosen beyond the first (702.120a); zero for what doesn't have escalate.
	Escalate ManaCost

	isSpell bool // it is built as an instant or sorcery: the flag, not its Abilities, marks that, as [Permanent] keeps the SpellAbility of the values it is given
}

// Spell returns what the spell ability does (113.3a); ok is false for what has none: what isn't an instant or sorcery.
func (v *CopiableValues) Spell() (spell Effect, ok bool) {
	for _, a := range v.Abilities {
		if s, ok := a.(SpellAbility); ok {
			return s.Effect, true
		}
	}
	return Effect{}, false
}

// UsualZones returns the zones its abilities function in unless they say others (113.6): the battlefield for a permanent's, the stack for an instant's or sorcery's.
func (v *CopiableValues) UsualZones() ZoneSet {
	if !v.Types.IsPermanent() {
		return NewZoneSet(ZoneStack)
	}
	return NewZoneSet(ZoneBattlefield)
}

// OracleCard is a card as the Oracle card reference has it (108.1), the same for every copy: the copiable values of each of its faces, the front one first.
// A constructor builds it, [OracleCard.Check] says whether it is one the rules know, and nothing changes it afterward.
type OracleCard struct {
	faces  []CopiableValues
	forms  []CastForm // the forms it may be cast in besides itself (601.3e)
	layout Layout     // which kind of card it is, which a constructor sets
	err    error      // why it isn't a card the rules know, if a constructor found it isn't
	// missing says what of its Oracle text the engine doesn't play, which [PartlyWired] gives; nil for a card it plays whole.
	missing []string
}

// Layout is what kind of card it is by how its faces and sets of characteristics are laid out, which says what it may be cast as.
// The rules give each kind its own section and no word for all of them. Its constructor sets it; an import of card data (#117) chooses the constructor.
type Layout int

const (
	LayoutNormal           Layout = iota + 1 // one face, with only its normal characteristics
	LayoutSplit                              // a split card (709), never cast as itself (709.3)
	LayoutAdventurer                         // an adventurer card (716)
	LayoutPrototype                          // a prototype card (719)
	LayoutModalDoubleFaced                   // a modal double-faced card (712.1, 712.3)
	// LayoutNonmodalDoubleFaced is a nonmodal double-faced card (712.1, 712.2): its back face is cast only transformed (712.8a) and has its front face's mana value (712.6b, 712.6d).
	LayoutNonmodalDoubleFaced
)

// String returns the name the rules give the kind of card.
func (l Layout) String() string {
	switch l {
	case LayoutNormal:
		return "normal"
	case LayoutSplit:
		return "split"
	case LayoutAdventurer:
		return "adventurer"
	case LayoutPrototype:
		return "prototype"
	case LayoutModalDoubleFaced:
		return "modal double-faced"
	case LayoutNonmodalDoubleFaced:
		return "nonmodal double-faced"
	}
	return fmt.Sprintf("Layout(%d)", l)
}

// CastAsItself reports whether a card of the layout may be cast as itself: a split card is never, only as one of its halves, or both fused (709.3).
func (l Layout) CastAsItself() bool { return l != LayoutSplit }

// BackFaceTransformedOnly reports whether the back face of a card of the layout is cast only transformed, with its front face's mana value:
// that of a nonmodal double-faced card (712.8a, 712.6b).
func (l Layout) BackFaceTransformedOnly() bool { return l == LayoutNonmodalDoubleFaced }

// Layout returns which kind of card it is.
func (c *OracleCard) Layout() Layout { return c.layout }

// Permanent returns the card that becomes a permanent as it resolves (608.3a), which is the engine's to do: it has no spell ability (113.3a).
// Its types are among the permanent types (110.4).
func Permanent(v CopiableValues) *OracleCard {
	v.isSpell = false
	return newCard(v)
}

// Instant returns the instant whose spell ability (113.3a) is the [SpellAbility] among its Abilities.
func Instant(v CopiableValues) *OracleCard {
	v.Types |= NewTypeSet(CardTypeInstant)
	v.isSpell = true
	return newCard(v)
}

// Sorcery returns the sorcery whose spell ability (113.3a) is the [SpellAbility] among its Abilities.
func Sorcery(v CopiableValues) *OracleCard {
	v.Types |= NewTypeSet(CardTypeSorcery)
	v.isSpell = true
	return newCard(v)
}

func newCard(v CopiableValues) *OracleCard {
	v.Partners = slices.Clone(v.Partners)
	v.Abilities = slices.Clone(v.Abilities)
	printAbilities(v.Oracle, v.Abilities)
	return &OracleCard{faces: []CopiableValues{v}, layout: LayoutNormal}
}

// printAbilities gives each of the abilities the paragraph of the Oracle text it says it is (113.2c), in place.
func printAbilities(oracle string, abilities []Ability) {
	for i, a := range abilities {
		switch a := a.(type) {
		case TriggeredAbility:
			abilities[i] = a.printedIn(oracle)
		case Static:
			if a.anchor != "" {
				abilities[i] = a.printedIn(oracle)
			}
		case ManaAbility, TriggeredManaAbility, ActivatedAbility, SpellAbility, ParameterizedKeyword:
		}
	}
}

// PartlyWired returns the card, which the engine plays only in part: each of missing says what of its Oracle text the engine doesn't play, and why,
// with the issue that tracks it if one does. A game plays the card as the rest of its text says, so a simulation of a deck that holds it is not one of the printed card.
func PartlyWired(card *OracleCard, missing ...string) *OracleCard {
	c := *card
	c.missing = slices.Concat(card.missing, missing)
	return &c
}

// Missing returns what of its Oracle text the engine doesn't play ([PartlyWired]); nil for a card it plays whole.
func (c *OracleCard) Missing() []string { return slices.Clone(c.missing) }

// Front returns the copiable values of the front face, the only ones a single-faced card has.
func (c *OracleCard) Front() CopiableValues {
	v := c.faces[0]
	v.Partners = slices.Clone(v.Partners)
	v.Abilities = slices.Clone(v.Abilities)
	return v
}
