package model

// Flashback returns "Flashback [cost]" (702.34a): "You may cast this card from your graveyard if the resulting spell is an instant or sorcery spell by paying [cost]
// rather than paying its mana cost", a permission of the card's own, and the spell it is paid for is exiled instead of put anywhere else as it leaves the stack.
func Flashback(cost Cost) CastPermission {
	flashback := alternative(AlternativeCostKindFlashback, cost)
	flashback.replaces = []Replacement[ProposedZoneChange]{{
		Text:    "If the flashback cost was paid, exile this card instead of putting it anywhere else any time it would leave the stack.",
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To != ZoneExile },
		Modify: func(_ Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.To = ZoneExile
			return m
		},
	}}
	return CastPermission{From: ZoneGraveyard, Spells: InstantOrSorcery, Instead: flashback}
}
