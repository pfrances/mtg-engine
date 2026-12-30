package cards

import "mtg-engine/model"

// itDealsDamageToAnyTarget is "it deals [an amount of] damage to any target", of a trigger on a permanent entering: "it", the source of the damage, is that permanent,
// and the amount is read as the ability resolves, the permanent as it last existed if it has left (608.2h).
func itDealsDamageToAnyTarget(amount func(v model.View, it model.ObjectID) int) func(model.List[model.EnteredZone]) model.Effect {
	return func(entered model.List[model.EnteredZone]) model.Effect {
		e, _ := entered.First()
		return model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
			ctx.Damage(e.Object, amount(ctx, e.Object), targets...)
		})
	}
}
