package cards

import "mtg-engine/model"

func extractionIntegrant() *model.OracleCard {
	shrinks := model.WheneverThat(model.BecomesBlocked(model.This(), model.A(creature())), model.DoThat(func(ctx model.Ctx, blocks model.List[model.BlockerDeclared]) {
		b, _ := blocks.First()
		ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{b.Blocker}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -1, Toughness: -1})}}})
	}))
	return creatureCard(face("Extraction Integrant", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordMenace)}, model.GrantAbility{Ability: shrinks}},
			}},
		},
	}))
}
