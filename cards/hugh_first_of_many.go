package cards

import "mtg-engine/model"

func hughFirstOfMany() *model.OracleCard {
	return model.Permanent(face("Hugh, First of Many", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneStack), Filter: youControl(artifact())},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.Replicate(cost(2, blue))}},
			}},
		},
	}))
}
