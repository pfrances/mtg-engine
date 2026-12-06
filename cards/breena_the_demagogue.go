package cards

import (
	"slices"

	"mtg-engine/model"
)

// Flying.
// Whenever a player attacks one of your opponents, if that opponent has more life than another of your opponents,
// that attacking player draws a card and you put two +1/+1 counters on a creature you control.
func breenaTheDemagogue() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Breena, the Demagogue", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlack: 1}, Generic: 1},
		Oracle:     "Flying\nWhenever a player attacks one of your opponents, if that opponent has more life than another of your opponents, that attacking player draws a card and you put two +1/+1 counters on a creature you control.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Bird", "Warlock"),
		Keywords: model.NewKeywordSet(model.KeywordFlying), Power: 1, Toughness: 3,
		Triggered: []model.TriggeredAbility{
			model.WheneverThat(
				model.APlayer().AttackPlayer(model.AnOpponent()).If(func(v model.View, a model.PlayerAttacked) bool {
					return slices.ContainsFunc(v.Opponents(), func(another model.PlayerID) bool { return v.Life(a.Attacked) > v.Life(another) })
				}),
				model.DoThat(func(ctx model.Ctx, a model.PlayerAttacked) {
					ctx.Draw(1, a.Attacking)
					if creature, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}, ctx.Permanents(creatureYouControl())); ok {
						ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, creature)
					}
				})).Paragraph(2),
		},
	})
}
