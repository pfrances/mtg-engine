package cards

import "mtg-engine/model"

func darksteelAngel() *model.OracleCard {
	return creatureCard(face("Darksteel Angel", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordIndestructible),
		Abilities: []model.Ability{
			youCantLoseAndOpponentsCantWin(),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: creatureYouControl()},
				Mod:   model.CantHaveCountersPut{Kind: model.CounterKindMinusOneMinusOne},
			}}}},
		},
	}))
}
