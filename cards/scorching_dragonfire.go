package cards

import "mtg-engine/model"

// Scorching Dragonfire deals 3 damage to target creature or planeswalker. If that creature or planeswalker would die this turn, exile it instead.
func scorchingDragonfire() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Scorching Dragonfire", ManaCost: cost(1, red),
		Oracle: "Scorching Dragonfire deals 3 damage to target creature or planeswalker. If that creature or planeswalker would die this turn, exile it instead.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureOrPlaneswalker()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, t := range targets {
					ctx.Damage(ctx.Source(), 3, model.RecipientObject(t))
				}
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Replacements: []model.ScopedReplacement{{Affected: model.TheseObjects(targets), Effect: model.Replacement{
					Text: "If that creature or planeswalker would die this turn, exile it instead.",
					// It dies: a permanent goes from the battlefield to a graveyard (700.4).
					Applies: func(_ model.View, m model.ProposedMove) bool {
						return m.From == model.ZoneBattlefield && m.To == model.ZoneGraveyard
					},
					Modify: func(_ model.View, m model.ProposedMove) model.ProposedMove { m.To = model.ZoneExile; return m },
				}}}})
			})},
		},
	})
}
