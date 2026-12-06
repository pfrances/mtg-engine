package cards

import "mtg-engine/model"

// When this creature enters, create a Lander token. (It's an artifact with "{2}, {T}, Sacrifice this token: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.").
func galacticWayfarer() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Galactic Wayfarer", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 2},
		Oracle: "When this creature enters, create a Lander token. (It's an artifact with \"{2}, {T}, Sacrifice this token: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.\")",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Scout"), Power: 3, Toughness: 3,
		Triggered: []model.TriggeredAbility{model.Whenever(model.Enters(model.This()), model.Do(createLander)).Paragraph(1)},
	})
}
