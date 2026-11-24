package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// Whenever another nontoken creature you control enters, proliferate.
func metastaticEvangel() *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name: "Metastatic Evangel", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, human, "Cleric"), Power: 3, Toughness: 1,
		Triggered: []engine.TriggeredAbility{
			engine.Whenever(trigger.Enters(another(nontoken(creatureYouControl()))), engine.Ctx.Proliferate),
		},
	})
}
