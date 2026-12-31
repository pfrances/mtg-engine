package cards

import "mtg-engine/model"

func firebirdBlazingRanger() *model.OracleCard {
	return creatureCard(face("Firebird, Blazing Ranger", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				x := max(ctx.Object(ctx.Source()).Power, 0) // an effect's result is never negative (107.1b)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(ctx.Permanents(another(attackingCreature()))),
					Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: x})}},
				})
			})).Paragraph(2),
		},
	}))
}
