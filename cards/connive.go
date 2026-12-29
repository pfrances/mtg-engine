package cards

import "mtg-engine/model"

// thisConnives is "[this] connives" (701.50a).
func thisConnives(ctx model.Ctx) { ctx.Connive(1, ctx.Source()) }
