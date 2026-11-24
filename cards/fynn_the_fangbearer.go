package cards

import "mtg-engine/model"

// Deathtouch. Whenever a creature you control with deathtouch deals combat damage to a player, that player gets two poison counters.
func fynnTheFangbearer() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Fynn, the Fangbearer", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Warrior"),
		Keywords: model.NewKeywordSet(model.KeywordDeathtouch), Power: 1, Toughness: 3,
		Triggered: []model.TriggeredAbility{
			model.Whenever(each(func(v model.View, e model.DamageDealt) bool {
				source := v.Object(e.Source)
				return e.Combat && e.ToPlayer() && source.Types.Has(model.CardTypeCreature) && source.Controller == v.You() && source.Keywords.Has(model.KeywordDeathtouch)
			}), func(ctx model.Ctx, e model.DamageDealt) {
				ctx.GetCounters(e.Player, model.CounterKindPoison, 2)
			}),
		},
	})
}
