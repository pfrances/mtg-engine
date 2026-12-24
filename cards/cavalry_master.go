package cards

import "mtg-engine/model"

func cavalryMaster() *model.OracleCard {
	otherFlankers := creature()
	otherFlankers.Keywords, otherFlankers.Another, otherFlankers.Controller = keywords(model.KeywordFlanking), true, model.You()
	return creatureCard(face("Cavalry Master", model.CopiableValues{
		Abilities: []model.Ability{
			model.Flanking().Paragraph(1),
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: otherFlankers}, Mods: []model.Mod{model.GrantAbility{Ability: model.Flanking()}}}},
		},
	}))
}
