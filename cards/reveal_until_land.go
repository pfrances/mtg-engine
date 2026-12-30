package cards

import "mtg-engine/model"

// putTheFirstLandRevealedOntoTheBattlefield is "reveal cards from the top of your library until you reveal a land card. Put that card onto the battlefield tapped
// and the rest on the bottom of your library in a random order.".
func putTheFirstLandRevealedOntoTheBattlefield(ctx model.Ctx) {
	found, rest := revealUntilOne(ctx, ctx.You(), func(o model.Object) bool { return o.Types.Has(model.CardTypeLand) })
	ctx.PutOntoBattlefield(model.Entering{Tapped: true}, found...)
	ctx.PutIntoLibrary(onTheBottomInARandomOrder(), rest...)
}
