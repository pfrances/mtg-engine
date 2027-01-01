package cards

import "mtg-engine/model"

func anger() *model.OracleCard {
	return creatureCard(face("Anger", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
		Abilities: []model.Ability{
			model.Static{
				Zones:     model.NewZoneSet(model.ZoneGraveyard),
				Condition: youControlA(landOfType("Mountain")),
				Effect: model.Continuous{
					Objects: model.Matching{Filter: creatureYouControl()},
					Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHaste)}},
				},
			},
		},
	}))
}
