package cards

import "mtg-engine/model"

func theImmortalSun() *model.OracleCard {
	return model.Permanent(face("The Immortal Sun", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypePlaneswalker)}},
				Mod: model.ActivationProhibition{
					LoyaltyAbilities: true,
					Text:             "Players can't activate planeswalkers' loyalty abilities.",
				},
			}}}},
			model.Whenever(model.BeginningOf(model.You(), model.StepDraw), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, youCast)}}}},
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: creatureYouControl()},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
		},
	}))
}
