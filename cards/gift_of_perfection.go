package cards

import (
	"math"
	"slices"

	"mtg-engine/model"
)

func giftOfPerfection() *model.OracleCard {
	return model.Sorcery(face("Gift of Perfection", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(assimilateOneOfTheCreaturesEachOpponentReveals)}},
	}))
}

// assimilateOneOfTheCreaturesEachOpponentReveals has each opponent reveal down to their first creature card, assimilates one of those, and puts the rest of
// what each revealed on the bottom of their library.
func assimilateOneOfTheCreaturesEachOpponentReveals(ctx model.Ctx) {
	var creatures []model.ObjectID
	var revealed [][]model.ObjectID
	for _, p := range ctx.Opponents() {
		cards := ctx.LookAtTop(p, math.MaxInt)
		if i := slices.IndexFunc(cards, func(id model.ObjectID) bool { return ctx.Object(id).Types.Has(model.CardTypeCreature) }); i >= 0 {
			creatures = append(creatures, cards[i])
			cards = cards[:i+1]
		}
		revealed = append(revealed, cards)
	}
	chosen := ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, 1, 1, creatures)
	for _, id := range chosen {
		assimilate(ctx, id)
	}
	for _, cards := range revealed {
		ctx.PutIntoLibrary(onTheBottomInARandomOrder(), slices.DeleteFunc(cards, func(id model.ObjectID) bool { return slices.Contains(chosen, id) })...)
	}
}
