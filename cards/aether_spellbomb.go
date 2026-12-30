package cards

import "mtg-engine/model"

func aetherSpellbomb() *model.OracleCard {
	return model.Permanent(face("Aether Spellbomb", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(0, blue), SacrificeSelf: true},
				Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) }),
			},
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1), SacrificeSelf: true}, Effect: model.Do(drawACard)},
		},
	}))
}
