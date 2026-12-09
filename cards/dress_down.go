package cards

import "mtg-engine/model"

// Flash
// When this enchantment enters, draw a card.
// Creatures lose all abilities.
// At the beginning of the end step, sacrifice this enchantment.
func dressDown() *model.OracleCard {
	return model.Permanent(face("Dress Down", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
				Mods:    []model.Mod{model.LoseAll{}},
			}},
			model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) { ctx.SacrificeChosen(1, this(), ctx.You()) })).Paragraph(4),
		},
	}))
}
