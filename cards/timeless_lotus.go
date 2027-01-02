package cards

import "mtg-engine/model"

func timelessLotus() *model.OracleCard {
	return model.Permanent(face("Timeless Lotus", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(model.Mana{model.ColorWhite: 1, model.ColorBlue: 1, model.ColorBlack: 1, model.ColorRed: 1, model.ColorGreen: 1}),
		},
	}))
}
