package model

// ColorIdentity returns the card's color identity: the colors of the mana symbols in its mana cost and the colors of its color indicator (903.4).
// TODO(#18): the mana symbols in its rules text, its characteristic-defining abilities and its back face count too.
func (v *CopiableValues) ColorIdentity() Colors {
	return v.ColorIndicator | v.ManaCost.Colors() // 105.2c: colorless mana has no color; a Phyrexian mana symbol has its color (107.4f)
}

// CommanderColorIdentity returns the combined color identities of a player's commanders (903.4, 702.124c), empty without a commander (903.4f).
func CommanderColorIdentity(commanders ...CopiableValues) Colors {
	var identity Colors
	for _, c := range commanders {
		identity |= c.ColorIdentity()
	}
	return identity
}

// DesignationRule is the rule that says each deck has a legendary card designated as its commander: 903.3, or 903.12c in a Brawl game.
func DesignationRule(brawl bool) string {
	if brawl {
		return "903.12c"
	}
	return "903.3"
}

// CommanderRuleBroken returns the rule that keeps the card from being a player's commander, "" if it can be one; paired is whether the player designates two commanders.
// A card that is no legendary creature card, nor in a Brawl game a legendary planeswalker card, breaks [DesignationRule].
// A legendary Background enchantment card can be a commander only as one of two: alone, it breaks 702.124k, in any format.
// It says nothing of whether two cards may be commanders together, which [PairRuleBroken] does.
// Of two commanders, every card that breaks it breaks [DesignationRule]: a Background passes then, so a caller that reports one rule for several cards may rely on that.
// TODO(#157): a legendary Vehicle card, and a legendary Spacecraft card with a power and toughness (903.3), and a card that says it can be a commander (903.3a), can't be one yet: see [CopiableValues.CommanderNotYetSupported].
func (v *CopiableValues) CommanderRuleBroken(paired, brawl bool) string {
	if v.isLegendaryBackground() {
		if paired {
			return ""
		}
		return "702.124k"
	}
	if v.Supertypes.Has(SupertypeLegendary) && (v.Types.Has(CardTypeCreature) || brawl && v.Types.Has(CardTypePlaneswalker)) {
		return ""
	}
	return DesignationRule(brawl)
}

// CanBeCommander reports whether the card may be a player's commander; see [CopiableValues.CommanderRuleBroken].
func (v *CopiableValues) CanBeCommander(paired, brawl bool) bool {
	return v.CommanderRuleBroken(paired, brawl) == ""
}

// isLegendaryBackground reports whether the card is a legendary Background enchantment card (702.124k).
func (v *CopiableValues) isLegendaryBackground() bool {
	return v.Supertypes.Has(SupertypeLegendary) && v.Types.Has(CardTypeEnchantment) && v.Subtypes.Has(SubtypeBackground)
}

// CommanderNotYetSupported reports whether the card is one that 903.3 lets be a commander and the engine still refuses: a legendary Vehicle card, or a legendary Spacecraft card with a power/toughness box.
// A Spacecraft card has one when its power or toughness isn't 0: the model doesn't tell a box that reads 0/0 from none.
// TODO(#157): a legendary Vehicle or Spacecraft is a commander too, and so is a card that says it can be one (903.3a).
func (v *CopiableValues) CommanderNotYetSupported() bool {
	if !v.Supertypes.Has(SupertypeLegendary) {
		return false
	}
	return v.Subtypes.Has("Vehicle") || v.Subtypes.Has("Spacecraft") && (v.Power != 0 || v.Toughness != 0)
}
