package cards

import "mtg-engine/model"

// When this creature enters, create a 1/1 white Human Soldier creature token.
// Warp {1}{W}
//
// TODO: the token, which the engine can't create yet (701.7).
func knightLuminary() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Knight Luminary", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 3},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Knight"), Power: 3, Toughness: 2,
		Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1}})}},
	})
}
