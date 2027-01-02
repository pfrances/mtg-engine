package cards

import "mtg-engine/model"

func conduitOfWorlds() *model.OracleCard {
	nonlandPermanentCard := permanentCard(nonland())
	return model.Permanent(face("Conduit of Worlds", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.LandPermission{From: model.ZoneGraveyard, Lands: model.AnyCard}}}}},
			model.ActivatedAbility{
				Cost:         model.Cost{Tap: true},
				SorcerySpeed: true,
				Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(nonlandPermanentCard)), func(ctx model.Ctx, targets []model.ObjectID) {
					for _, card := range targets {
						if ctx.SpellsCast(model.ObjectFilter{Controller: model.You()}) == 0 && ctx.MayCast(card) {
							ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{
								Mod: model.CastProhibition{Spells: youCast, Text: "You can't cast additional spells this turn."},
							}}})
						}
					}
				}),
			},
		},
	}))
}
