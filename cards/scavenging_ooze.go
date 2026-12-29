package cards

import "mtg-engine/model"

func scavengingOoze() *model.OracleCard {
	return creatureCard(face("Scavenging Ooze", model.CopiableValues{
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Mana: cost(0, green)},
			Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, t := range targets {
					wasCreature := ctx.Object(t).Types.Has(model.CardTypeCreature)
					ctx.Exile(t)
					if wasCreature {
						ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
						ctx.GainLife(1, ctx.You())
					}
				}
			}),
		}},
	}))
}
