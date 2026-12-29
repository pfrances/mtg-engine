package cards

import "mtg-engine/model"

func speakerOfTheHeavens() *model.OracleCard {
	wellAhead := func(v model.View) bool { return v.Life(v.You()) >= v.StartingLife()+7 }
	return creatureCard(face("Speaker of the Heavens", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance, model.KeywordLifelink),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:         model.Cost{Tap: true},
				SorcerySpeed: true,
				Condition:    wellAhead,
				Effect:       model.Do(func(ctx model.Ctx) { ctx.CreateTokens(angelToken(4), 1) }),
			},
		},
	}))
}
