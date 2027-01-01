package cards

import "mtg-engine/model"

func shimmerDragon() *model.OracleCard {
	artifacts := youControl(artifact())
	withFourArtifacts := func(v model.View) bool { return len(v.Permanents(artifacts)) >= 4 }
	return creatureCard(face("Shimmer Dragon", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Condition: withFourArtifacts, Effect: model.Continuous{Objects: model.Matching{Filter: this()}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof)}}}},
			model.ActivatedAbility{
				Cost:   model.Cost{TapUntapped: model.NamedCost{N: 2, Filter: &artifacts}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}
