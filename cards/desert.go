package cards

import "mtg-engine/model"

func desert() *model.OracleCard {
	return model.Permanent(face("Desert", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
			model.ActivatedAbility{
				Cost:      model.Cost{Tap: true},
				Condition: func(v model.View) bool { return v.Step() == model.StepEndOfCombat },
				Effect: model.On(model.TargetPermanent(attackingCreature()), func(ctx model.Ctx, targets []model.ObjectID) {
					for _, t := range targets {
						ctx.Damage(ctx.Source(), 1, model.RecipientObject(t))
					}
				}),
			},
		},
	}))
}
