package cards

import "mtg-engine/model"

// If you would planeswalk, instead look at the top two cards of your planar deck, put one on the bottom of your planar deck and the other on top, then planeswalk.
// {T}: Add {G}.
// Doctor's companion (You can have two commanders if the other is the Doctor.)
//
// TODO: the first ability, which the engine can't do and needn't: Planechase is out of scope.
func susanForeman() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Susan Foreman", ManaCost: cost(1, green), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Time Lord"), Power: 1, Toughness: 1,
		Oracle: "If you would planeswalk, instead look at the top two cards of your planar deck, put one on the bottom of your planar deck and the other on top, then planeswalk.\n" +
			"{T}: Add {G}.\nDoctor's companion (You can have two commanders if the other is the Doctor.)",
		ManaAbility: model.AddsMana(one(green)),
		Partners:    []model.PartnerAbility{model.DoctorsCompanion()},
	})
}

// Haste
// Into the TARDIS — Whenever The Ninth Doctor becomes untapped during your untap step, you get an additional upkeep step after this step.
//
// TODO: the triggered ability, which the engine can't do: nothing triggers on a permanent becoming untapped, and no step is added.
func theNinthDoctor() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "The Ninth Doctor", ManaCost: cost(1, blue, red), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Subtypes: model.ListOf("Time Lord", "Doctor"),
		Oracle:   "Haste\nInto the TARDIS — Whenever The Ninth Doctor becomes untapped during your untap step, you get an additional upkeep step after this step.",
		Keywords: keywords(model.KeywordHaste), Power: 2, Toughness: 4,
	})
}
