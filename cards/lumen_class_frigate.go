package cards

import "mtg-engine/model"

// Station (Tap another creature you control: Put charge counters equal to its power on this Spacecraft. Station only as a sorcery. It's an artifact creature at 12+.)
// 2+ | Other creatures you control get +1/+1.
// 12+ | Flying, lifelink [3/5].
func lumenClassFrigate() *model.OracleCard {
	return model.Permanent(face("Lumen-Class Frigate", model.CopiableValues{
		Abilities: append([]model.Ability{model.Station()}, model.Stations(
			model.StationSymbol{N: 2, Abilities: []model.Ability{model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Another: true, Controller: model.You()}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}},
			}}}},
			model.StationSymbol{N: 12, Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordLifelink), PT: ptBox("Lumen-Class Frigate")},
		)...),
	}))
}
