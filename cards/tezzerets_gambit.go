package cards

import "mtg-engine/model"

// ({U/P} can be paid with either {U} or 2 life.)
// Draw two cards, then proliferate.
func tezzeretsGambit() *model.OracleCard {
	return model.Sorcery(face("Tezzeret's Gambit", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(2, ctx.You())
				ctx.Proliferate()
			})},
		},
	}))
}
