package cards

import "mtg-engine/model"

func gravecrawler() *model.OracleCard {
	whileYouControlAZombie := func(v model.View, _ model.Casting) bool { return len(v.Permanents(youControl(zombie()))) > 0 }
	return creatureCard(face("Gravecrawler", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{{From: model.ZoneGraveyard, Spells: whileYouControlAZombie}}},
		Abilities: []model.Ability{
			cantBlock(),
		},
	}))
}
