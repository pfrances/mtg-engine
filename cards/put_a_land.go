package cards

import "mtg-engine/model"

// mayPutALandFromHand is "you may put a land card from your hand onto the battlefield", tapped if said.
func mayPutALandFromHand(ctx model.Ctx, tapped bool) {
	if chosen, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), land())); ok {
		ctx.PutOntoBattlefield(model.Entering{Tapped: tapped}, chosen)
	}
}
