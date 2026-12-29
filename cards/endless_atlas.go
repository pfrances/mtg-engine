package cards

import "mtg-engine/model"

func endlessAtlas() *model.OracleCard {
	return model.Permanent(face("Endless Atlas", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:      model.Cost{Mana: cost(2), Tap: true},
				Condition: youControlThreeLandsWithTheSameName,
				Effect:    model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}

// youControlThreeLandsWithTheSameName is "you control three or more lands with the same name"; objects without a name don't share one (201.2a).
func youControlThreeLandsWithTheSameName(v model.View) bool {
	named := map[string]int{}
	for _, id := range v.Permanents(youControl(land())) {
		if name := v.Object(id).Name; name != "" {
			named[name]++
			if named[name] == 3 {
				return true
			}
		}
	}
	return false
}
