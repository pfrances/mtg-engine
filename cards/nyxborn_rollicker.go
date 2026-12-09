package cards

import "mtg-engine/model"

// Bestow {1}{R}
// Enchanted creature gets +1/+1.
func nyxbornRollicker() *model.OracleCard {
	return model.Permanent(face("Nyxborn Rollicker", model.CopiableValues{
		AlternativeCosts: []model.AlternativeCost{model.Bestow(model.Cost{Mana: mana(1, model.ColorRed)})},
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}}}},
		},
	}))
}
