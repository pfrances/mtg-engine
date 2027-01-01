package cards

import "mtg-engine/model"

func ageOfUltron() *model.OracleCard {
	destroy := model.On(model.UpToOneForEachOpponent(model.TargetPermanent(anOpponentControls(nonartifact(creature())))),
		func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })
	return model.Permanent(face("Age of Ultron", model.CopiableValues{
		Abilities: []model.Ability{
			model.Chapter(1, destroy).Paragraph(2),
			model.Chapter(2, model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(robotVillainToken(), len(ctx.Opponents()))
			})).Paragraph(3),
			model.Chapter(3, model.Do(func(ctx model.Ctx) {
				robots := ctx.Permanents(artifactCreatureYouControl())
				gainUntilEndOfTurn(ctx, model.KeywordDeathtouch, robots...)
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, robots...)
			})).Paragraph(4),
		},
	}))
}
