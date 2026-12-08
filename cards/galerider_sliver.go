package cards

import "mtg-engine/model"

// Sliver creatures you control have flying.
func galeriderSliver() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Galerider Sliver", ManaCost: cost(0, model.ColorBlue), Oracle: "Sliver creatures you control have flying.",
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Sliver"), Power: 1, Toughness: 1,
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(v model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Controller == v.You() && o.Types.Has(model.CardTypeCreature) && o.Subtypes.Has("Sliver")
			},
			Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}},
		}}},
	})
}
