package cards

import "mtg-engine/model"

// Enchant creature you control
// Enchanted creature has "{T}: This creature deals 1 damage to any target."
// Sacrifice this Aura: It deals 1 damage to any target.
func fireWhip() *model.OracleCard {
	oneDamage := model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 1, targets...) })
	enchant := creatureYouControl()
	return model.Permanent(model.CopiableValues{
		Name: "Fire Whip", ManaCost: mana(1, model.ColorRed),
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura),
		Oracle:  "Enchant creature you control\nEnchanted creature has \"{T}: This creature deals 1 damage to any target.\"\nSacrifice this Aura: It deals 1 damage to any target.",
		Enchant: &enchant,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: oneDamage}}},
			}},
			model.ActivatedAbility{Cost: model.Cost{SacrificeSelf: true}, Effect: oneDamage},
		},
	})
}
