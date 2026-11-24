package cards

import "mtg-engine/model"

// Whenever one or more creatures an opponent controls deal combat damage to you, that player gets a poison counter.
// Whenever a player attacks, if one or more players being attacked are poisoned, the attacking player draws a card.
func nornsDecree() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Norn's Decree", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Types: model.NewTypeSet(model.CardTypeEnchantment),
		Triggered: []model.TriggeredAbility{
			model.Whenever(oncePer(func(v model.View, e model.DamageDealt) (opponent model.PlayerID, ok bool) {
				source := v.Object(e.Source)
				return source.Controller, e.Combat && e.ToPlayer() && e.Player == v.You() && source.Types.Has(model.CardTypeCreature) && source.Controller != v.You()
			}), func(ctx model.Ctx, opponent model.PlayerID) {
				ctx.GetCounters(opponent, model.CounterKindPoison, 1)
			}),
			model.Whenever(aPlayerAttacks(), func(ctx model.Ctx, a attack) {
				ctx.Draw(a.player, 1)
			}).If(func(v model.View, a attack) bool {
				for p := range a.attacked.All() {
					if v.PoisonCounters(p) > 0 {
						return true
					}
				}
				return false
			}),
		},
	})
}
