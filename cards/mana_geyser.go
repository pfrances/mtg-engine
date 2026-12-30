package cards

import "mtg-engine/model"

func manaGeyser() *model.OracleCard {
	return model.Sorcery(face("Mana Geyser", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				lands := ctx.Permanents(tapped(anOpponentControls(land())))
				ctx.AddMana(ctx.You(), model.Mana{red: len(lands)}, model.ManaTerms{})
			})},
		},
	}))
}
