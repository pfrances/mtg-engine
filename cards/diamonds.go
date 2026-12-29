package cards

import "mtg-engine/model"

// diamond is an artifact that enters tapped and has "{T}: Add [its color].".
func diamond(name string, color model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(color)),
		},
	}))
}
