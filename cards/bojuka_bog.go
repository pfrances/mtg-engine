package cards

import "mtg-engine/model"

func bojukaBog() *model.OracleCard {
	return model.Permanent(face("Bojuka Bog", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.Whenever(model.Enters(model.This()), exileTargetPlayersGraveyard()).Paragraph(2),
			model.AddsMana(one(black)),
		},
	}))
}
