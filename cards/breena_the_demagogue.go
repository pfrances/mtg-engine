package cards

import (
	"slices"

	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// Flying.
// Whenever a player attacks one of your opponents, if that opponent has more life than another of your opponents,
// that attacking player draws a card and you put two +1/+1 counters on a creature you control.
func breenaTheDemagogue() *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name: "Breena, the Demagogue", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlack: 1}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Bird", "Warlock"),
		Keywords: model.NewKeywordSet(model.KeywordFlying), Power: 1, Toughness: 3,
		Triggered: []engine.TriggeredAbility{
			engine.WheneverThat(
				trigger.APlayerAttacksOneOfYourOpponents().If(func(v engine.View, a trigger.PlayerAttacked) bool {
					return slices.ContainsFunc(v.Opponents(), func(another model.PlayerID) bool { return v.Life(a.Attacked) > v.Life(another) })
				}),
				func(ctx engine.Ctx, a trigger.PlayerAttacked) {
					ctx.Draw(1, a.Attacking)
					if creature, ok := ctx.Choose(ctx.You(), ctx.Permanents(creatureYouControl())); ok {
						ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, creature)
					}
				},
			),
		},
	})
}
