package cards

import "mtg-engine/model"

func ancientGreenwarden() *model.OracleCard {
	return creatureCard(face("Ancient Greenwarden", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
			{Mod: model.LandPermission{From: model.ZoneGraveyard, Lands: model.AnyCard}},
			{Scope: model.Matching{Filter: youControl(model.ObjectFilter{})}, Mod: model.AdditionalTriggerOnEntering{Entering: land()}},
		}}}},
	}))
}
