package cards

import "mtg-engine/model"

// Flying
// Activated abilities of creatures your opponents control can't be activated.
func linvalaKeeperOfSilence() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Linvala, Keeper of Silence", ManaCost: cost(2, white, white), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Subtypes: model.ListOf("Angel"),
		Oracle:   "Flying\nActivated abilities of creatures your opponents control can't be activated.",
		Keywords: keywords(model.KeywordFlying), Power: 3, Toughness: 4,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: anOpponentControls(creature())},
				Mod:   model.ActivationProhibition{Text: "Activated abilities of creatures your opponents control can't be activated."},
			}}}},
		},
	})
}
