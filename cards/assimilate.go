package cards

import "mtg-engine/model"

// assimilate puts the cards, which are in zones other than the battlefield, onto the battlefield under your control, all at once, each with a +1/+1 counter on it (701.72b).
// Each is a Borg artifact creature and, as the card's reminder text says, loses all other creature types.
func assimilate(ctx model.Ctx, ids ...model.ObjectID) {
	ctx.PutOntoBattlefield(model.Entering{
		Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1),
		ThatIs: []model.Mod{
			model.AddTypes{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)},
			model.SetCreatureTypes{Types: model.Fixed(model.ListOf("Borg"))},
		},
	}, ids...)
}

// assimilatePermanent gains control of the permanent and puts a +1/+1 counter on it; it becomes a Borg artifact creature (701.72a), losing, as the card's
// reminder text says, all other creature types.
func assimilatePermanent(ctx model.Ctx, id model.ObjectID) {
	ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects([]model.ObjectID{id}), Mods: []model.Mod{
		model.GainControl{},
		model.AddTypes{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)},
		model.SetCreatureTypes{Types: model.Fixed(model.ListOf("Borg"))},
	}})
	ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, id)
}
