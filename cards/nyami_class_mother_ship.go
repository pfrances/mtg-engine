package cards

import (
	"slices"

	"mtg-engine/model"
)

func nyamiClassMotherShip() *model.OracleCard {
	return model.Permanent(face("N'Yami-Class Mother Ship", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordVigilance, model.KeywordHaste),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(func(ctx model.Ctx) {
				for _, card := range ctx.LookAtTop(ctx.You(), 1) {
					// An Aura with nothing to enchant stays in the library (303.4g), so it isn't put onto the battlefield.
					if ctx.Object(card).Types.IsPermanent() && ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}) &&
						slices.ContainsFunc(ctx.PutOntoBattlefield(model.Entering{}, card), func(put model.LeftZone) bool { return put.To == model.ZoneBattlefield }) {
						continue
					}
					ctx.PutIntoHand(card)
				}
			})).Paragraph(2),
			model.Crew(3),
		},
	}))
}
