package cards

import "mtg-engine/model"

// revealTop has the player reveal the top n cards of their library, or all of them if there are fewer, and returns them, the top one first (701.20a).
func revealTop(ctx model.Ctx, p model.PlayerID, n int) []model.ObjectID {
	top := ctx.UnseenTopCards(p, n)
	ctx.Reveal(top...)
	return top
}
