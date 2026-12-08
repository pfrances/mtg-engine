package cards

import "mtg-engine/model"

// Avacyn, Angel of Hope {5}{W}{W}{W} (Legendary Creature — Angel, 8/8).
func avacynAngelOfHope() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Avacyn, Angel of Hope", ManaCost: mana(5, model.ColorWhite, model.ColorWhite, model.ColorWhite),
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Angel"), Power: 8, Toughness: 8,
		Oracle:   "Flying, vigilance, indestructible\nOther permanents you control have indestructible.",
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance, model.KeywordIndestructible),
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(v model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Controller == v.You() && o.ID != v.Source()
			},
			Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordIndestructible)}},
		}}},
	})
}
