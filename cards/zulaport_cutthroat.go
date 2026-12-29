package cards

import "mtg-engine/model"

func zulaportCutthroat() *model.OracleCard {
	return model.Permanent(face("Zulaport Cutthroat", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(creatureYouControl())), model.Do(drainEachOpponent)).Paragraph(1),
		},
	}))
}
