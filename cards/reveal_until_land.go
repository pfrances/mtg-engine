package cards

import (
	"math"
	"slices"

	"mtg-engine/model"
)

// putTheFirstLandRevealedOntoTheBattlefield is "reveal cards from the top of your library until you reveal a land card. Put that card onto the battlefield tapped
// and the rest on the bottom of your library in a random order.".
func putTheFirstLandRevealedOntoTheBattlefield(ctx model.Ctx) {
	revealed := ctx.LookAtTop(ctx.You(), math.MaxInt)
	found := slices.IndexFunc(revealed, func(id model.ObjectID) bool { return ctx.Object(id).Types.Has(model.CardTypeLand) })
	if found >= 0 {
		ctx.PutOntoBattlefield(model.Entering{Tapped: true}, revealed[found])
		revealed = revealed[:found]
	}
	ctx.PutIntoLibrary(onTheBottomInARandomOrder(), revealed...)
}
