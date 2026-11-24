package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// Whenever one or more creatures an opponent controls deal combat damage to you, that player gets a poison counter.
// Whenever a player attacks, if one or more players being attacked are poisoned, the attacking player draws a card.
func nornsDecree() *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name: "Norn's Decree", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Types: model.NewTypeSet(model.CardTypeEnchantment),
		Triggered: []engine.TriggeredAbility{
			engine.WheneverThat(
				engine.OncePer(func(v engine.View, e model.DamageDealt) (opponent model.PlayerID, ok bool) {
					source := v.Object(e.Source)
					return source.Controller, e.Combat && e.To.Is(v.You()) && anOpponentControls(creature()).Matches(v, source)
				}).Described("whenever one or more creatures an opponent controls deal combat damage to you"),
				func(ctx engine.Ctx, opponent model.PlayerID) { ctx.GetCounters(model.CounterKindPoison, 1, opponent) },
			),
			// TODO(#42): ask the view who is being attacked (508.6), once it has the state of combat: this asks whom the attack was declared on.
			engine.WheneverThat(
				trigger.APlayerAttacks().If(func(v engine.View, attack engine.Group[model.PlayerID, model.Recipient]) bool {
					for attacked := range attack.Members.All {
						if p, ok := attacked.Player(); ok && v.PoisonCounters(p) > 0 {
							return true
						}
					}
					return false
				}),
				func(ctx engine.Ctx, attack engine.Group[model.PlayerID, model.Recipient]) { ctx.Draw(1, attack.Key) },
			),
		},
	})
}
