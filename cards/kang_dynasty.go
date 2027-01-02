package cards

import "mtg-engine/model"

func kangDynasty() *model.OracleCard {
	goadAndWatch := model.On(model.UpToOneForEachOpponent(model.TargetPermanent(anOpponentControls(creature()))), tapGoadAndDrawAsTheyHit)
	return model.Permanent(face("Kang Dynasty", model.CopiableValues{
		Abilities: []model.Ability{
			model.Chapter(1, goadAndWatch).Paragraph(2),
			model.Chapter(2, goadAndWatch).Paragraph(2),
			model.Chapter(3, model.On(model.TargetPermanent(youControl(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				n := len(ctx.Hand(ctx.You(), model.ObjectFilter{}))
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(targets),
					Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: n, Toughness: n})}},
					Rules:   []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.CantBeBlocked{}}},
				})
			})).Paragraph(3),
		},
	}))
}

// tapGoadAndDrawAsTheyHit is "tap [them]. Goad those creatures. Until your next turn, whenever any of those creatures deals combat damage to a player, draw a card.".
func tapGoadAndDrawAsTheyHit(ctx model.Ctx, those []model.ObjectID) {
	ctx.Tap(those...)
	ctx.Goad(those...)
	if len(those) == 0 {
		return
	}
	them := among(model.ObjectFilter{}, those)
	ctx.CreateDelayedTriggerUntilYourNextTurn(model.Whenever(model.DealCombatDamage(model.A(them), model.APlayer()), model.Do(drawACard)))
}
