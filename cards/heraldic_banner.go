package cards

import "mtg-engine/model"

func heraldicBanner() *model.OracleCard {
	return model.Permanent(face("Heraldic Banner", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseColorAsEnters("As this artifact enters, choose a color."),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: ofChosenColor(creatureYouControl())},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
			}},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindChosenColor},
		},
	}))
}

// ofChosenColor is what the filter says, "of the chosen color", the one the source chose: nothing is, if it chose none (607.5a).
func ofChosenColor(f model.ObjectFilter) model.ObjectFilter {
	return where(f, func(v model.View, o model.Object) bool { return o.Colors().Has(v.Object(v.Source()).Chosen.Color) })
}
