package cards

import "mtg-engine/model"

func metastaticEvangel() *model.OracleCard {
	return model.Permanent(face("Metastatic Evangel", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(nontoken(creatureYouControl())))), model.Do(model.Ctx.Proliferate)).Paragraph(1),
		},
	}))
}
