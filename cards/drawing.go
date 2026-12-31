package cards

import "mtg-engine/model"

// drawACard is "draw a card".
func drawACard(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }

// mayDrawACard is "you may draw a card".
func mayDrawACard(ctx model.Ctx) {
	if ctx.May(ctx.You(), model.Purpose{Action: model.ActionDraw}) {
		drawACard(ctx)
	}
}

// youDrawAndLose is "you draw [n] cards and lose [n] life".
func youDrawAndLose(ctx model.Ctx, n int) {
	ctx.Draw(n, ctx.You())
	ctx.LoseLife(n, ctx.You())
}
