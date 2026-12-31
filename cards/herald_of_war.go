package cards

import "mtg-engine/model"

func heraldOfWar() *model.OracleCard {
	angelOrHumanYouCast := func(v model.View, c model.AnnouncedCasting) bool {
		return youCast(v, c.Casting) && (c.Spell.Subtypes.Has("Angel") || c.Spell.Subtypes.Has("Human"))
	}
	return model.Permanent(face("Herald of War", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.SpellCostEffect{Spells: angelOrHumanYouCast, Generic: -1, ForEach: countersOnSource(model.CounterKindPlusOnePlusOne)}}}}},
		},
	}))
}
