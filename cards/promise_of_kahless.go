package cards

import (
	"slices"

	"mtg-engine/model"
)

func thePromiseOfKahless() *model.OracleCard {
	return model.Sorcery(face("The Promise of Kahless", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				fodder := klingonOrWarrior(youControl(model.ObjectFilter{}))
				if len(ctx.Sacrificeable(fodder)) == 0 {
					return // 608.2d: what is impossible can't be chosen
				}
				if ctx.MayPay(ctx.You(), model.Purpose{Action: model.ActionSacrifice}) { // "If you do" (118.12)
					sacrificed := model.Became(ctx.SacrificeChosen(1, fodder, ctx.You()))
					others := slices.DeleteFunc(ctx.Graveyard(ctx.You(), klingonOrWarrior(creature())), func(id model.ObjectID) bool {
						return slices.Contains(sacrificed, id)
					})
					ctx.PutOntoBattlefield(model.Entering{}, others...)
				}
			})},
		},
	}))
}
