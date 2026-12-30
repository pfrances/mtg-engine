package cards

import "mtg-engine/model"

func whirlwindOfThought() *model.OracleCard {
	return model.Permanent(face("Whirlwind of Thought", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(model.Cast(model.You(), model.A(noncreature())), model.Do(drawACard)).Paragraph(1)},
	}))
}
