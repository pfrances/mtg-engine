package cards

import "mtg-engine/model"

// Bonecrusher Giant: Whenever this creature becomes the target of a spell, this creature deals 2 damage to that spell's controller.
// Stomp (Instant — Adventure): Damage can't be prevented this turn. Stomp deals 2 damage to any target.
// TODO: the engine prevents no damage yet, so "Damage can't be prevented this turn" does nothing.
func bonecrusherGiant() *model.OracleCard {
	giant := model.Permanent(model.CopiableValues{
		Name: "Bonecrusher Giant", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}, Generic: 2},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Giant"), Power: 4, Toughness: 3,
		Triggered: []model.TriggeredAbility{
			model.WheneverThat(model.BecomesTargetOfASpell(this()), model.DoThat(func(ctx model.Ctx, e model.BecameTarget) {
				ctx.Damage(ctx.Source(), 2, model.RecipientPlayer(ctx.Object(e.Of).Controller))
			})),
		},
	})
	stomp := model.Instant(model.CopiableValues{
		Name: "Stomp", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}, Generic: 1}, Subtypes: model.ListOf(model.SubtypeAdventure),
	}, model.On(anyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 2, targets...) }))
	return model.Adventurer(giant, stomp)
}

// anyTarget is "any target": a creature, a player, a planeswalker or a battle (115.4).
func anyTarget() model.Targets[model.Recipient] {
	return model.PlayerOr(model.TargetAPlayer(nil),
		model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker, model.CardTypeBattle)}))
}
