package cards

import "mtg-engine/model"

func nornsDecree() *model.OracleCard {
	return model.Permanent(face("Norn's Decree", model.CopiableValues{
		Abilities: []model.Ability{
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
	}))
}
