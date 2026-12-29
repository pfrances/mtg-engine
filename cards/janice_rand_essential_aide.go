package cards

import "mtg-engine/model"

func janiceRandEssentialAide() *model.OracleCard {
	return creatureCard(face("Janice Rand, Essential Aide", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Enters(model.A(commanderYouControl())), model.DoThat(func(ctx model.Ctx, entered model.List[model.EnteredZone]) {
				e, _ := entered.First()
				aide(ctx, e.Object)
			})).Paragraph(1),
			model.WheneverThat(model.Attacks(model.A(commanderYouControl())), model.DoThat(func(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
				a, _ := attacks.First()
				aide(ctx, a.Attacker)
			})).Paragraph(1),
		},
	}))
}

// aide puts a +1/+1 counter on the commander, then reveals the library down to its first land, which it puts onto the battlefield tapped, and the rest on the bottom.
func aide(ctx model.Ctx, commander model.ObjectID) {
	ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, commander)
	putTheFirstLandRevealedOntoTheBattlefield(ctx)
}
