package cards

import "mtg-engine/model"

func goreclawTerrorOfQalSisma() *model.OracleCard {
	powerful := func(v model.View, c model.AnnouncedCasting) bool {
		return youCast(v, c.Casting) && c.Spell.Types.Has(model.CardTypeCreature) && c.Spell.Power >= 4
	}
	return creatureCard(face("Goreclaw, Terror of Qal Sisma", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(2, powerful)}}}},
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(ctx.Permanents(withPowerAtLeast(creatureYouControl(), 4))),
					Mods: []model.Mod{
						model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})},
						model.AddKeywords{Keywords: keywords(model.KeywordTrample)},
					},
				})
			})).Paragraph(2),
		},
	}))
}
