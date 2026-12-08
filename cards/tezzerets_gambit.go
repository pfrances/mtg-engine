package cards

import "mtg-engine/model"

// ({U/P} can be paid with either {U} or 2 life.)
// Draw two cards, then proliferate.
func tezzeretsGambit() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Tezzeret's Gambit", ManaCost: model.ManaCost{Phyrexian: model.Mana{model.ColorBlue: 1}, Generic: 3},
		Oracle: "({U/P} can be paid with either {U} or 2 life.)\nDraw two cards, then proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(2, ctx.You())
				ctx.Proliferate()
			})},
		},
	})
}
