package cards

import "mtg-engine/model"

func kindredDiscovery() *model.OracleCard {
	kindred := ofChosenType(creatureYouControl())
	return model.Permanent(face("Kindred Discovery", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters("As this enchantment enters, choose a creature type."),
			model.Whenever(model.Enters(model.A(kindred)), model.Do(drawACard)).Paragraph(2),
			model.Whenever(model.Attacks(model.A(kindred)), model.Do(drawACard)).Paragraph(2),
		},
	}))
}
