package cards

import "mtg-engine/model"

// becomeMonarch is "you become the monarch" (726.1).
func becomeMonarch(ctx model.Ctx) { ctx.BecomeMonarch(ctx.You()) }

// youControlYourCommander is "you control your commander".
func youControlYourCommander(v model.View) bool {
	return len(v.Permanents(youControl(youOwn(commander())))) > 0
}
