package cards

import "mtg-engine/model"

// Menace, toxic 1 (Players dealt combat damage by this creature also get a poison counter.)
// When Vishgraz, the Doomhive enters, create three 1/1 colorless Phyrexian Mite artifact creature tokens with toxic 1 and "This creature can't block."
// Vishgraz gets +1/+1 for each poison counter your opponents have.
func vishgrazTheDoomhive() *model.OracleCard {
	mite := model.CopiableValues{
		Name: "Phyrexian Mite Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Mite"), Power: 1, Toughness: 1,
		Abilities: model.AbilitiesOf(model.Toxic(1), model.Restrict(this(), model.RestrictionCantBlock)),
	}
	return model.Permanent(model.CopiableValues{
		Name: "Vishgraz, the Doomhive", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlack: 1, model.ColorGreen: 1}, Generic: 2},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Insect"), Power: 3, Toughness: 3,
		Abilities: model.AbilitiesOf(
			model.KeywordMenace, model.Toxic(1),
			model.Whenever(model.Enters(this()), func(ctx model.Ctx) { ctx.CreateTokens(3, mite) }),
			model.Continuously(this(), model.GetsForEach(1, 1, func(v model.View, _ model.ObjectID) int {
				poison := 0
				for _, p := range v.Opponents() {
					poison += v.PoisonCounters(p)
				}
				return poison
			})),
		),
	})
}
