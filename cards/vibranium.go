package cards

import "mtg-engine/model"

// createTappedVibranium is "create a tapped Vibranium token".
func createTappedVibranium(ctx model.Ctx) {
	ctx.CreateTokensAs(model.Entering{Tapped: true}, model.VibraniumToken(), 1)
}
