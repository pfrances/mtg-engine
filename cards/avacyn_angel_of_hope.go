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
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Another: true, Controller: model.ControllerYou}},
				Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordIndestructible)}},
			}},
		},
	})
}
