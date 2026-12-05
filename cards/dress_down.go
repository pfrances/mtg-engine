package cards

import "mtg-engine/model"

// Flash
// When this enchantment enters, draw a card.
// Creatures lose all abilities.
// At the beginning of the end step, sacrifice this enchantment.
func dressDown() *model.OracleCard {
	endStep := model.Each(func(_ model.View, e model.StepBegan) bool { return e.Step == model.StepEnd }).Described("at the beginning of the end step")
	return model.Permanent(model.CopiableValues{
		Name: "Dress Down", ManaCost: mana(1, model.ColorBlue), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Keywords: model.NewKeywordSet(model.KeywordFlash),
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.Enters(this()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })),
			model.Whenever(endStep, model.Do(func(ctx model.Ctx) { ctx.SacrificeChosen(1, this(), ctx.You()) })),
		},
		Statics: model.Statics{Abilities: []model.AbilityEffect{{
			LoseAll: true,
			Objects: func(_ model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Types.Has(model.CardTypeCreature)
			},
		}}},
	})
}
