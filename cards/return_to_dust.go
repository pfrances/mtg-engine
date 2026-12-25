package cards

import "mtg-engine/model"

func returnToDust() *model.OracleCard {
	duringTheirMainPhase := func(v model.View) int {
		if v.Step().IsMain() && v.ActivePlayer() == v.You() {
			return 1
		}
		return 0
	}
	return model.Instant(face("Return to Dust", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.AndUpToOther(duringTheirMainPhase, model.TargetPermanent(artifactOrEnchantment())),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.Exile(targets...) })},
		},
	}))
}
