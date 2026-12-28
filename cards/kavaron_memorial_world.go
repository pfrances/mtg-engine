package cards

import "mtg-engine/model"

func kavaronMemorialWorld() *model.OracleCard {
	return model.Permanent(face("Kavaron, Memorial World", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(red)),
			model.Station(),
		}, model.Stations(
			model.StationSymbol{N: 12, Abilities: []model.Ability{model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1, red), Tap: true, SacrificeN: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}}},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.CreateTokens(robotToken(), 1)
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.Matching{Filter: creatureYouControl()},
						Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}, model.AddKeywords{Keywords: keywords(model.KeywordHaste)}},
					})
				}),
			}}},
		)...),
	}))
}

func robotToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Robot Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Robot"), Power: 2, Toughness: 2,
	})
}
