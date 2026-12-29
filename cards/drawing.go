package cards

import "mtg-engine/model"

// drawACard is "draw a card".
func drawACard(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }
