package cards

import "mtg-engine/model"

func fleetCaptainChristopherPike() *model.OracleCard {
	twoOthers := model.Exactly(2, model.TargetPermanent(another(creature())))
	return creatureCard(face("Fleet Captain Christopher Pike", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(1), Tap: true},
				Effect: model.On(twoOthers, func(ctx model.Ctx, targets []model.ObjectID) { ctx.Untap(targets...) }),
			},
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(2), Tap: true},
				Effect: model.On(twoOthers, func(ctx model.Ctx, targets []model.ObjectID) { ctx.Tap(targets...) }),
			},
		},
	}))
}
