package cards

import "mtg-engine/model"

func myrGalvanizer() *model.OracleCard {
	myr := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Myr")}
	return model.Permanent(face("Myr Galvanizer", model.CopiableValues{
		Abilities: []model.Ability{
			getsPlusOnePlusOne(another(youControl(myr))),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(1), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Untap(ctx.Permanents(another(youControl(myr)))...) }),
			},
		},
	}))
}
