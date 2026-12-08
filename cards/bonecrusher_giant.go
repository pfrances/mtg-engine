package cards

import "mtg-engine/model"

// Bonecrusher Giant: Whenever this creature becomes the target of a spell, this creature deals 2 damage to that spell's controller.
// Stomp (Instant — Adventure): Damage can't be prevented this turn. Stomp deals 2 damage to any target.
// TODO: the engine prevents no damage yet, so "Damage can't be prevented this turn" does nothing.
func bonecrusherGiant() *model.OracleCard {
	giant := model.Permanent(model.CopiableValues{
		Name: "Bonecrusher Giant", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}, Generic: 2},
		Oracle: "Whenever this creature becomes the target of a spell, this creature deals 2 damage to that spell's controller.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Giant"), Power: 4, Toughness: 3,
		Abilities: []model.Ability{
			model.WheneverThat(model.BecomesTheTargetOf(model.This(), model.A(model.ObjectFilter{})), model.DoThat(func(ctx model.Ctx, targeted model.List[model.BecameTarget]) {
				e, _ := targeted.First()
				ctx.Damage(ctx.Source(), 2, model.RecipientPlayer(ctx.Object(e.Of).Controller))
			})).Paragraph(1),
		},
	})
	stomp := model.Instant(model.CopiableValues{
		Name: "Stomp", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}, Generic: 1}, Subtypes: model.ListOf(model.SubtypeAdventure),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 2, targets...) })},
		},
	})
	return model.Adventurer(giant, stomp)
}
