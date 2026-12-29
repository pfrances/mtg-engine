package cards

import (
	"slices"

	"mtg-engine/model"
)

func linvalaThePreserver() *model.OracleCard {
	moreLife := func(v model.View, _ model.List[model.EnteredZone]) bool {
		return slices.ContainsFunc(v.Opponents(), func(p model.PlayerID) bool { return v.Life(p) > v.Life(v.You()) })
	}
	moreCreatures := func(v model.View, _ model.List[model.EnteredZone]) bool {
		yours := len(v.Permanents(creatureYouControl()))
		return slices.ContainsFunc(v.Opponents(), func(p model.PlayerID) bool { return len(v.Permanents(controlledBy(p, creature()))) > yours })
	}
	return creatureCard(face("Linvala, the Preserver", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()).If(moreLife), youGainLife(5)).Paragraph(2),
			model.Whenever(model.Enters(model.This()).If(moreCreatures), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(angelToken(3), 1) })).Paragraph(3),
		},
	}))
}
