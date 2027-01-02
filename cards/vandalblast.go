package cards

import "mtg-engine/model"

func vandalblast() *model.OracleCard {
	notYours := youDontControl(artifact())
	return model.Sorcery(face("Vandalblast", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(notYours), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Destroy(targets...)
		})}},
		AlternativeCosts: []model.AlternativeCost{model.Overload(model.Cost{Mana: cost(4, model.ColorRed)}, model.Do(func(ctx model.Ctx) {
			ctx.Destroy(ctx.Permanents(notYours)...)
		}))},
	}))
}
