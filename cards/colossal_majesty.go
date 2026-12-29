package cards

import "mtg-engine/model"

func colossalMajesty() *model.OracleCard {
	powerful := model.BeginningOf(model.You(), model.StepUpkeep).If(func(v model.View, _ model.StepBegan) bool { return youControlACreatureWithPower(v, 4) })
	return model.Permanent(face("Colossal Majesty", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(powerful, model.Do(drawACard)).Paragraph(1)},
	}))
}
