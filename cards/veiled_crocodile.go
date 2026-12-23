package cards

import (
	"slices"

	"mtg-engine/model"
)

func veiledCrocodile() *model.OracleCard {
	aPlayerHasNoCards := func(v model.View) bool {
		return slices.ContainsFunc(v.Players(), func(p model.PlayerID) bool { return len(v.Hand(p, model.ObjectFilter{})) == 0 })
	}
	isAnEnchantment := func(v model.View, _ struct{}) bool { return v.Object(v.Source()).Types.Has(model.CardTypeEnchantment) }
	return model.Permanent(face("Veiled Crocodile", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.State(aPlayerHasNoCards).If(isAnEnchantment), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{
					model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Crocodile")}},
					model.SetPT{PT: model.Fixed(model.PT{Power: 4, Toughness: 4})},
				}})
			})).Paragraph(1),
		},
	}))
}
