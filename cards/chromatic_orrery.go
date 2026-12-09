package cards

import "mtg-engine/model"

// "Colorless," "artifact," and "gold" are not colors (ruling of 2020-06-23): a colorless permanent adds none.
func chromaticOrrery() *model.OracleCard {
	return model.Permanent(face("Chromatic Orrery", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.SpendMana{Players: model.You(), AsThough: model.SpendAsThoughAnyColor}}}}},
			model.AddsMana(model.Mana{model.ColorColorless: 5}),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.Generic(5), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					var colors model.Colors
					for _, id := range ctx.Permanents(youControl(model.ObjectFilter{})) {
						colors |= ctx.Object(id).Colors()
					}
					ctx.Draw(colors.Count(), ctx.You())
				}),
			},
		},
	}))
}
