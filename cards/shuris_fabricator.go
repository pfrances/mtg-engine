package cards

import "mtg-engine/model"

func shurisFabricator() *model.OracleCard {
	return model.Permanent(face("Shuri's Fabricator", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokensAs(model.Entering{Tapped: true}, model.VibraniumToken(), 2)
			})).Paragraph(1),
			model.ActivatedAbility{
				Cost:         model.Cost{Mana: cost(6), Tap: true},
				SorcerySpeed: true,
				Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(artifact())), func(ctx model.Ctx, cards []model.ObjectID) {
					ctx.PutOntoBattlefield(model.Entering{Counters: model.CountersOf(model.CounterKindFinality, 1)}, cards...)
				}),
			},
		},
	}))
}
