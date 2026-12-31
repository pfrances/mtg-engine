package cards

import "mtg-engine/model"

func visionSynthezoidAvenger() *model.OracleCard {
	outOfTurn := model.Cast(model.APlayer(), model.A(model.ObjectFilter{})).If(func(v model.View, cast model.List[model.SpellCast]) bool {
		spell, ok := cast.First()
		return ok && v.Object(spell.Spell).Controller != v.ActivePlayer()
	})
	return creatureCard(face("Vision, Synthezoid Avenger", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(outOfTurn, model.ChooseOne(
				model.NewMode("Put a +1/+1 counter on Vision", model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source()) })),
				model.NewMode("Vision phases out", model.Do(func(ctx model.Ctx) { ctx.PhaseOut(ctx.Source()) })),
			)).Paragraph(2),
		},
	}))
}
