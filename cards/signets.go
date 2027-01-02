package cards

import "mtg-engine/model"

// signet is a permanent that has "{1}, {T}: Add" one mana of each of two colors and nothing else, as the Signets and the lands that add mana this way.
func signet(name string, first, second model.Color) *model.OracleCard {
	mana := one(first)
	mana.Add(one(second))
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Mana: cost(1), Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: mana},
		},
	}))
}

func azoriusSignet() *model.OracleCard { return signet("Azorius Signet", white, blue) }

func dimirSignet() *model.OracleCard { return signet("Dimir Signet", blue, black) }

func izzetSignet() *model.OracleCard { return signet("Izzet Signet", blue, red) }

func rakdosSignet() *model.OracleCard { return signet("Rakdos Signet", black, red) }
