package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// Deathtouch. Whenever a creature you control with deathtouch deals combat damage to a player, that player gets two poison counters.
func fynnTheFangbearer() *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name: "Fynn, the Fangbearer", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Warrior"),
		Keywords: model.NewKeywordSet(model.KeywordDeathtouch), Power: 1, Toughness: 3,
		Triggered: []engine.TriggeredAbility{
			engine.WheneverThat(trigger.DealsCombatDamageToAPlayer(withDeathtouch(creatureYouControl())), func(ctx engine.Ctx, d trigger.PlayerDamaged) {
				ctx.GetCounters(model.CounterKindPoison, 2, d.Player)
			}),
		},
	})
}
