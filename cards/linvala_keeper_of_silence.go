package cards

import "mtg-engine/model"

func linvalaKeeperOfSilence() *model.OracleCard {
	return creatureCard(face("Linvala, Keeper of Silence", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: anOpponentControls(creature())},
				Mod:   model.ActivationProhibition{Text: "Activated abilities of creatures your opponents control can't be activated."},
			}}}},
		},
	}))
}
