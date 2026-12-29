package cards

import "mtg-engine/model"

func searchThePremises() *model.OracleCard {
	planeswalker := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypePlaneswalker)}
	// "Attacks you or a planeswalker you control" is one ability, written as two triggers: a creature attacks only one of them.
	return model.Permanent(face("Search the Premises", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.A(creature()), model.You()), model.Do(investigate)).Paragraph(1),
			model.Whenever(model.Attacks(model.A(creature()), model.A(youControl(planeswalker))), model.Do(investigate)).Paragraph(1),
		},
	}))
}
