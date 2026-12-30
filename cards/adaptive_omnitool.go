package cards

import (
	"slices"

	"mtg-engine/model"
)

func adaptiveOmnitool() *model.OracleCard {
	return model.Permanent(face("Adaptive Omnitool", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{model.ModifyPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					n := artifactsYouControl(v)
					return model.PT{Power: n, Toughness: n}
				})}},
			}},
			model.Whenever(model.Attacks(model.A(model.ObjectFilter{AttachedToSource: true})), model.Do(func(ctx model.Ctx) {
				top := ctx.LookAtTop(ctx.You(), 6)
				artifacts := slices.DeleteFunc(slices.Clone(top), func(id model.ObjectID) bool { return !artifact().Matches(ctx, ctx.Object(id)) })
				if chosen, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutIntoHand}, artifacts); ok {
					ctx.Reveal(chosen)
					ctx.PutIntoHand(chosen)
					top = slices.DeleteFunc(top, func(id model.ObjectID) bool { return id == chosen })
				}
				ctx.PutIntoLibrary(onTheBottomInARandomOrder(), top...)
			})).Paragraph(2),
			model.Equip(model.Cost{Mana: cost(3)}),
		},
	}))
}
