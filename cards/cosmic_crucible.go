package cards

import "mtg-engine/model"

func cosmicCrucible() *model.OracleCard {
	return model.Permanent(face("Cosmic Crucible", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepPrecombatMain), model.Do(func(ctx model.Ctx) {
				for range 4 {
					color := ctx.ChooseColor(ctx.You(), model.Purpose{Action: model.ActionChooseColor}) // 608.2d: chosen as the ability resolves, for each mana
					ctx.AddMana(ctx.You(), one(color), model.ManaTerms{})
				}
			})).Paragraph(1),
			model.WheneverThat(model.Cast(model.You(), model.A(noncreature())), func(cast model.List[model.SpellCast]) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					if spell, ok := cast.First(); ok {
						ctx.CopySpellWithNewTargets(spell.Spell)
					}
				}).MayOnceEachTurn(model.Purpose{Action: model.ActionCopy}, always)
			}).Paragraph(2),
		},
	}))
}
