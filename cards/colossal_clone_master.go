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
func asAClone(v *model.CopiableValues) {
	v.Supertypes &^= model.NewSupertypeSet(model.SupertypeLegendary)
	sized := model.PowerAndToughnessEqualTo(func(v model.View) int { return differentlyNamed(v, v.Permanents(youControl(land()))) })
	v.Abilities = slices.Concat(v.Abilities, []model.Ability{sized})
}
