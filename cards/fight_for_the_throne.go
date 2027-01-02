package cards

import "mtg-engine/model"

func fightForTheThrone() *model.OracleCard {
	return model.Instant(face("Fight for the Throne", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnTwo(model.TargetPermanent(creatureYouControl()), model.TargetPermanent(anOpponentControls(creature())),
				func(ctx model.Ctx, yours, theirs []model.ObjectID) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, yours...)
					if len(theirs) == 0 {
						return
					}
					if len(yours) == 1 {
						ctx.Fight(yours[0], theirs[0])
					}
					thatCreature := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool { return o.ID == theirs[0] })
					ctx.CreateDelayedTriggerThisTurn(model.Whenever(model.Dies(model.A(thatCreature)).If(func(v model.View, _ model.List[model.LeftZone]) bool {
						return youControlYourCommander(v)
					}), model.Do(becomeMonarch)))
				})},
		},
	}))
}
