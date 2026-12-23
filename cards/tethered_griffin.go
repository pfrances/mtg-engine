package cards

import "mtg-engine/model"

func tetheredGriffin() *model.OracleCard {
	youControlNoEnchantment := func(v model.View) bool {
		return len(v.Permanents(youControl(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeEnchantment)}))) == 0
	}
	return model.Permanent(face("Tethered Griffin", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.State(youControlNoEnchantment), model.Do(func(ctx model.Ctx) {
				ctx.SacrificeChosen(1, this(), ctx.You())
			})).Paragraph(2),
		},
	}))
}
