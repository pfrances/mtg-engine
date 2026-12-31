package cards

import (
	"slices"

	"mtg-engine/model"
)

// revealFromTheTop is "look at the top n cards of your library. You may reveal a [f] card from among them and put it into your hand. Put the rest [where rest says].".
func revealFromTheTop(ctx model.Ctx, n int, f model.ObjectFilter, rest model.LibraryPlacement) {
	top := ctx.LookAtTop(ctx.You(), n)
	matching := slices.DeleteFunc(slices.Clone(top), func(id model.ObjectID) bool { return !f.Matches(ctx, ctx.Object(id)) })
	if chosen, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutIntoHand}, matching); ok {
		ctx.Reveal(chosen)
		ctx.PutIntoHand(chosen)
		top = slices.DeleteFunc(top, func(id model.ObjectID) bool { return id == chosen })
	}
	ctx.PutIntoLibrary(rest, top...)
}
