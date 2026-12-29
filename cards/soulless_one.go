package cards

import "mtg-engine/model"

func soullessOne() *model.OracleCard {
	return creatureCard(face("Soulless One", model.CopiableValues{
		Abilities: []model.Ability{
			model.PowerAndToughnessEqualTo(func(v model.View) int {
				n := len(v.Permanents(zombie()))
				for _, p := range v.Players() {
					n += len(v.Graveyard(p, nontoken(zombie()))) // a token is no card (111.7, 704.5d)
				}
				return n
			}),
		},
	}))
}
