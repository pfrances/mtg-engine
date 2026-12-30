package cards

import "mtg-engine/model"

func anger() *model.OracleCard {
	aMountain := youControlA(landOfType("Mountain"))
	whileYouControlAMountain := func(v model.View, _ model.Object) bool { return aMountain(v) }
	return creatureCard(face("Anger", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
		Abilities: []model.Ability{
			model.Static{
				Zones: model.NewZoneSet(model.ZoneGraveyard),
				Effect: model.Continuous{
					Objects: model.Matching{Filter: where(creatureYouControl(), whileYouControlAMountain)},
					Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHaste)}},
				},
			},
		},
	}))
}
