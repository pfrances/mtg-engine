package cards

import (
	"slices"
	"strings"

	"mtg-engine/model"
)

func factOrFiction() *model.OracleCard {
	return model.Instant(face("Fact or Fiction", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(separateTheTopFiveIntoPiles)}},
	}))
}

// separateTheTopFiveIntoPiles is "Reveal the top five cards of your library. An opponent separates those cards into two piles. Put one pile into your hand and the other
// into your graveyard.". You choose which opponent (608.2d).
// TODO(#113): show the cards revealed, once a player sees only what they may.
func separateTheTopFiveIntoPiles(ctx model.Ctx) {
	top := ctx.LookAtTop(ctx.You(), 5)
	opponent, ok := ctx.ChoosePlayer(ctx.You(), model.Purpose{}, ctx.Opponents())
	if !ok {
		return
	}
	first := ctx.ChooseSome(opponent, model.Purpose{}, 0, len(top), top)
	second := slices.DeleteFunc(slices.Clone(top), func(id model.ObjectID) bool { return slices.Contains(first, id) })
	taken, other := first, second
	if ctx.ChooseOption(ctx.You(), model.Purpose{}, pileOf(ctx, first), pileOf(ctx, second)) == 1 {
		taken, other = second, first
	}
	ctx.PutIntoHand(taken...)
	ctx.PutIntoGraveyard(other...)
}

// pileOf names the cards of a pile, by which a player tells it from the other.
func pileOf(ctx model.Ctx, ids []model.ObjectID) string {
	if len(ids) == 0 {
		return "no card"
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = ctx.Object(id).Name
	}
	return strings.Join(names, ", ")
}
