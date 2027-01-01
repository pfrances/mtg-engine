package cards

import (
	"slices"

	"mtg-engine/model"
)

func genesisUltimatum() *model.OracleCard {
	return model.Sorcery(face("Genesis Ultimatum", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				top := ctx.LookAtTop(ctx.You(), 5)
				var permanents []model.ObjectID
				for _, id := range top {
					if ctx.Object(id).Types.IsPermanent() {
						permanents = append(permanents, id)
					}
				}
				chosen := ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, 0, len(permanents), permanents)
				ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(ctx.You())}, chosen...)
				ctx.PutIntoHand(slices.DeleteFunc(top, func(id model.ObjectID) bool { return slices.Contains(chosen, id) })...)
				ctx.Exile(ctx.Source())
			})},
		},
	}))
}
