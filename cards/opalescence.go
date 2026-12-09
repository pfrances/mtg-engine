package cards

import "mtg-engine/model"

func opalescence() *model.OracleCard {
	return model.Permanent(face("Opalescence", model.CopiableValues{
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
	}))
}
