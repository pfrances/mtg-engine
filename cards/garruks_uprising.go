package cards

import "mtg-engine/model"

func garruksUprising() *model.OracleCard {
	asItEnters := model.Enters(model.This()).If(func(v model.View, _ model.List[model.EnteredZone]) bool { return youControlACreatureWithPower(v, 4) })
	return model.Permanent(face("Garruk's Uprising", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(asItEnters, model.Do(drawACard)).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: creatureYouControl()},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordTrample)}},
			}},
			model.Whenever(model.Enters(model.A(withPowerAtLeast(creatureYouControl(), 4))), model.Do(drawACard)).Paragraph(3),
		},
	}))
}
