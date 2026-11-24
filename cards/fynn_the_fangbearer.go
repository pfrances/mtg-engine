package cards

import "mtg-engine/model"

// Deathtouch. Whenever a creature you control with deathtouch deals combat damage to a player, that player gets two poison counters.
func fynnTheFangbearer() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Fynn, the Fangbearer", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Warrior"),
		Keywords: model.NewKeywordSet(model.KeywordDeathtouch), Power: 1, Toughness: 3,
		Triggered: []model.TriggeredAbility{
			model.Whenever(each(func(v model.View, e model.DamageDealt) bool {
				source := v.Object(e.Source)
				return e.Combat && isPlayer(e.To) && source.Is(model.CardTypeCreature) && source.Controller == v.You() && source.Keywords.Has(model.KeywordDeathtouch)
			}), func(ctx model.Ctx, e model.DamageDealt) {
				if p, ok := e.To.Player(); ok {
					ctx.GetCounters(model.CounterKindPoison, 2, p)
				}
			}),
		},
	})
}
