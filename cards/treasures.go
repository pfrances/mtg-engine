package cards

import "mtg-engine/model"

// createTwoTreasures is "create two Treasure tokens".
func createTwoTreasures(ctx model.Ctx) { ctx.CreateTokens(model.TreasureToken(), 2) }
