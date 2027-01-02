package cards

import "mtg-engine/model"

func progenitorsIcon() *model.OracleCard {
	return model.Permanent(face("Progenitor's Icon", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters(chooseType),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
			model.ActivatedAbility{
				Cost: model.Cost{Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					chosen := ctx.Object(ctx.Source()).Chosen.CreatureType
					ctx.Create(model.Next(model.UntilEndOfTurn), model.Continuous{Rules: []model.ScopedRulesMod{{
						Mod: model.AsThoughFlash{Spells: youCastSpellOf(chosen)},
					}}})
				}),
			},
		},
	}))
}
