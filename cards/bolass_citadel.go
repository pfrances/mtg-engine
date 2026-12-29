package cards

import "mtg-engine/model"

// Playing a land from the top of the library is free: the life is for a spell's cost only, and the land counts as a land played this turn (305.2a).
//
// "You may look at the top card of your library any time" (401.5) has nothing to play: a chooser reads every library of the game it is given.
// TODO(#113): have the permission show the card to its "you" alone, once a player sees only what they may.
func bolassCitadel() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Bolas's Citadel", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneLibrary, Spells: model.AnySpell,
				Instead: model.CostFromAnotherEffect(func(spell model.Object) model.Cost { return model.Cost{Life: spell.ManaValue()} }),
			}}, {Mod: model.LandPermission{From: model.ZoneLibrary, Lands: model.AnyCard}}}}},
		},
	})), "its activated ability \"{T}, Sacrifice ten nonland permanents: Each opponent loses 10 life\"")
}
