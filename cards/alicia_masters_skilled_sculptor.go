package cards

import "mtg-engine/model"

func aliciaMastersSkilledSculptor() *model.OracleCard {
	return creatureCard(face("Alicia Masters, Skilled Sculptor", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(youveCastANoncreatureSpell[model.StepBegan]), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.TreasureToken(), 1)
			})).Paragraph(1),
			model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(ctx model.Ctx) {
				for _, p := range ctx.Players() {
					owned := ctx.Permanents(where(creature(), func(_ model.View, o model.Object) bool { return o.Owner == p }))
					ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(owned), Mods: []model.Mod{model.PlayerGainsControl{Player: p}}})
				}
			})).Paragraph(2),
		},
	}))
}
