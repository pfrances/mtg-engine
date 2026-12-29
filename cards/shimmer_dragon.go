package cards

import "mtg-engine/model"

func shimmerDragon() *model.OracleCard {
	artifacts := youControl(artifact())
	withFourArtifacts := this()
	withFourArtifacts.Where = func(v model.View, _ model.Object) bool { return len(v.Permanents(artifacts)) >= 4 }
	return creatureCard(face("Shimmer Dragon", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: withFourArtifacts}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof)}}}},
			model.ActivatedAbility{
				Cost:   model.Cost{TapUntapped: model.NamedCost{N: 2, Filter: &artifacts}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}
