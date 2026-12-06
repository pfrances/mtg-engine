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
				model.OneOrMore(anOpponentControls(creature())).DealCombatDamageTo(model.You()),
				model.DoThat(func(ctx model.Ctx, dealt model.List[model.PlayerDamaged]) {
					// "That opponent" controls them all: only the active player's creatures attack, and one that changes control leaves combat (506.4).
					for d := range dealt.All {
						ctx.GetCounters(model.CounterKindPoison, 1, ctx.Object(d.Source).Controller)
						return
					}
				}),
			).Paragraph(1),
			model.WheneverThat(
				model.APlayer().Attack().If(func(v model.View, attack model.Group[model.PlayerID, model.Recipient]) bool {
					for attacked := range attack.Members.All {
						if p, ok := attacked.Player(); ok && v.PoisonCounters(p) > 0 {
							return true
						}
					}
					return false
				}),
				model.DoThat(func(ctx model.Ctx, attack model.Group[model.PlayerID, model.Recipient]) { ctx.Draw(1, attack.Key) })).Paragraph(2),
		},
	})
}
