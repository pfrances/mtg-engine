package cards

import (
	"slices"

	"mtg-engine/model"
)

func colossalCloneMaster() *model.OracleCard {
	return creatureCard(face("Colossal Clone Master", model.CopiableValues{
		Abilities: []model.Ability{
			model.MayEnterAsCopy(
				`You may have this creature enter as a copy of any creature on the battlefield, except it isn't legendary and it has "This creature's power and toughness are each equal to the number of differently named lands you control."`,
				creature(), asAClone,
			),
		},
	}))
}

// asAClone is the "except it isn't legendary and it has ..." of a Colossal Clone Master (707.9a, 707.9b).
// Given its own power and toughness, the copy doesn't copy the characteristic-defining abilities that define them (707.9d).
func asAClone(v *model.CopiableValues) {
	nonlegendary(v)
	sized := model.PowerAndToughnessEqualTo(func(v model.View) int { return differentlyNamed(v, v.Permanents(youControl(land()))) })
	v.Abilities = slices.Concat(slices.DeleteFunc(slices.Clone(v.Abilities), definesPowerAndToughness), []model.Ability{sized})
}

// definesPowerAndToughness reports whether the ability is a characteristic-defining ability of power or toughness (604.3).
func definesPowerAndToughness(a model.Ability) bool {
	s, ok := a.(model.Static)
	return ok && s.CharacteristicDefining && slices.ContainsFunc(s.Effect.Mods, func(m model.Mod) bool {
		_, sets := m.(model.SetPT)
		return sets
	})
}
