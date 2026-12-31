package cards

import "mtg-engine/model"

func nogiDracoZealot() *model.OracleCard {
	threeDragons := func(v model.View, _ model.List[model.AttackerDeclared]) bool {
		return len(v.Permanents(youControl(dragon()))) >= 3
	}
	return creatureCard(face("Nogi, Draco-Zealot", model.CopiableValues{
		Abilities: []model.Ability{
			dragonSpellsCostLess(1),
			model.Whenever(model.Attacks(model.This()).If(threeDragons), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects([]model.ObjectID{ctx.Source()}),
					Mods: []model.Mod{
						model.SetCreatureTypes{Types: model.Fixed(model.ListOf(subtypeDragon))},
						model.SetPT{PT: model.Fixed(model.PT{Power: 5, Toughness: 5})},
						model.AddKeywords{Keywords: keywords(model.KeywordFlying)},
					},
				})
			})).Paragraph(2),
		},
	}))
}
