package cards

import "mtg-engine/model"

func samKirkXenoanthropologist() *model.OracleCard {
	return creatureCard(face("Sam Kirk, Xenoanthropologist", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.AnOpponent(), model.A(creature())), model.Do(investigate)).Paragraph(1),
		},
	}))
}
