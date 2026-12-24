package cards

import "mtg-engine/model"

// assimilate puts the card, which is in a zone other than the battlefield, onto the battlefield under your control with a +1/+1 counter on it (701.72b).
// It is a Borg artifact creature, and, as the card's reminder text says, loses all other creature types.
func assimilate(ctx model.Ctx, id model.ObjectID) {
	ctx.PutOntoBattlefield(model.Entering{
		Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1),
		ThatIs: []model.Mod{
			model.AddTypes{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)},
			model.SetCreatureTypes{Types: model.ListOf("Borg")},
		},
	}, id)
}
