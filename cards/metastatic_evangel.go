package cards

import "mtg-engine/model"

// Whenever another nontoken creature you control enters, proliferate.
func metastaticEvangel() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Metastatic Evangel", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1},
		Oracle: "Whenever another nontoken creature you control enters, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, human, "Cleric"), Power: 3, Toughness: 1,
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.Enters(model.A(another(nontoken(creatureYouControl())))), model.Do(model.Ctx.Proliferate)).Paragraph(1),
		},
	})
}
