package cards

import "mtg-engine/model"

// Creatures you control get +1/+1.
func gloriousAnthem() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Glorious Anthem", ManaCost: mana(1, model.ColorWhite, model.ColorWhite), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(v model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Controller == v.You() && o.Types.Has(model.CardTypeCreature)
			},
			Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}},
		}}},
	})
}
