package engine

import (
	"errors"
	"iter"
	"slices"

	"mtg-engine/model"
)

// ErrIllegalPaid is returned when a player names for a spell's additional cost something other than what it asks for: one permanent to sacrifice, or one object to choose,
// matching what its text says, or any for a spell without such a cost (118.8, 601.2b).
var ErrIllegalPaid = errors.New("illegal object for the additional cost")

// paidCandidates returns what player p may name for the additional cost of the card, in the form it is cast in: the permanents they control that match what they must sacrifice,
// or the permanents and cards in exile that match what they must choose; none for a card without either (118.8).
func (g *Game) paidCandidates(p PlayerID, id ObjectID, form model.Form) []ObjectID {
	c := g.layers.Copiable((*layersPort)(g), id, form).Additional
	if c.SacrificeN.N > 0 {
		return g.costs.sacrificeCandidates((*costsPort)(g), p, id, c)
	}
	return slices.Collect(g.choosable(p, id, c))
}

// choosable yields what player p may choose for the additional cost c of the spell: the permanents and cards in exile that match; nothing for a cost that chooses none (118.8).
// It is a sequence so that [costs.canAfford], which needs only the first, builds no slice of them.
func (g *Game) choosable(p PlayerID, id ObjectID, c Cost) iter.Seq[ObjectID] {
	return func(yield func(ObjectID) bool) {
		if c.Choose == nil {
			return
		}
		v := g.viewValue(id, p)
		for _, pool := range [2][]ObjectID{g.objects.Battlefield(), g.objects.Exiled()} {
			for _, o := range pool {
				if v.matches(c.Choose, o) && !yield(o) {
					return
				}
			}
		}
	}
}

// checkPaid returns why what player p names for the additional cost of the card isn't legal, if it isn't.
func (g *Game) checkPaid(p PlayerID, id ObjectID, form model.Form, paid []ObjectID) error {
	c := g.layers.Copiable((*layersPort)(g), id, form).Additional
	if c.SacrificeN.N == 0 && c.Choose == nil {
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
