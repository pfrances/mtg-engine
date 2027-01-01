package cards

import "mtg-engine/model"

// createLander is "create a Lander token".
func createLander(ctx model.Ctx) { ctx.CreateTokens(model.LanderToken(), 1) }
