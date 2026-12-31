package engine

import "mtg-engine/model"

// warpExile is the delayed triggered ability the resolution of a spell cast for its warp cost creates for the permanent it became:
// at the beginning of the next end step, exile the permanent (702.185a, 603.7a).
func warpExile(permanent model.ObjectID) model.TriggeredAbility {
	return model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), warpExileEffect(permanent))
}

// warpExileEffect is what the delayed triggered ability does: the permanent, if it is still the same one (603.7c), is exiled as a warped card (702.185a-b),
// and its owner may cast the card after the current turn has ended for as long as it remains exiled (702.185a).
func warpExileEffect(permanent model.ObjectID) model.Effect {
	return model.Do(func(ctx model.Ctx) {
		r, ok := ctx.(*resolution)
		if !ok {
			return
		}
		for _, left := range ctx.Exile(permanent) {
			card := left.Became
			if card == 0 {
				continue
			}
			r.g.world.Objects.MarkWarped(card)
			r.g.world.Effects.Create(&r.g.world, (*asks)(r.g), r.source, r.g.world.Objects.Owner(card), model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.TheseObjects{card},
				Mod:   model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell, AfterTurn: r.g.world.Turn.Number()}, // 702.185a: after the current turn has ended
			}}})
		}
	})
}
