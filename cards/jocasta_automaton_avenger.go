package cards

import "mtg-engine/model"

func jocastaAutomatonAvenger() *model.OracleCard {
	yourCommander := youOwn(commander())
	return model.Permanent(face("Jocasta, Automaton Avenger", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.A(yourCommander), model.APlayer()), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
			model.Whenever(model.Attacks(model.OneOrMore(yourCommander).ControlledBy(model.You())), model.Do(func(ctx model.Ctx) {
				if ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}) {
					ctx.PutOntoBattlefield(model.Entering{Tapped: true, Attacking: true}, ctx.Source())
				}
			})).Paragraph(3).FunctioningIn(model.ZoneGraveyard),
		},
	}))
}
