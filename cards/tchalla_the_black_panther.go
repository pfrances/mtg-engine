package cards

import "mtg-engine/model"

func tchallaTheBlackPanther() *model.OracleCard {
	bigArtifact := where(artifact(), func(_ model.View, o model.Object) bool { return o.ManaValue() >= 4 })
	return creatureCard(face("T'Challa, the Black Panther", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(createTappedVibranium)).Paragraph(1),
			model.Whenever(model.Attacks(model.This()), model.Do(createTappedVibranium)).Paragraph(1),
			model.Whenever(model.Cast(model.You(), model.A(bigArtifact)), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, ctx.Source())
			})).Paragraph(2),
		},
	}))
}
