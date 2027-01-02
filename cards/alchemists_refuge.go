package cards

import "mtg-engine/model"

func alchemistsRefuge() *model.OracleCard {
	return model.Permanent(face("Alchemist's Refuge", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(0, green, blue), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: model.AnySpell}}}})
				}),
			},
		},
	}))
}
