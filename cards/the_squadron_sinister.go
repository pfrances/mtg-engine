package cards

import "mtg-engine/model"

func theSquadronSinister() *model.OracleCard {
	return creatureCard(face("The Squadron Sinister", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordHaste),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(youControl(villain()))},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})},
					model.AddKeywords{Keywords: keywords(model.KeywordFlying, model.KeywordHaste)},
				},
			}},
		},
		Own: model.CastRules{Permissions: []model.CastPermission{model.Mayhem(model.Cost{Mana: cost(3, blue, red)})}},
	}))
}
