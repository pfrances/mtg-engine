package cards

import "mtg-engine/model"

func curseOfTheSwine() *model.OracleCard {
	return model.Sorcery(face("Curse of the Swine", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.Exactly(model.View.X, model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				controllers := map[model.ObjectID]model.PlayerID{}
				for _, id := range targets {
					controllers[id] = ctx.Object(id).Controller
				}
				boars := map[model.PlayerID]int{}
				for _, exiled := range ctx.Exile(targets...) {
					boars[controllers[exiled.Object]]++
				}
				for _, p := range ctx.Players() {
					ctx.CreateTokensFor(p, model.CreatureToken(2, 2, model.NewColors(green), "Boar"), boars[p])
				}
			})},
		},
	}))
}
