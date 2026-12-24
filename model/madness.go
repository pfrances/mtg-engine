package model

// Madness returns the two abilities of "Madness [cost]" (702.35a), for a card whose Oracle text prints it as the paragraph ([TriggeredAbility.Paragraph]):
//   - in a hand, "If a player would discard this card, that player discards it, but exiles it instead of putting it into their graveyard";
//   - in exile, "When this card is exiled this way, its owner may cast it by paying [cost] rather than paying its mana cost. If that player doesn't, they put
//     this card into their graveyard."
func Madness(cost Cost, paragraph int) []Ability {
	instead := alternative(AlternativeCostKindMadness, cost)
	exiledThisWay := Each(func(v View, e Discarded) bool { return e.ExiledThisWay && e.Object == v.Source() })
	return []Ability{
		itsOwn(NewZoneSet(ZoneHand), Replacement[ProposedZoneChange]{
			Text:    "If you would discard this card, exile it instead of putting it into your graveyard.",
			Applies: func(_ View, m ProposedZoneChange) bool { return m.Discard != 0 && m.To == ZoneGraveyard },
			Modify: func(_ Replacing, m ProposedZoneChange) ProposedZoneChange {
				m.To, m.ExiledThisWay = ZoneExile, true
				return m
			},
		}),
		Whenever(exiledThisWay, Do(func(ctx Ctx) {
			if !ctx.MayCastFor(ctx.Source(), instead) {
				ctx.PutIntoGraveyard(ctx.Source())
			}
		})).FunctioningIn(ZoneExile).Paragraph(paragraph),
	}
}
