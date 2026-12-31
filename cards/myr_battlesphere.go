package cards

import "mtg-engine/model"

func myrBattlesphere() *model.OracleCard {
	untappedMyr := where(youControl(model.ObjectFilter{Subtypes: model.ListOf("Myr")}), func(_ model.View, o model.Object) bool { return !o.Tapped })
	return model.Permanent(face("Myr Battlesphere", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(myrToken(), 4)
			})).Paragraph(1),
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				among := ctx.Permanents(untappedMyr)
				myr := ctx.ChooseSome(ctx.You(), model.Purpose{}, 0, len(among), among)
				ctx.Tap(myr...)
				x := len(myr)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: x})}}})
				if attacked, ok := ctx.Attacked(ctx.Source()); ok {
					ctx.Damage(ctx.Source(), x, attacked)
				}
			})).Paragraph(2),
		},
	}))
}
