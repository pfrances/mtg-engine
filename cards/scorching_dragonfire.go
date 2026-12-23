package cards

import "mtg-engine/model"

func scorchingDragonfire() *model.OracleCard {
	return model.Instant(face("Scorching Dragonfire", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureOrPlaneswalker()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, t := range targets {
					ctx.Damage(ctx.Source(), 3, model.RecipientObject(t))
				}
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Replacements: []model.ScopedReplacement{{Affected: model.TheseObjects(targets), Effect: model.Replacement[model.ProposedZoneChange]{
					Text: "If that creature or planeswalker would die this turn, exile it instead.",
					// It dies: a permanent goes from the battlefield to a graveyard (700.4).
					Applies: func(_ model.View, m model.ProposedZoneChange) bool {
						return m.From == model.ZoneBattlefield && m.To == model.ZoneGraveyard
					},
					Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
						m.To = model.ZoneExile
						return m
					},
				}}}})
			})},
		},
	}))
}
