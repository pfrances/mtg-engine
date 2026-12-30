package cards

import (
	"math"

	"mtg-engine/model"
)

// What Mass Polymorph and Synthetic Destiny both say: "Exile all creatures you control", then "reveal cards from the top of your library until you reveal that many
// creature cards, put all creature cards revealed this way onto the battlefield, then shuffle the rest of the revealed cards into your library".

// exileYourCreatures exiles the creatures you control and returns how many were exiled, which "that many" reads.
func exileYourCreatures(ctx model.Ctx) int {
	exiled := 0
	for _, left := range ctx.Exile(ctx.Permanents(creatureYouControl())...) {
		if left.To == model.ZoneExile {
			exiled++
		}
	}
	return exiled
}

// putThatManyCreatureCardsOntoTheBattlefield reveals until n creature cards are revealed, or the whole library, puts them onto the battlefield at once, then shuffles.
// The other revealed cards never left the library, so shuffling it shuffles them in; it is shuffled even if none was revealed (701.24d).
// TODO(#113): show the cards revealed, once a player sees only what they may.
func putThatManyCreatureCardsOntoTheBattlefield(ctx model.Ctx, n int) {
	var creatures []model.ObjectID
	for _, id := range ctx.LookAtTop(ctx.You(), math.MaxInt) {
		if len(creatures) == n {
			break
		}
		if ctx.Object(id).Types.Has(model.CardTypeCreature) {
			creatures = append(creatures, id)
		}
	}
	ctx.PutOntoBattlefield(model.Entering{}, creatures...)
	ctx.Shuffle(ctx.You())
}
