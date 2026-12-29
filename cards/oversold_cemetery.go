package cards

import "mtg-engine/model"

func oversoldCemetery() *model.OracleCard {
	fourCreatureCards := func(v model.View, _ model.StepBegan) bool { return len(v.Graveyard(v.You(), creature())) >= 4 }
	return model.Permanent(face("Oversold Cemetery", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep).If(fourCreatureCards), mayReturnACreatureCardFromYourGraveyard()).Paragraph(1),
		},
	}))
}
