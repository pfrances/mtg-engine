package cards

import "mtg-engine/model"

// linked returns the objects linked to the source that match: "each creature card exiled with it" (607.2a).
func linked(ctx model.Ctx, match func(model.Object) bool) []model.ObjectID {
	var ids []model.ObjectID
	for _, id := range ctx.Linked() {
		if match(ctx.Object(id)) {
			ids = append(ids, id)
		}
	}
	return ids
}

// isCreatureCard reports whether the object is a creature card, in a zone other than the battlefield.
func isCreatureCard(o model.Object) bool { return o.Types.Has(model.CardTypeCreature) }
