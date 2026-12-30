package cards

import "mtg-engine/model"

func garnaBloodfistOfKeld() *model.OracleCard {
	return creatureCard(face("Garna, Bloodfist of Keld", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Dies(model.A(another(creatureYouControl()))), drawIfItWasAttacking).Paragraph(1),
		},
	}))
}

// drawIfItWasAttacking is "draw a card if it was attacking. Otherwise, [this creature] deals 1 damage to each opponent". Whether it was attacking is its last known information (608.2h).
func drawIfItWasAttacking(died model.List[model.LeftZone]) model.Effect {
	return model.Do(func(ctx model.Ctx) {
		left, ok := died.First()
		if !ok {
			return
		}
		if ctx.Attacking(left.Object) {
			drawACard(ctx)
			return
		}
		var opponents []model.Recipient
		for _, p := range ctx.Opponents() {
			opponents = append(opponents, model.RecipientPlayer(p))
		}
		ctx.Damage(ctx.Source(), 1, opponents...)
	})
}
