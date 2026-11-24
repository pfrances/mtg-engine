package cards

import "mtg-engine/model"

// Whenever one or more creatures an opponent controls deal combat damage to you, that player gets a poison counter.
// Whenever a player attacks, if one or more players being attacked are poisoned, the attacking player draws a card.
func nornsDecree() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Norn's Decree", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Types: model.NewTypeSet(model.CardTypeEnchantment),
		Triggered: []model.TriggeredAbility{
			model.WheneverThat(
				model.OncePer(func(v model.View, e model.DamageDealt) (opponent model.PlayerID, ok bool) {
					source := v.Object(e.Source)
					return source.Controller, e.Combat && e.To.Is(v.You()) && anOpponentControls(creature()).Matches(v, source)
				}).Described("whenever one or more creatures an opponent controls deal combat damage to you"),
				func(ctx model.Ctx, opponent model.PlayerID) { ctx.GetCounters(model.CounterKindPoison, 1, opponent) },
			),
			// TODO(#42): ask the view who is being attacked (508.6), once it has the state of combat: this asks whom the attack was declared on.
			model.WheneverThat(
				model.APlayerAttacks().If(func(v model.View, attack model.Group[model.PlayerID, model.Recipient]) bool {
					for attacked := range attack.Members.All {
						if p, ok := attacked.Player(); ok && v.PoisonCounters(p) > 0 {
							return true
						}
					}
					return false
				}),
				func(ctx model.Ctx, attack model.Group[model.PlayerID, model.Recipient]) { ctx.Draw(1, attack.Key) },
			),
		},
	})
}
