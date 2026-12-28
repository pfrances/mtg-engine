package cards

import "mtg-engine/model"

func kangSuspiciousCaptain() *model.OracleCard {
	goadedCreatures := creature()
	goadedCreatures.Goaded = true
	return creatureCard(face("Kang, Suspicious Captain", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.AnOpponent()}),
				func(ctx model.Ctx, targets []model.ObjectID) {
					goaded := append(model.TheseObjects{ctx.Source()}, targets...)
					ctx.Create(model.ForAsLongAs(youControlThis), model.Continuous{Rules: []model.ScopedRulesMod{{Scope: goaded, Mod: model.Goaded{}}}})
				})).Paragraph(1),
			model.Whenever(model.Attacks(model.OneOrMore(goadedCreatures)), model.On(model.TargetPermanent(youControl(creature())),
				func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, targets...)
				})).Paragraph(2),
		},
	}))
}
