package cards

import "mtg-engine/model"

func shoreLeavePlanet() *model.OracleCard {
	robot := func(v *model.CopiableValues) { nonlegendaryArtifact(v, "Robot") }
	return model.Permanent(face("Shore Leave Planet", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(blue)),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(4, blue)},
				Effect: model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
					for _, target := range targets {
						ctx.BecomeCopy(model.UntilEndOfTurn, ctx.Source(), target, robot)
					}
				}),
			},
		},
	}))
}
