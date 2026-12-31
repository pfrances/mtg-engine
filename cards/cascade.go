package cards

import "mtg-engine/model"

// exileFromTopUntil has player p exile cards from the top of their library, one at a time, until they exile one that is sought,
// and returns all the cards exiled, in order, and the last one if it is that card (0 if the library ran out first).
func exileFromTopUntil(ctx model.Ctx, p model.PlayerID, sought func(model.Object) bool) (exiled []model.ObjectID, found model.ObjectID) {
	for {
		top := model.Became(ctx.ExileTop(1, p))
		if len(top) == 0 {
			return exiled, 0
		}
		exiled = append(exiled, top[0])
		if sought(ctx.Object(top[0])) {
			return exiled, top[0]
		}
	}
}

// exileUntilNonland is [exileFromTopUntil] for your library and a nonland card whose mana value is among the values.
func exileUntilNonland(ctx model.Ctx, values model.Numbers) (exiled []model.ObjectID, found model.ObjectID) {
	return exileFromTopUntil(ctx, ctx.You(), func(o model.Object) bool { return !o.Types.Has(model.CardTypeLand) && values.Has(o.ManaValue()) })
}

// cascade is the triggered ability of cascade (702.85a):
// "When you cast this spell, exile cards from the top of your library until you exile a nonland card whose mana value is less than this spell's mana value.
// You may cast that card without paying its mana cost if the resulting spell's mana value is less than this spell's mana value.
// Then put all cards exiled this way that weren't cast on the bottom of your library in a random order.".
func cascade() model.TriggeredAbility {
	return model.Whenever(model.Cast(model.You(), model.This()), model.Do(func(ctx model.Ctx) {
		less := model.AtMost(ctx.Object(ctx.Source()).ManaValue() - 1)
		exiled, found := exileUntilNonland(ctx, less)
		cast := found != 0 && ctx.MayCastWithoutPaying(found, less)
		if cast {
			exiled = exiled[:len(exiled)-1]
		}
		ctx.PutIntoLibrary(onTheBottomInARandomOrder(), exiled...)
	}))
}

// discover is the keyword action discover N (701.57a):
// "Exile cards from the top of your library until you exile a nonland card with mana value N or less. You may cast that card without paying its mana cost
// if the resulting spell's mana value is less than or equal to N. If you don't cast it, put that card into your hand.
// Put the remaining exiled cards on the bottom of your library in a random order.".
// It returns the mana value of the discovered card (701.57c), and whether there is one.
func discover(ctx model.Ctx, n int) (value int, ok bool) {
	values := model.AtMost(n)
	exiled, found := exileUntilNonland(ctx, values)
	if found != 0 {
		exiled = exiled[:len(exiled)-1]
		value, ok = ctx.Object(found).ManaValue(), true
		if !ctx.MayCastWithoutPaying(found, values) {
			ctx.ReturnToHand(found)
		}
	}
	ctx.PutIntoLibrary(onTheBottomInARandomOrder(), exiled...)
	return value, ok
}

// onTheBottomInARandomOrder is "put [the cards] on the bottom of your library in a random order" (401.4).
func onTheBottomInARandomOrder() model.LibraryPlacement {
	return model.LibraryPlacement{At: model.LibraryPositionBottom, RandomOrder: true}
}
