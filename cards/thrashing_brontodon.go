package cards

import "mtg-engine/model"

func thrashingBrontodon() *model.OracleCard {
	return creatureCard(face("Thrashing Brontodon", model.CopiableValues{
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost:   model.Cost{Mana: cost(1), SacrificeSelf: true},
			Effect: model.On(model.TargetPermanent(artifactOrEnchantment()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) }),
		}},
	}))
}
