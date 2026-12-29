package cards

import "mtg-engine/model"

func lordOfTheUndead() *model.OracleCard {
	return creatureCard(face("Lord of the Undead", model.CopiableValues{
		Abilities: []model.Ability{
			getsPlusOnePlusOne(another(zombieCreature())),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1, black), Tap: true},
				Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(zombie())), func(ctx model.Ctx, cards []model.ObjectID) {
					ctx.ReturnToHand(cards...)
				}),
			},
		},
	}))
}
