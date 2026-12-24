package cards

import "mtg-engine/model"

func chiefMilesOBrien() *model.OracleCard {
	artifactOrCreature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)}
	return creatureCard(face("Chief Miles O'Brien", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.On(model.TargetPermanent(youControl(artifactOrCreature)), func(ctx model.Ctx, targets []model.ObjectID) {
				for kind, n := range ctx.Object(targets[0]).Counters.All() { // to double them is to put as many again of each kind on it (701.10e)
					ctx.PutCounters(kind, n, targets[0])
				}
			})).Paragraph(1),
		},
	}))
}
