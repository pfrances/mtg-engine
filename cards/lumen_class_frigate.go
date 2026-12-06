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
	})
}
