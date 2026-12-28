package cards

import "mtg-engine/model"

func kesEvolvingTelepath() *model.OracleCard {
	return creatureCard(face("Kes, Evolving Telepath", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(agesThenDraws)).Paragraph(1),
		},
	}))
}

// agesThenDraws puts a time counter on Kes, draws a card for each one on her, then sacrifices her from nine of them. If she has left, she is read as she last was (608.2h),
// no counter goes on her, and there is nothing to sacrifice.
func agesThenDraws(ctx model.Ctx) {
	ctx.PutCounters(model.CounterKindTime, 1, ctx.Source())
	n := ctx.Object(ctx.Source()).Counters.Of(model.CounterKindTime)
	ctx.Draw(n, ctx.You())
	if n >= 9 {
		ctx.SacrificeChosen(1, this(), ctx.You())
	}
}
