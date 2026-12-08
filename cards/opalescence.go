package cards

import "mtg-engine/model"

// Each other non-Aura enchantment is a creature in addition to its other types and has base power and toughness each equal to its mana value.
func opalescence() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Opalescence", ManaCost: mana(2, model.ColorWhite, model.ColorWhite), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeEnchantment), ExcludedSubtypes: model.ListOf(model.SubtypeAura), Another: true}},
				Mods: []model.Mod{
					model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)},
					model.SetPT{PT: model.Dynamic(func(_ model.View, o model.Object) model.PT {
						return model.PT{Power: o.ManaValue(), Toughness: o.ManaValue()}
					})},
				},
			}},
		},
	})
}
