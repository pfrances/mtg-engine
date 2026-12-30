package cards

import "mtg-engine/model"

func welcomingVampire() *model.OracleCard {
	small := where(another(creature()), func(_ model.View, o model.Object) bool { return o.Power <= 2 })
	return creatureCard(face("Welcoming Vampire", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.OneOrMore(small).ControlledBy(model.You())), model.Do(drawACard)).TriggersOnceEachTurn().Paragraph(2),
		},
	}))
}
