package cards

import "mtg-engine/model"

func reyaDawnbringer() *model.OracleCard {
	return creatureCard(face("Reya Dawnbringer", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), mayPutOntoTheBattlefield(creatureCardInYourGraveyard())).Paragraph(2),
		},
	}))
}
