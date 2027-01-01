package cards

import "mtg-engine/model"

// The text and filters shared by the cards that have their controller choose a creature type as they enter, which their other abilities read (607.2d).

const chooseType = "As this artifact enters, choose a creature type."

const chooseTypeOfLand = "As this land enters, choose a creature type."

// ofChosenType is what the filter says, "of the chosen type", the one the source chose: nothing is, if it chose none (607.5a).
func ofChosenType(f model.ObjectFilter) model.ObjectFilter {
	return where(f, func(v model.View, o model.Object) bool {
		chosen := v.Object(v.Source()).Chosen.CreatureType
		return chosen != "" && o.Subtypes.Has(chosen)
	})
}

// creaturesOfChosenTypeGet returns "Creatures you control of the chosen type get" the power and toughness.
func creaturesOfChosenTypeGet(pt model.Value[model.PT]) model.Static {
	return model.Static{Effect: model.Continuous{
		Objects: model.Matching{Filter: ofChosenType(creatureYouControl())},
		Mods:    []model.Mod{model.ModifyPT{PT: pt}},
	}}
}

// creatureSpellsOfChosenType is "Spend this mana only to cast a creature spell of the chosen type.".
func creatureSpellsOfChosenType(v model.View, use model.ManaUse) bool {
	return use.Spell != nil && ofChosenType(creature()).Matches(v, *use.Spell)
}
