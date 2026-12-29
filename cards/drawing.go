package cards

import "mtg-engine/model"

// drawACard is "draw a card".
func drawACard(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }

// youDrawAndLose is "you draw [n] cards and lose [n] life".
func youDrawAndLose(ctx model.Ctx, n int) {
	ctx.Draw(n, ctx.You())
	ctx.LoseLife(n, ctx.You())
}
