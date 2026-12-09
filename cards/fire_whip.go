package cards

import "mtg-engine/model"

func fireWhip() *model.OracleCard {
	oneDamage := model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 1, targets...) })
	enchant := creatureYouControl()
	return model.Permanent(face("Fire Whip", model.CopiableValues{
		Enchant: &enchant,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: oneDamage}}},
			}},
			model.ActivatedAbility{Cost: model.Cost{SacrificeSelf: true}, Effect: oneDamage},
		},
	}))
}
