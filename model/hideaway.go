package model

import "slices"

// Hideaway returns "hideaway N" (702.75a): "When this permanent enters, look at the top N cards of your library. Exile one of them face down
// and put the rest on the bottom of your library in a random order." The permanent's other ability refers to "the exiled card" (607.2a).
func Hideaway(n int) TriggeredAbility {
	return keywordTrigger(KeywordHideaway, Whenever(Enters(This()), Do(func(ctx Ctx) {
		looked := ctx.LookAtTop(ctx.You(), n)
		chosen, ok := ctx.Choose(ctx.You(), Purpose{Action: ActionExile}, looked)
		if !ok {
			return
		}
		exiled := Became(ctx.ExileFaceDown(chosen))
		ctx.Link(exiled...)
		ctx.LetControllerLook(exiled...)
		rest := slices.DeleteFunc(looked, func(id ObjectID) bool { return id == chosen })
		ctx.PutIntoLibrary(LibraryPlacement{At: LibraryPositionBottom, RandomOrder: true}, rest...)
	})))
}
