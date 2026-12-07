package model

// ColorIdentity returns the card's color identity: the colors of the mana symbols in its mana cost and the colors of its color indicator (903.4).
// TODO(#18): the mana symbols in its rules text, its characteristic-defining abilities and its back face count too.
func (v *CopiableValues) ColorIdentity() Colors {
	return v.ColorIndicator | v.ManaCost.Colors() // 105.2c: colorless mana has no color; a Phyrexian mana symbol has its color (107.4f)
}

// CanBeCommander reports whether the card may be a player's commander: a legendary creature card (903.3), or, as one of two commanders, a legendary Background enchantment card (702.124k).
// It says nothing of whether two cards may be commanders together, which [CanBeCommandersTogether] does.
//
// TODO(#88): a planeswalker card may be a Brawl commander (903.12c).
func (v *CopiableValues) CanBeCommander(paired bool) bool {
	if !v.Supertypes.Has(SupertypeLegendary) {
		return false
	}
	background := v.Types.Has(CardTypeEnchantment) && v.Subtypes.Has(SubtypeBackground)
	return v.Types.Has(CardTypeCreature) || paired && background // 903.3, 702.124k
}
