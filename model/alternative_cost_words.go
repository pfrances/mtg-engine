package model

import (
	"fmt"
)

// AlternativeCostKind is which alternative cost a spell is cast for (118.9, 601.2b): the keyword that gives it, or, for one no keyword names, how 118.9 phrases it.
// It is how the rules refer to the cost later: "if its warp cost was paid", "bestowed". 0 is none: the spell is cast for its mana cost.
type AlternativeCostKind int

const (
	AlternativeCostKindWarp      AlternativeCostKind = iota + 1 // [Warp] (702.185a)
	AlternativeCostKindBestow                                   // [Bestow] (702.103a)
	AlternativeCostKindDisturb                                  // [Disturb] (702.146a)
	AlternativeCostKindMayhem                                   // [Mayhem] (702.187b)
	AlternativeCostKindMadness                                  // [Madness] (702.35a)
	AlternativeCostKindFlashback                                // [Flashback] (702.34a)
	AlternativeCostKindImpending                                // [Impending] (702.176a)
	// AlternativeCostKindWithoutPayingManaCost is "cast [it] without paying its mana cost" (118.9): {0}, to which additional costs and increases apply (601.2f).
	// Omniscience, cascade, discover.
	AlternativeCostKindWithoutPayingManaCost
	// AlternativeCostKindFromAnotherEffect is a cost another effect applies to the spell rather than its mana cost, other than casting it without paying its mana cost,
	// which no keyword names (118.9: "applied to it from another effect"). The rules tell it apart only by the effect that applies it, as the engine does by the
	// permission ([CastPermission]): Bolas's Citadel's life. A cost listed in a card's own text that no keyword names is
	// [AlternativeCostKindRatherThanPayingManaCost], so the catalog refuses one of this kind among a card's [CopiableValues].AlternativeCosts, but not as the Instead
	// of a permission of its own, which it can't tell from an effect's.
	AlternativeCostKindFromAnotherEffect
	// AlternativeCostKindRatherThanPayingManaCost is "You may [pay a cost] rather than pay this spell's mana cost" (118.9), a cost of the card's own text that no keyword names:
	// [RatherThanPayingManaCost].
	AlternativeCostKindRatherThanPayingManaCost
	// AlternativeCostKindMorph is {3} to cast the card face down (702.37c), which [CopiableValues.CostsThrough] gives a face with [Morph].
	AlternativeCostKindMorph
	AlternativeCostKindOverload // [Overload] (702.96a)
	AlternativeCostKindMiracle  // [Miracle] (702.94a)
)

// String returns the name the rules give the cost, "none" for the mana cost.
func (k AlternativeCostKind) String() string {
	switch k {
	case 0:
		return "none"
	case AlternativeCostKindWarp:
		return "warp"
	case AlternativeCostKindBestow:
		return "bestow"
	case AlternativeCostKindDisturb:
		return "disturb"
	case AlternativeCostKindMayhem:
		return "mayhem"
	case AlternativeCostKindMadness:
		return "madness"
	case AlternativeCostKindFlashback:
		return "flashback"
	case AlternativeCostKindImpending:
		return "impending"
	case AlternativeCostKindWithoutPayingManaCost:
		return "without paying its mana cost"
	case AlternativeCostKindFromAnotherEffect:
		return "from another effect"
	case AlternativeCostKindRatherThanPayingManaCost:
		return "rather than paying its mana cost"
	case AlternativeCostKindOverload:
		return "overload"
	case AlternativeCostKindMorph:
		return "morph"
	case AlternativeCostKindMiracle:
		return "miracle"
	}
	return fmt.Sprintf("AlternativeCostKind(%d)", k)
}
