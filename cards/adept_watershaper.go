package cards

import "mtg-engine/model"

func adeptWatershaper() *model.OracleCard {
	return creatureCard(face("Adept Watershaper", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{
					Types: model.NewTypeSet(model.CardTypeCreature), Another: true, Controller: model.You(), Tapped: true,
				}},
				Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)}},
			}},
		},
	}))
}
