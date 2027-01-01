package cards

import "mtg-engine/model"

func cleverConcealment() *model.OracleCard {
	yours := youControl(nonland())
	anyNumberOfYours := model.UpTo(func(v model.View) int { return len(v.Permanents(yours)) }, model.TargetPermanent(yours))
	return model.Instant(face("Clever Concealment", model.CopiableValues{
		Keywords: keywords(model.KeywordConvoke),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(anyNumberOfYours, func(ctx model.Ctx, targets []model.ObjectID) { ctx.PhaseOut(targets...) })},
		},
	}))
}
