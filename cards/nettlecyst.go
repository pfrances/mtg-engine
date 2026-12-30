package cards

import "mtg-engine/model"

func nettlecyst() *model.OracleCard {
	artifactsAndEnchantments := youControl(artifactOrEnchantment())
	return model.Permanent(face("Nettlecyst", model.CopiableValues{
		Abilities: []model.Ability{
			// Living weapon (702.92a).
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				for _, germ := range ctx.CreateTokens(phyrexianGermToken(), 1) {
					ctx.Attach(ctx.Source(), germ)
				}
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{model.ModifyPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					n := len(v.Permanents(artifactsAndEnchantments))
					return model.PT{Power: n, Toughness: n}
				})}},
			}},
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}

func phyrexianGermToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Phyrexian Germ Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Germ"),
		ColorIndicator: model.NewColors(black),
	})
}
