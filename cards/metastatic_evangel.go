package cards

import "mtg-engine/model"

func metastaticEvangel() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Metastatic Evangel", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, human, "Cleric"), Power: 3, Toughness: 1,
		Triggered: []model.TriggeredAbility{model.NewTriggeredAbility(evangelProliferates{})},
	})
}

// Whenever another nontoken creature you control enters, proliferate.
type evangelProliferates struct {
	model.Enters[another[nontoken[creatureYouControl]]]
	proliferates[model.EnteredZone]
}
