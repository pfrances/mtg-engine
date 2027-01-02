package cards

import "mtg-engine/model"

func moleculeMan() *model.OracleCard {
	nonland := model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeLand)}
	return creatureCard(face("Molecule Man", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneHand), Filter: youOwn(nonland)},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.Miracle(model.ManaCost{})}},
			}},
		},
	}))
}
