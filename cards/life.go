package cards

import "mtg-engine/model"

// youGainLife is "you gain [n] life".
func youGainLife(n int) model.Effect {
	return model.Do(func(ctx model.Ctx) { ctx.GainLife(n, ctx.You()) })
}
