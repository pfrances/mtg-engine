package cards

import "mtg-engine/model"

func fleecemaneLion() *model.OracleCard {
	return creatureCard(face("Fleecemane Lion", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(3, model.ColorGreen, model.ColorWhite)},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Monstrosity(1, ctx.Source()) }),
			},
			model.Static{
				Condition: func(v model.View) bool { return v.Object(v.Source()).Monstrous },
				Effect: model.Continuous{
					Objects: model.Matching{Filter: model.ObjectFilter{This: true}},
					Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof, model.KeywordIndestructible)}},
				},
			},
		},
	}))
}
