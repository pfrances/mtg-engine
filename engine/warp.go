package engine

import (
	"errors"

	"mtg-engine/model"
)

// ErrIllegalPaid is returned when a player names for a spell's additional cost something other than what it asks for: one permanent to sacrifice, or one object to choose,
// matching what its text says, or any for a spell without such a cost (118.8, 601.2b).
var ErrIllegalPaid = errors.New("illegal object for the additional cost")

// warpExile is the delayed triggered ability the resolution of a spell cast for its warp cost creates for the permanent it became:
// at the beginning of the next end step, exile the permanent (702.185a, 603.7a).
func warpExile(perm ObjectID) model.TriggeredAbility {
	return model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), warpExileEffect(perm))
}

// warpExileEffect is what the delayed triggered ability does: the permanent, if it is still the same one (603.7c), is exiled as a warped card (702.185a-b),
// and its owner may cast the card after the current turn has ended for as long as it remains exiled (702.185a).
func warpExileEffect(perm ObjectID) model.Effect {
	return model.Do(func(ctx model.Ctx) {
		r, ok := ctx.(*resolution)
		if !ok {
			return
		}
		for _, left := range ctx.Exile(perm) {
			card := left.Became
			if card == 0 {
				continue
			}
			r.g.objects.MarkWarped(card)
			r.g.effects.create((*effectsPort)(r.g), r.source, r.g.objects.Owner(card), model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.TheseObjects{card},
				Mod:   model.CastPermission{From: zoneExile, Spells: model.AnySpell, AfterTurn: r.g.turn.Number()}, // 702.185a: after the current turn has ended
			}}})
		}
	})
}
