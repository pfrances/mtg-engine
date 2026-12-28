package cards

import "mtg-engine/model"

func berserk() *model.OracleCard {
	return model.PartlyWired(model.Instant(face("Berserk", model.CopiableValues{
		Own: model.CastRules{Prohibitions: []model.CastProhibition{{
			Spells: func(_ model.View, c model.Casting) bool { return c.Step >= model.StepCombatDamage },
			Text:   "Cast this spell only before the combat damage step.",
		}}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, t := range targets {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{t}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordTrample)}, model.ModifyPT{PT: model.Fixed(model.PT{Power: ctx.Object(t).Power})}}})
				}
			})},
		},
	})), "the delayed trigger that destroys the creature at the beginning of the next end step if it attacked this turn")
}
