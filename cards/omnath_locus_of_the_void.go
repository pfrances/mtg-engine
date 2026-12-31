package cards

import "mtg-engine/model"

func omnathLocusOfTheVoid() *model.OracleCard {
	return creatureCard(face("Omnath, Locus of the Void", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: this()},
				Mods: []model.Mod{model.ModifyPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					n := v.UnspentMana(v.You())
					return model.PT{Power: n, Toughness: n}
				})}},
			}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.UnspentManaBecomesColorless{Players: model.You()}}}}},
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(func(ctx model.Ctx) {
				ctx.AddMana(ctx.You(), model.Mana{model.ColorColorless: 2}, model.ManaTerms{})
			})).Paragraph(3),
		},
	}))
}
