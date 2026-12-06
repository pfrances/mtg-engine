package cards

import "mtg-engine/model"

// Whenever one or more creatures an opponent controls deal combat damage to you, that opponent gets a poison counter.
// Whenever a player attacks, if one or more players being attacked are poisoned, the attacking player draws a card.
func nornsDecree() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Norn's Decree", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Oracle: "Whenever one or more creatures an opponent controls deal combat damage to you, that opponent gets a poison counter.\nWhenever a player attacks, if one or more players being attacked are poisoned, the attacking player draws a card.",
		Types:  model.NewTypeSet(model.CardTypeEnchantment),
		Triggered: []model.TriggeredAbility{
			model.WheneverThat(
				model.DealCombatDamage(model.OneOrMore(creature()).ControlledBy(model.AnOpponent()), model.You()),
				model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
					if d, ok := dealt.First(); ok {
						ctx.GetCounters(model.CounterKindPoison, 1, d.Controller) // "that opponent", as the ability triggered
					}
				}),
			).Paragraph(1),
			model.WheneverThat(
				model.PlayerAttacks(model.APlayer()).If(func(v model.View, attacks model.List[model.AttackerDeclared]) bool {
					for a := range attacks.All {
						if p, ok := a.Attacked.Player(); ok && v.PoisonCounters(p) > 0 {
							return true
						}
					}
					return false
				}),
				model.DoThat(func(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
					a, _ := attacks.First()
					ctx.Draw(1, a.Player)
				})).Paragraph(2),
		},
	})
}
