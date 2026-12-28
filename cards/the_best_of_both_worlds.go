package cards

import "mtg-engine/model"

func theBestOfBothWorlds() *model.OracleCard {
	nonartifact := anOpponentControls(creature())
	nonartifact.ExcludedTypes = model.NewTypeSet(model.CardTypeArtifact)
	return model.Permanent(face("The Best of Both Worlds", model.CopiableValues{
		Abilities: []model.Ability{
			model.Chapter(1, model.On(model.TargetPermanent(nonartifact), func(ctx model.Ctx, targets []model.ObjectID) {
				assimilatePermanent(ctx, targets[0])
				ctx.Link(targets[0])
			})).Paragraph(2),
			model.Chapter(2, model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(ctx.Permanents(artifactCreatureYouControl())),
					Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
				})
			})).Paragraph(3),
			model.Chapter(3, model.Do(func(ctx model.Ctx) {
				ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}}, model.Became(ctx.Exile(ctx.Linked()...))...)
			})).Paragraph(4),
		},
	}))
}
