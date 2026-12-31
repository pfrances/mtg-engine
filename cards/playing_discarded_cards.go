package cards

import (
	"slices"

	"mtg-engine/model"
)

// mayExileThatCardToPlay is "you may exile that card from your graveyard. If you do, you may play that card" for the duration. One no longer there is left where
// it is (400.7).
func mayExileThatCardToPlay(duration model.Duration) func(model.List[model.Discarded]) model.Effect {
	return func(discarded model.List[model.Discarded]) model.Effect {
		return model.Do(func(ctx model.Ctx) {
			card, ok := discarded.First()
			if !ok || !slices.Contains(ctx.Graveyard(ctx.You(), model.ObjectFilter{}), card.Object) || !ctx.May(ctx.You(), model.Purpose{Action: model.ActionExile}) {
				return
			}
			exiled := model.Became(ctx.Exile(card.Object))
			ctx.Create(duration, model.Continuous{Rules: playFromExile(model.TheseObjects(exiled))})
		})
	}
}
