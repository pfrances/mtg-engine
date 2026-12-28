package cards

import (
	"slices"

	"mtg-engine/model"
)

func tpringNeverParted() *model.OracleCard {
	return creatureCard(face("T'Pring, Never Parted", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.OnTwo(model.TargetPermanent(another(creatureYouControl())), model.TargetPermanent(anOpponentControls(creature())),
				func(ctx model.Ctx, yours, theirs []model.ObjectID) {
					if len(yours) == 1 && len(theirs) == 1 && ctx.May(ctx.You(), model.Purpose{Action: model.ActionFight}) && ctx.Fight(yours[0], theirs[0]) {
						drawForEachThatDies(ctx, yours[0], theirs[0])
					}
				})).Paragraph(1),
		},
	}))
}

// drawForEachThatDies is "Whenever a creature that fought this way dies this turn, you draw a card." (603.7).
func drawForEachThatDies(ctx model.Ctx, fought ...model.ObjectID) {
	thoseWhoFought := where(creature(), func(_ model.View, o model.Object) bool { return slices.Contains(fought, o.ID) })
	ctx.CreateDelayedTriggerThisTurn(model.Whenever(model.Dies(model.A(thoseWhoFought)), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })))
}
