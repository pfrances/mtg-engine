package model

// DesignationRule is the rule that says each deck has a legendary card designated as its commander: 903.3, or 903.12c in a Brawl game.
func DesignationRule(brawl bool) string {
	if brawl {
		return "903.12c"
	}
	return "903.3"
}

// CommanderRuleBroken returns the rule that keeps the card from being a player's commander, "" if it can be one; paired is whether the player designates two commanders.
// A card that is no legendary creature card, Vehicle card or Spacecraft card with a power and toughness box, nor in a Brawl game a legendary planeswalker card,
// breaks [DesignationRule].
// A card that says it can be a commander can be one whatever it is (903.3a).
// A legendary Background enchantment card can be a commander only as one of two: alone, it breaks 702.124k, in any format.
// It says nothing of whether two cards may be commanders together, which [PairRuleBroken] does.
// Of two commanders, every card that breaks it breaks [DesignationRule]: a Background passes then, so a caller that reports one rule for several cards may rely on that.
func (v *CopiableValues) CommanderRuleBroken(paired, brawl bool) string {
	if v.MayBeCommander {
		return ""
	}
	if v.isLegendaryBackground() {
		if paired {
			return ""
		}
		return "702.124k"
	}
	if v.Supertypes.Has(SupertypeLegendary) && (v.isDesignable() || brawl && v.Types.Has(CardTypePlaneswalker)) {
		return ""
	}
	return DesignationRule(brawl)
}

// isDesignable reports whether the card is of a kind 903.3 and 903.12c both let a legendary card be designated as: a creature card, a Vehicle card,
// or a Spacecraft card with one or more power/toughness boxes.
func (v *CopiableValues) isDesignable() bool {
	return v.Types.Has(CardTypeCreature) || v.Subtypes.Has("Vehicle") || v.Subtypes.Has("Spacecraft") && v.StationPTBox
}

// isLegendaryBackground reports whether the card is a legendary Background enchantment card (702.124k).
func (v *CopiableValues) isLegendaryBackground() bool {
	return v.Supertypes.Has(SupertypeLegendary) && v.Types.Has(CardTypeEnchantment) && v.Subtypes.Has(SubtypeBackground)
}
