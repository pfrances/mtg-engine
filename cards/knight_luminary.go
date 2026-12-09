package cards

import "mtg-engine/model"

// When this creature enters, create a 1/1 white Human Soldier creature token.
// Warp {1}{W}.
func knightLuminary() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Knight Luminary", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1}})}},
	})), "the 1/1 white Human Soldier token its enters ability creates")
}
