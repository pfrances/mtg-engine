package cards

import "mtg-engine/model"

// livingWeapon is "Living weapon" (702.92a).
func livingWeapon() model.TriggeredAbility {
	return model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
		germs := ctx.CreateTokens(phyrexianGermToken(), 1) // more than one if a replacement effect has them created (614.16)
		if germ, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionAttach}, germs); ok {
			ctx.Attach(ctx.Source(), germ)
		}
	}))
}

func phyrexianGermToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Phyrexian Germ Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Germ"),
		ColorIndicator: model.NewColors(black),
	})
}
