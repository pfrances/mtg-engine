package cards

import "mtg-engine/model"

func propaganda() *model.OracleCard {
	return model.Permanent(face("Propaganda", model.CopiableValues{Abilities: []model.Ability{unlessTheyPayTwo()}}))
}

// unlessTheyPayTwo is the ability of Propaganda, Ghostly Prison and Windborn Muse, which has a creature attacking their controller paid for with {2}.
func unlessTheyPayTwo() model.Static {
	return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: creature()}, Mod: model.CantAttackYouUnlessPaid{Mana: model.ManaCost{Generic: 2}, OnlyPlayer: true}}}}}
}
