package cards

import "mtg-engine/model"

// becomeMonarch is "you become the monarch" (726.1).
func becomeMonarch(ctx model.Ctx) { ctx.BecomeMonarch(ctx.You()) }

// youControlYourCommander is "you control your commander".
func youControlYourCommander(v model.View) bool {
	return len(v.Permanents(youControl(youOwn(commander())))) > 0
}

// youreTheMonarch is "you're the monarch".
func youreTheMonarch(v model.View) bool {
	p, ok := v.Monarch()
	return ok && p == v.You()
}

// thereIsNoMonarch is "if there is no monarch".
func thereIsNoMonarch(v model.View) bool {
	_, ok := v.Monarch()
	return !ok
}
