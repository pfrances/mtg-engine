package cards

import "mtg-engine/model"

func ichorWellspring() *model.OracleCard {
	// "Enters or is put into a graveyard from the battlefield" is two trigger events, so two abilities of one paragraph (603.2).
	return model.Permanent(face("Ichor Wellspring", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(drawACard)).Paragraph(1),
			model.Whenever(model.Dies(model.This()), model.Do(drawACard)).Paragraph(1),
		},
	}))
}
