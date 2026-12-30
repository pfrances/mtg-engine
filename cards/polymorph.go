package cards

import "mtg-engine/model"

// What Mass Polymorph and Synthetic Destiny both say: "Exile all creatures you control", then "reveal cards from the top of your library until you reveal that many
// creature cards, put all creature cards revealed this way onto the battlefield, then shuffle the rest of the revealed cards into your library".
// Dack Fayden, Helping Hand reveals and shuffles the same way, for a number of its own.
// Sunfall counts what it exiles as they do.

// exileYourCreatures exiles the creatures you control and returns how many were exiled, which "that many" reads.
func exileYourCreatures(ctx model.Ctx) int {
	return exileAndCount(ctx, ctx.Permanents(creatureYouControl()))
}

// exileAndCount exiles the permanents and returns how many were exiled, which "the number [...] exiled this way" reads.
func exileAndCount(ctx model.Ctx, ids []model.ObjectID) int {
	exiled := 0
	for _, left := range ctx.Exile(ids...) {
		if left.To == model.ZoneExile {
			exiled++
		}
	}
	return exiled
}

// putThatManyCreatureCardsOntoTheBattlefield reveals until n creature cards are revealed, or the whole library, puts them onto the battlefield at once, then shuffles,
// and returns what happened to them. The other revealed cards never left the library, so shuffling it shuffles them in; it is shuffled even if none was revealed (701.24d).
func putThatManyCreatureCardsOntoTheBattlefield(ctx model.Ctx, n int) []model.LeftZone {
	_, creatures := revealUntil(ctx, ctx.You(), n, isCreatureCard)
	put := ctx.PutOntoBattlefield(model.Entering{}, creatures...)
	ctx.Shuffle(ctx.You())
	return put
}
