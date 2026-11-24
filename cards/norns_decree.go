package cards

import (
	"slices"

	"mtg-engine/model"
)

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
			model.WheneverThat(
				model.APlayerAttacks().If(func(v model.View, _ model.PlayerID) bool {
					return slices.ContainsFunc(v.AttackingCreatures(), func(c model.AttackingCreature) bool {
						p, ok := c.Attacked.Player()
						return ok && v.PoisonCounters(p) > 0
					})
				}),
				func(ctx model.Ctx, attacking model.PlayerID) { ctx.Draw(1, attacking) },
			),
		},
	})
}
