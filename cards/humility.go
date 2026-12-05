package cards

import "mtg-engine/model"

// All creatures lose all abilities and have base power and toughness 1/1.
func humility() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Humility", ManaCost: mana(2, model.ColorWhite, model.ColorWhite), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(_ model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Types.Has(model.CardTypeCreature)
			},
			LoseAll: true,
			SetPT:   func(model.View, model.Object) model.PT { return model.PT{Power: 1, Toughness: 1} },
		}}},
	})
}
