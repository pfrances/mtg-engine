package cards

import "mtg-engine/model"

// This land enters tapped.
// {T}: Add {R}.
// Station (Tap another creature you control: Put charge counters equal to its power on this Planet. Station only as a sorcery.)
// 12+ | {1}{R}, {T}, Sacrifice a land: Create a 2/2 colorless Robot artifact creature token, then creatures you control get +1/+0 and gain haste until end of turn.
func kavaronMemorialWorld() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Kavaron, Memorial World", Types: model.NewTypeSet(model.CardTypeLand), Subtypes: model.ListOf("Planet"),
		Oracle: "This land enters tapped.\n{T}: Add {R}.\nStation (Tap another creature you control: Put charge counters equal to its power on this Planet. Station only as a sorcery.)\n" +
			"12+ | {1}{R}, {T}, Sacrifice a land: Create a 2/2 colorless Robot artifact creature token, then creatures you control get +1/+0 and gain haste until end of turn.",
		Replacements: []model.Replacement{model.EntersTapped()},
		Abilities: append([]model.Ability{
			model.AddsMana(one(red)),
			model.Station(),
		}, model.Stations(
			model.StationSymbol{N: 12, Abilities: []model.Ability{model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1, red), Tap: true, SacrificeN: model.SacrificeCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}}},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.CreateTokens(robotToken(), 1)
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.Matching{Filter: creatureYouControl()},
						Mods:    []model.Mod{model.ModifyPT{PT: model.PT{Power: 1}}, model.AddKeywords{Keywords: keywords(model.KeywordHaste)}},
					})
				}),
			}}},
		)...),
	})
}

// robotToken is the Robot token: a 2/2 colorless Robot artifact creature token.
func robotToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Robot Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Robot"), Power: 2, Toughness: 2,
	})
}
