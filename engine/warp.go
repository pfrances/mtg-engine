package engine

import (
	"errors"
	"slices"

	"mtg-engine/model"
)

// ErrNoWarp is returned when a player casts a card for its warp cost and it has no warp ability (702.185a).
var ErrNoWarp = errors.New("the card has no warp ability")

// ErrIllegalPaid is returned when a player names for a spell's additional cost something other than what it asks for: one permanent to sacrifice, or one object to choose,
// matching what its text says, or any for a spell without such a cost (118.8, 601.2b).
var ErrIllegalPaid = errors.New("illegal object for the additional cost")

// canCastFrom reports whether player p can cast the card from the zone it is in: their hand; for a warp cost, their graveyard if the card says so (702.185a, Timeline Culler);
// and, for its mana cost, exile if it is a warped card whose owner may cast it once the turn it was exiled in has ended (702.185a-b).
func (g *Game) canCastFrom(p PlayerID, id ObjectID, warp bool) bool {
	if g.inZone(id, zoneHand, p) {
		return true
	}
	def := g.cards[g.objects[id].card].def
	switch {
	case warp:
		return g.inZone(id, zoneGraveyard, p) && def.Warp != nil && def.Warp.CastsFromGraveyard()
	case g.inZone(id, zoneExile, 0):
		o := &g.objects[id]
		return o.warped && g.owner(id) == p && o.enteredTurn < g.turn
	}
	return false
}

// paidCandidates returns what player p may name for the additional cost of the card: the permanents they control that match what they must sacrifice,
// or the permanents and cards in exile that match what they must choose; none for a card without one.
func (g *Game) paidCandidates(p PlayerID, id ObjectID) []ObjectID {
	def := g.cards[g.objects[id].card].def
	v := g.view(id, p)
	switch {
	case def.SacrificeCost != nil:
		return v.matching(g.permanentsControlledBy(p), def.SacrificeCost)
	case def.ChooseCost != nil:
		return v.matching(slices.Concat(g.battlefield, g.exile), def.ChooseCost)
	}
	return nil
}

// checkPaid returns why what player p names for the additional cost of the card isn't legal, if it isn't.
func (g *Game) checkPaid(p PlayerID, id ObjectID, paid []ObjectID) error {
	def := g.cards[g.objects[id].card].def
	if def.SacrificeCost == nil && def.ChooseCost == nil {
		if len(paid) != 0 {
			return ErrIllegalPaid
		}
		return nil
	}
	if len(paid) != 1 || !slices.Contains(g.paidCandidates(p, id), paid[0]) {
		return ErrIllegalPaid
	}
	return nil
}

// scheduleWarpExile has the permanent a spell cast for its warp cost became be exiled at the beginning of the next end step (702.185a): a delayed triggered ability (603.7).
func (g *Game) scheduleWarpExile(perm ObjectID) {
	after := 0 // cast during an end step, the next one is the following turn's
	if g.step == StepEnd {
		after = g.turn
	}
	g.warpExiles = append(g.warpExiles, warpExile{permanent: perm, notOnTurn: after})
}

// warpExile is a delayed triggered ability of a warp spell that resolved: it waits for the next end step to trigger.
type warpExile struct {
	permanent ObjectID
	notOnTurn int
}

// warpExileEffect is what the delayed triggered ability does: the permanent, if it is still the same one, is exiled as a warped card (702.185a-b).
func warpExileEffect(perm ObjectID) model.Effect {
	return model.Do(func(ctx model.Ctx) {
		r, ok := ctx.(*resolution)
		if !ok {
			return
		}
		for _, left := range ctx.Exile(perm) {
			if left.Became != 0 {
				r.g.objects[left.Became].warped = true
			}
		}
	})
}

// triggerWarpExiles has the delayed triggered abilities of warp trigger as the end step begins (603.7, 702.185a).
func (g *Game) triggerWarpExiles() {
	for _, w := range g.warpExiles {
		if w.notOnTurn == g.turn {
			continue
		}
		if g.permanent(w.permanent) != nil {
			effect := warpExileEffect(w.permanent)
			g.triggerings++
			g.pending = append(g.pending, pendingTrigger{
				TriggeredAbility: TriggeredAbility{Source: w.permanent, Ability: -1, ID: g.triggerings, Condition: "warp"},
				controller:       g.controller(w.permanent), ability: &Ability{effect: &effect},
			})
		}
	}
	g.warpExiles = slices.DeleteFunc(g.warpExiles, func(w warpExile) bool { return w.notOnTurn != g.turn })
}
