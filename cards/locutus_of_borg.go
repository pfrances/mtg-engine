package cards

import "mtg-engine/model"

func locutusOfBorg() *model.OracleCard {
	assimilates := model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(borgToken(), 1) }))
	return creatureCard(face("Locutus of Borg", model.CopiableValues{
		Keywords: keywords(model.KeywordLifelink),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods:    []model.Mod{model.GrantAbility{Ability: assimilates}},
			}},
		},
	}))
}
