package cards

import "mtg-engine/model"

func meliraSylvokOutcast() *model.OracleCard {
	return creatureCard(face("Melira, Sylvok Outcast", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CantGetCounters{Players: model.You(), Kind: model.CounterKindPoison}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: creatureYouControl()},
				Mod:   model.CantHaveCountersPut{Kind: model.CounterKindMinusOneMinusOne},
			}}}},
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: anOpponentControls(creature())},
				Mods:    []model.Mod{model.LoseKeywords{Keywords: keywords(model.KeywordInfect)}},
			}},
		},
	}))
}
