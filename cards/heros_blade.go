package cards

import "mtg-engine/model"

func herosBlade() *model.OracleCard {
	legend := creatureYouControl()
	legend.Supertypes = model.NewSupertypeSet(model.SupertypeLegendary)
	return model.Permanent(face("Hero's Blade", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 2})}},
			}},
			model.WheneverThat(model.Enters(model.A(legend)), model.DoThat(func(ctx model.Ctx, entered model.List[model.EnteredZone]) {
				for e := range entered.All {
					if ctx.May(ctx.You(), model.Purpose{Action: model.ActionAttach}) {
						ctx.Attach(ctx.Source(), e.Object)
					}
				}
			})).Paragraph(2),
			model.Equip(model.Cost{Mana: cost(4)}),
		},
	}))
}
