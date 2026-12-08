package cards

import "mtg-engine/model"

// Karador, Ghost Chieftain {5}{W}{B}{G} (Legendary Creature — Centaur Spirit, 3/4).
func karadorGhostChieftain() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Karador, Ghost Chieftain", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlack: 1, model.ColorGreen: 1}, Generic: 5},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Centaur", "Spirit"), Power: 3, Toughness: 4,
		Oracle: "This spell costs {1} less to cast for each creature card in your graveyard.\nOnce during each of your turns, you may cast a creature spell from your graveyard.",
		Cast: func(v model.View, _ model.Casting, cost model.Cost) model.Cost {
			return cost.Less(model.Generic(len(v.Graveyard(v.You(), creature()))))
		},
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneGraveyard, PerTurn: 1, OnYourTurn: true,
				Spells: func(_ model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeCreature) },
			}}}}},
		},
	})
}
