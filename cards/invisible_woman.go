package cards

import "mtg-engine/model"

func invisibleWoman() *model.OracleCard {
	wubrg := cost(0, model.ColorRed, model.ColorGreen, model.ColorWhite, model.ColorBlue)
	vanish := model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
		n := len(ctx.Permanents(creatureYouControl()))
		ctx.Create(model.UntilEndOfTurn, model.Continuous{
			Objects: model.TheseObjects(targets),
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: n})}},
			Rules:   []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.CantBeBlocked{}}},
		})
	})
	return creatureCard(face("Invisible Woman", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(youveCastANoncreatureSpell[model.StepBegan]), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(wallToken(), 1)
			})).Paragraph(1),
			model.Whenever(model.PlayerAttacks(model.You()), model.Reflexive(func(trigger func(model.Ctx)) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					if ctx.MayPayMana(ctx.You(), wubrg) {
						trigger(ctx)
					}
				})
			}, "when you do", vanish)).Paragraph(2),
		},
	}))
}

// wallToken is a "0/3 colorless Wall creature token with defender and reach".
func wallToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Wall Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Wall"),
		Power: 0, Toughness: 3, Keywords: keywords(model.KeywordDefender, model.KeywordReach),
	})
}
