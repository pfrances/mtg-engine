package cards

import "mtg-engine/model"

func lokiTheDeceiver() *model.OracleCard {
	// illusion is "except it isn't legendary and it's an Illusion in addition to its other types" (707.9b).
	illusion := func(v *model.CopiableValues) {
		nonlegendary(v)
		addSubtypes(v, "Illusion")
	}
	dealCombatDamage := model.DealCombatDamage(model.OneOrMore(villain()).ControlledBy(model.You()), model.APlayer())
	return creatureCard(face("Loki, the Deceiver", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.On(model.TargetPermanent(another(youControl(villain()))), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					tokens := ctx.CreateTokenCopiesAs(model.Entering{Tapped: true, Attacking: true}, target, illusion, 1)
					sacrificeAtTheNextEndStep(ctx, tokens)
				}
			})).Paragraph(1),
			model.Whenever(dealCombatDamage, model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
		},
	}))
}
