package cards

import "mtg-engine/model"

// createsAndAttaches is "When this Equipment enters, create a [token], then attach this Equipment to it.".
func createsAndAttaches(token func() *model.OracleCard) model.TriggeredAbility {
	return model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
		tokens := ctx.CreateTokens(token(), 1) // more than one if a replacement effect has them created (614.16)
		if t, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionAttach}, tokens); ok {
			ctx.Attach(ctx.Source(), t)
		}
	}))
}
