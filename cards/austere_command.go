package cards

import "mtg-engine/model"

func austereCommand() *model.OracleCard {
	atMostThree := where(creature(), func(_ model.View, o model.Object) bool { return o.ManaValue() <= 3 })
	atLeastFour := where(creature(), func(_ model.View, o model.Object) bool { return o.ManaValue() >= 4 })
	mode := func(text string, f model.ObjectFilter) model.Mode { return model.NewMode(text, destroyAll(f)) }
	return model.Sorcery(face("Austere Command", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(2, 2,
				mode("Destroy all artifacts.", artifact()),
				mode("Destroy all enchantments.", enchantment()),
				mode("Destroy all creatures with mana value 3 or less.", atMostThree),
				mode("Destroy all creatures with mana value 4 or greater.", atLeastFour),
			)},
		},
	}))
}
