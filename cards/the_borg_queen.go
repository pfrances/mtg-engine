package cards

import "mtg-engine/model"

func theBorgQueen() *model.OracleCard {
	collect := model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
		exiled, found := exileFromTopUntil(ctx, opponents[0], func(o model.Object) bool { return o.Types.Has(model.CardTypeCreature) })
		if found != 0 {
			exiled = exiled[:len(exiled)-1]
			assimilate(ctx, found)
		}
		ctx.PutIntoLibrary(onTheBottomInARandomOrder(), exiled...)
	})
	artifactCreaturesYouControl := where(creatureYouControl(), func(_ model.View, o model.Object) bool { return o.Types.Has(model.CardTypeArtifact) })
	return creatureCard(face("The Borg Queen", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreaturesYouControl},
				Mods:    []model.Mod{model.ModifyPT{PT: model.PT{Power: 2, Toughness: 2}}},
			}},
			model.Whenever(model.Enters(model.This()), collect).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), collect).Paragraph(2),
		},
	}))
}
