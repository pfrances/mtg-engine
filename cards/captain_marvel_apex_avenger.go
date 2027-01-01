package cards

import "mtg-engine/model"

// countersOfKind is a number of counters of a kind put on an object at once.
type countersOfKind struct {
	kind model.CounterKind
	n    int
}

func captainMarvelApexAvenger() *model.OracleCard {
	youPutOnAnotherCreature := model.InGroups(func(v model.View, e model.CountersPut) (model.ObjectID, countersOfKind, bool) {
		o := v.Object(e.Object)
		ok := e.Putter == v.You() && e.Object != v.Source() && o.Kind == model.ObjectKindPermanent && o.Types.Has(model.CardTypeCreature)
		return e.Object, countersOfKind{kind: e.Kind, n: e.Has - e.Had}, ok
	}).If(func(v model.View, put model.Group[model.ObjectID, countersOfKind]) bool {
		return !v.Object(put.Key).Subtypes.Has("Kree")
	})
	return model.Permanent(face("Captain Marvel, Apex Avenger", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordDoubleStrike, model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.WheneverThat(youPutOnAnotherCreature, func(put model.Group[model.ObjectID, countersOfKind]) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					if !ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutCounters}) {
						return
					}
					for counters := range put.Members.All {
						ctx.PutCounters(counters.kind, counters.n, ctx.Source())
					}
				})
			}).Paragraph(2),
		},
	}))
}
