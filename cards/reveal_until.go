package cards

import (
	"math"

	"mtg-engine/model"
)

// revealUntil reveals cards from the top of the library of the player until n that are sought are revealed, or the whole library (701.20a).
// It returns the cards revealed and those sought among them, the top one first; all stay in the library.
func revealUntil(ctx model.Ctx, p model.PlayerID, n int, sought func(model.Object) bool) (revealed, found []model.ObjectID) {
	for _, id := range ctx.UnseenTopCards(p, math.MaxInt) {
		if len(found) == n {
			break
		}
		revealed = append(revealed, id)
		if sought(ctx.Object(id)) {
			found = append(found, id)
		}
	}
	ctx.Reveal(revealed...)
	return revealed, found
}

// revealUntilOne is [revealUntil] for a single card: it returns the one sought, none if the library holds none, and the other cards revealed.
func revealUntilOne(ctx model.Ctx, p model.PlayerID, sought func(model.Object) bool) (found, others []model.ObjectID) {
	revealed, found := revealUntil(ctx, p, 1, sought)
	return found, revealed[:len(revealed)-len(found)] // the one sought is the last revealed
}
