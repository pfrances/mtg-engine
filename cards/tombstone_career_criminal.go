package cards

import "mtg-engine/model"

func tombstoneCareerCriminal() *model.OracleCard {
	return creatureCard(face("Tombstone, Career Criminal", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(villain())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.ReturnToHand(targets...)
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, model.CostFilterOf(youCastSpellOf(subtypeVillain)))}}}},
		},
	}))
}
