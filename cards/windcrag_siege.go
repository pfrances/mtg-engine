package cards

import "mtg-engine/model"

func windcragSiege() *model.OracleCard {
	const mardu, jeskai = "Mardu", "Jeskai"
	return model.Permanent(face("Windcrag Siege", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseWordAsEnters("As this enchantment enters, choose Mardu or Jeskai.", mardu, jeskai),
			model.Anchored(mardu, model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
				{Scope: model.Matching{Filter: youControl(model.ObjectFilter{})}, Mod: model.AdditionalTriggerOnAttacking{}},
			}}}),
			model.Anchored(jeskai, model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				goblins := ctx.CreateTokens(goblinToken(), 1)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(goblins),
					Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordLifelink, model.KeywordHaste)}},
				})
			}))),
		},
	}))
}

// goblinToken is the "1/1 red Goblin creature token".
func goblinToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Goblin Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Goblin"), Power: 1, Toughness: 1,
		ColorIndicator: model.NewColors(model.ColorRed),
	})
}
