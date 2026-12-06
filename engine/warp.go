package engine

import (
	"errors"
	"slices"

	"mtg-engine/model"
)

// ErrIllegalPaid is returned when a player names for a spell's additional cost something other than what it asks for: one permanent to sacrifice, or one object to choose,
// matching what its text says, or any for a spell without such a cost (118.8, 601.2b).
var ErrIllegalPaid = errors.New("illegal object for the additional cost")

// paidCandidates returns what player p may name for the additional cost of the card: the permanents they control that match what they must sacrifice,
// or the permanents and cards in exile that match what they must choose; none for a card, in the form it is cast in, without one.
func (g *Game) paidCandidates(p PlayerID, id ObjectID, form model.Form) []ObjectID {
	def := g.copiable(id, form)
	v := g.view(id, p)
	switch {
	case def.AdditionalCost.Sacrifice != nil:
		return v.matching(g.permanentsControlledBy(p), def.AdditionalCost.Sacrifice)
	case def.AdditionalCost.Choose != nil:
		return v.matching(slices.Concat(g.battlefield, g.exile), def.AdditionalCost.Choose)
	}
	return nil
}

// checkPaid returns why what player p names for the additional cost of the card isn't legal, if it isn't.
func (g *Game) checkPaid(p PlayerID, id ObjectID, form model.Form, paid []ObjectID) error {
	def := g.copiable(id, form)
	if def.AdditionalCost.Sacrifice == nil && def.AdditionalCost.Choose == nil {
		if len(paid) != 0 {
			return ErrIllegalPaid
		}
		return nil
	}
	if len(paid) != 1 || !slices.Contains(g.paidCandidates(p, id, form), paid[0]) {
		return ErrIllegalPaid
	}
	return nil
}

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
		if !ok || r.g.permanent(perm) == nil {
			return
		}
		for _, left := range ctx.Exile(perm) {
			card := left.Became
			if card == 0 {
				continue
			}
			r.g.objects[card].warped = true
			turn := r.g.turn
			later := func(_ model.View, c model.Casting) bool { return c.Spell.ID == card && c.Turn > turn }
			r.g.allow(r.source, r.g.owner(card), model.CastRules{Permissions: []model.CastPermission{{From: zoneExile, Spells: later}}}, model.UntilObjectsChange)
		}
	})
}
