package cards

import "mtg-engine/model"

// If you would planeswalk, instead look at the top two cards of your planar deck, put one on the bottom of your planar deck and the other on top, then planeswalk.
// {T}: Add {G}.
// Doctor's companion (You can have two commanders if the other is the Doctor.)
//
// The first ability is not implemented: Planechase is out of scope.
func susanForeman() *model.OracleCard {
	return model.Permanent(face("Susan Foreman", model.CopiableValues{
		Partners: []model.PartnerAbility{model.DoctorsCompanion()},
		Abilities: []model.Ability{
			model.AddsMana(one(green)),
		},
	}))
}

// Haste
// Into the TARDIS — Whenever The Ninth Doctor becomes untapped during your untap step, you get an additional upkeep step after this step.
//
// TODO(#92): the triggered ability, which the engine can't do: nothing triggers on a permanent becoming untapped, and no step is added.
func theNinthDoctor() *model.OracleCard {
	return creatureCard(face("The Ninth Doctor", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
	}))
}
