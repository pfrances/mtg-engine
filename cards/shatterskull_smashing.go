package cards

import "mtg-engine/model"

func shatterskullSmashing() *model.OracleCard {
	smashing := model.Sorcery(face("Shatterskull Smashing", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnDivided(
				func(v model.View) int {
					if x := v.X(); x >= 6 {
						return 2 * x
					}
					return v.X()
				},
				model.UpTo(2, model.AsRecipient(model.TargetPermanent(creatureOrPlaneswalker()))),
				func(ctx model.Ctx, shares []model.Share[model.Recipient]) { ctx.DealDivided(ctx.Source(), shares...) })},
		},
	}))
	return model.ModalDoubleFaced(smashing, landFace("Shatterskull, the Hammer Pass", model.ColorRed, model.EntersTappedUnlessYouPayLife(payThreeLife, 3)))
}
