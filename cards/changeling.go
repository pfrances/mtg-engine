package cards

import "mtg-engine/model"

// changeling is "this object is every creature type", a characteristic-defining ability (702.73a).
func changeling() model.Static {
	return model.Static{
		Effect: model.Continuous{
			Objects: model.Matching{Filter: this()},
			Mods:    []model.Mod{model.SetCreatureTypes{Types: model.Fixed(model.ListOf(model.CreatureTypes()...))}},
		},
		CharacteristicDefining: true,
	}
}
