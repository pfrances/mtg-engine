package cards

import "mtg-engine/model"

func dismantlingWave() *model.OracleCard {
	return model.Sorcery(face("Dismantling Wave", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.UpToOneForEachOpponent(model.TargetPermanent(anOpponentControls(artifactOrEnchantment()))),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })},
			model.Cycling(model.Cost{Mana: cost(6, white, white)}),
			model.Whenever(model.Cycles(model.You(), model.This()), destroyAll(artifactOrEnchantment())).Paragraph(3),
		},
	}))
}
