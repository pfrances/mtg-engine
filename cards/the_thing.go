package cards

import "mtg-engine/model"

func theThing() *model.OracleCard {
	wubrg := cost(0, model.ColorRed, model.ColorGreen, model.ColorWhite, model.ColorBlue)
	permanentsYouControl := func(v model.View) int { return len(v.Permanents(youControl(model.ObjectFilter{}))) }
	clobber := model.On(model.UpTo(permanentsYouControl, model.TargetPermanent(youControl(model.ObjectFilter{}))),
		func(ctx model.Ctx, targets []model.ObjectID) {
			for _, id := range targets {
				for kind, n := range ctx.Object(id).Counters.All() {
					ctx.PutCounters(kind, n, id)
				}
			}
		})
	return creatureCard(face("The Thing", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(youveCastANoncreatureSpell[model.StepBegan]), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 4, ctx.Source())
			})).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), model.Reflexive(func(trigger func(model.Ctx)) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					if ctx.MayPayMana(ctx.You(), wubrg) {
						trigger(ctx)
					}
				})
			}, "when you do", clobber)).Paragraph(3),
		},
	}))
}
