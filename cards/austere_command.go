package cards

import "mtg-engine/model"

func austereCommand() *model.OracleCard {
	atMostThree := where(creature(), func(_ model.View, o model.Object) bool { return o.ManaValue() <= 3 })
	atLeastFour := where(creature(), func(_ model.View, o model.Object) bool { return o.ManaValue() >= 4 })
	destroyAll := func(text string, f model.ObjectFilter) model.Mode {
		return model.NewMode(text, model.Do(func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(f)...) }))
	}
	return model.Sorcery(face("Austere Command", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(2, 2,
				destroyAll("Destroy all artifacts.", artifact()),
				destroyAll("Destroy all enchantments.", model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeEnchantment)}),
				destroyAll("Destroy all creatures with mana value 3 or less.", atMostThree),
				destroyAll("Destroy all creatures with mana value 4 or greater.", atLeastFour),
			)},
		},
	}))
}
