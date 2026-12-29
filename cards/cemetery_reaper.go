package cards

import "mtg-engine/model"

func cemeteryReaper() *model.OracleCard {
	return creatureCard(face("Cemetery Reaper", model.CopiableValues{
		Abilities: []model.Ability{
			getsPlusOnePlusOne(another(youControl(zombieCreature()))),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2, black), Tap: true},
				Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, creature()), func(ctx model.Ctx, cards []model.ObjectID) {
					ctx.Exile(cards...)
					createAZombie(ctx)
				}),
			},
		},
	}))
}
