package cards

import "mtg-engine/model"

func righteousValkyrie() *model.OracleCard {
	angelOrCleric := model.ObjectFilter{Subtypes: model.ListOf(subtypeAngel, "Cleric")}
	farAhead := func(v model.View, _ model.Object) bool { return v.Life(v.You()) >= v.StartingLife()+7 }
	return creatureCard(face("Righteous Valkyrie", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.Enters(model.A(another(youControl(angelOrCleric)))), model.DoThat(func(ctx model.Ctx, entered model.List[model.EnteredZone]) {
				e, _ := entered.First()
				ctx.GainLife(ctx.Object(e.Object).Toughness, ctx.You()) // its toughness as it is, or as it last was (608.2h)
			})).Paragraph(2),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: where(creatureYouControl(), farAhead)},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
			}},
		},
	}))
}
