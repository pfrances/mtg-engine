package cards

import "mtg-engine/model"

// Whenever a creature you control deals combat damage to a player, choose one —
// • Goad target creature that player controls.
// • Exile the top card of that player's library. Until end of turn, you may cast that card and you may spend mana as though it were mana of any color to cast that spell.
//
// TODO: let the card exiled be cast, which the engine can't.
func grenzoHavocRaiser() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Grenzo, Havoc Raiser", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 2}},
		Oracle:     "Whenever a creature you control deals combat damage to a player, choose one —\n• Goad target creature that player controls.\n• Exile the top card of that player's library. Until end of turn, you may cast that card and you may spend mana as though it were mana of any color to cast that spell.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Goblin", "Rogue"), Power: 2, Toughness: 2,
		Triggered: []model.TriggeredAbility{
			model.WheneverThat(model.DealCombatDamage(model.A(creatureYouControl()), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
				damage, _ := dealt.First()
				player, _ := damage.To.Player()
				return model.ChooseOne(
					model.NewMode("Goad target creature that player controls.",
						model.On(model.TargetPermanent(controlledBy(player, creature())), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Goad(targets...) })),
					model.NewMode("Exile the top card of that player's library. Until end of turn, you may cast that card and you may spend mana as though it were mana of any color to cast that spell.",
						model.Do(func(ctx model.Ctx) { ctx.ExileTop(1, player) })),
				)
			}).Paragraph(1),
		},
	})
}
