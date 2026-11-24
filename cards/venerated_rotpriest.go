package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// Toxic 1.
// Whenever a creature you control becomes the target of a spell, target opponent gets a poison counter.
func veneratedRotpriest() *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name: "Venerated Rotpriest", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, druid), Toxic: 1, Power: 1, Toughness: 2,
		Triggered: []engine.TriggeredAbility{
			engine.Whenever(trigger.BecomesTargetOfASpell(creatureYouControl()), func(ctx engine.Ctx) {
				ctx.GetCounters(model.CounterKindPoison, 1, ctx.Target(0).Player)
			}).Targeting(engine.TargetSpec{Kind: model.TargetKindPlayer, Filter: engine.ObjectFilter{Controller: engine.ControllerOpponent}}),
		},
	})
}
