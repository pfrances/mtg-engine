package cards

import "mtg-engine/model"

func teferiMageOfZhalfir() *model.OracleCard {
	return model.Permanent(face("Teferi, Mage of Zhalfir", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{
					Zones:  model.NewZoneSet(model.ZoneLibrary, model.ZoneHand, model.ZoneGraveyard, model.ZoneStack, model.ZoneExile, model.ZoneCommand),
					Filter: youOwn(creature()),
				},
				Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlash)}},
			}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return yourOpponentCasts(v, c) && !c.SorceryTiming },
				Text:   "Each opponent can cast spells only any time they could cast a sorcery.",
			}}}}},
		},
	}))
}
