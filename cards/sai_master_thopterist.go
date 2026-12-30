package cards

import "mtg-engine/model"

func saiMasterThopterist() *model.OracleCard {
	artifacts := youControl(artifact())
	return creatureCard(face("Sai, Master Thopterist", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(artifact())), model.Do(createAThopter)).Paragraph(1),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(1, blue), SacrificeN: model.NamedCost{N: 2, Filter: &artifacts}},
				Effect: model.Do(drawACard),
			},
		},
	}))
}
