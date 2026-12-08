package cards

import "mtg-engine/model"

// Station (Tap another creature you control: Put charge counters equal to its power on this Spacecraft. Station only as a sorcery. It's an artifact creature at 12+.)
// 2+ | Other creatures you control get +1/+1.
// 12+ | Flying, lifelink [3/5].
func lumenClassFrigate() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Lumen-Class Frigate", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Spacecraft"),
		Activated: []model.ActivatedAbility{model.Station()},
		Statics: model.Statics{Layered: model.Stations(
			model.StationSymbol{N: 2, Static: []model.LayeredEffect{{
				Objects: func(v model.View, o model.Object) bool {
					return o.Zone == model.ZoneBattlefield && o.Controller == v.You() && o.ID != v.Source() && o.Types.Has(model.CardTypeCreature)
				},
				Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}},
			}}},
			model.StationSymbol{N: 12, Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordLifelink), PT: &model.PT{Power: 3, Toughness: 5}},
		)},
	})
}
