package cards

import "mtg-engine/model"

func aresGodOfWar() *model.OracleCard {
	return creatureCard(face("Ares, God of War", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.AttacksIfAble{}}}}},
			model.WheneverThat(model.Dies(model.A(youControl(attackingCreature()))), returnToItsOwnersHand).Paragraph(2),
		},
	}))
}

// returnToItsOwnersHand is "return that card to its owner's hand". The card is the one the creature became as it died: one that has moved since is a new object,
// which stays where it is (400.7).
func returnToItsOwnersHand(died model.List[model.LeftZone]) model.Effect {
	return model.Do(func(ctx model.Ctx) {
		if left, ok := died.First(); ok {
			ctx.ReturnToHand(left.Became)
		}
	})
}
