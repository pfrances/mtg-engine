package cards

import "mtg-engine/model"

func ayaraFirstOfLocthwain() *model.OracleCard {
	return creatureCard(face("Ayara, First of Locthwain", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(thisOr(youControl(blackCreature())))), model.Do(drainEachOpponent)).Paragraph(1),
			model.ActivatedAbility{
				Cost:   model.Cost{Tap: true, SacrificeN: model.NamedCost{N: 1, Filter: new(another(blackCreature()))}},
				Effect: model.Do(drawACard),
			},
		},
	}))
}
