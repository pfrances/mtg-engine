package cards

import "mtg-engine/model"

func helmOfTheHost() *model.OracleCard {
	return model.Permanent(face("Helm of the Host", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat), model.Do(func(ctx model.Ctx) {
				equipped := ctx.Object(ctx.Source()).AttachedTo
				if equipped == 0 {
					return
				}
				tokens := ctx.CreateTokenCopies(equipped, func(v *model.CopiableValues) { v.Supertypes &^= model.NewSupertypeSet(model.SupertypeLegendary) })
				ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(tokens), Mods: []model.Mod{
					model.AddKeywords{Keywords: keywords(model.KeywordHaste)},
				}})
			})).Paragraph(1),
			model.Equip(model.Cost{Mana: cost(5)}),
		},
	}))
}
