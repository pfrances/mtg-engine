package cards

import "mtg-engine/model"

func firespitterWhelp() *model.OracleCard {
	noncreatureOrDragon := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool {
		return !o.Types.Has(model.CardTypeCreature) || o.Subtypes.Has(subtypeDragon)
	})
	return creatureCard(face("Firespitter Whelp", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(noncreatureOrDragon)), model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 1, model.RecipientPlayers(ctx.Opponents()...)...)
			})).Paragraph(2),
		},
	}))
}
