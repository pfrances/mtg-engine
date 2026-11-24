package cards

import "mtg-engine/model"

// Haste (This creature can attack and {T} as soon as it comes under your control.)
// Other Goblin creatures you control get +1/+1 and have haste.
func goblinChieftain() *model.OracleCard {
	goblins := creatureYouControl()
	goblins.Subtypes = model.ListOf(goblin)
	return model.Permanent(model.CopiableValues{
		Name: "Goblin Chieftain", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 2}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(goblin), Power: 2, Toughness: 2,
		Abilities: model.AbilitiesOf(
			model.KeywordHaste,
			model.Continuously(another(goblins), model.Gets(1, 1), model.Has(model.KeywordHaste)),
		),
	})
}
