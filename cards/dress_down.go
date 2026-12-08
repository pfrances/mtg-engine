package cards

import "mtg-engine/model"

// Flash
// When this enchantment enters, draw a card.
// Creatures lose all abilities.
// At the beginning of the end step, sacrifice this enchantment.
func dressDown() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Dress Down", ManaCost: mana(1, model.ColorBlue), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "Flash\nWhen this enchantment enters, draw a card.\nCreatures lose all abilities.\nAt the beginning of the end step, sacrifice this enchantment.",
		Keywords: model.NewKeywordSet(model.KeywordFlash),
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
			model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) { ctx.SacrificeChosen(1, this(), ctx.You()) })).Paragraph(4),
		},
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(_ model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Types.Has(model.CardTypeCreature)
			},
			Mods: []model.Mod{model.LoseAll{}},
		}}},
	})
}
