package special

import (
	"errors"
	"fmt"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrNoSuspend is returned when a player tries to suspend a card that isn't in their hand with suspend (702.62a).
var ErrNoSuspend = errors.New("no card with suspend in the player's hand")

// Suspend has player p, who has priority, exile the card from their hand with its time counters by paying its suspend cost: a special action, which uses no stack (116.2f, 702.62a).
// They may if they could begin to cast it from their hand, which its timing and whatever keeps it from being cast say (702.62c).
func Suspend(w *world.State, g Asks, p model.PlayerID, id model.ObjectID) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("suspending %s: %w", rules.Label(w, id), err)
	}
	if !g.HasPriority(p) {
		return fmt.Errorf("suspending %s: %w", rules.Label(w, id), rules.ErrNoPriority)
	}
	suspend, ok := suspendOf(w, p, id)
	if !ok {
		return fmt.Errorf("suspending %s: %w", rules.Label(w, id), ErrNoSuspend)
	}
	if err := g.CanBeginFromHand(p, id); err != nil {
		return fmt.Errorf("suspending %s: %w", rules.Label(w, id), err)
	}
	_, pay := specialCost(w, rules.EffectsInForce(w), p, suspend.Cost)
	if err := g.CheckAffordable(p, id, pay, 0); err != nil {
		return fmt.Errorf("suspending %s: %w", rules.Label(w, id), err)
	}
	pay, err := g.ReadyProposal(p, id, pay, 0)
	if err != nil {
		return fmt.Errorf("suspending %s: %w", rules.Label(w, id), err)
	}
	g.PayCost(p, id, pay, 0)
	exiled := g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneExile}})
	g.PutCountersInExile(exiled.Became, model.CounterKindTime, suspend.N)
	g.RetainPriority() // 117.3c
	return nil
}

// Suspensions calls yield for each card among those of the hand of player p that they could suspend now, were they to pay its suspend cost, with that cost and how it is paid, by the rules in force among the effects.
func Suspensions(w *world.State, g Asks, effects []rules.Effect, p model.PlayerID, hand []model.ObjectID, yield func(id model.ObjectID, cost model.Cost, pay payment.Payment)) {
	for _, id := range hand {
		if suspend, ok := suspendOf(w, p, id); ok && g.CanBeginFromHand(p, id) == nil {
			cost, pay := specialCost(w, effects, p, suspend.Cost)
			yield(id, cost, pay)
		}
	}
}

// suspendOf returns the suspend ability of the card, if it is in the hand of player p and has one.
func suspendOf(w *world.State, p model.PlayerID, id model.ObjectID) (*cardtext.ParameterizedDef, bool) {
	if !w.Objects.InZone(id, model.ZoneHand, p) {
		return nil, false
	}
	for _, ab := range w.Characteristics(id).Abilities {
		if d, ok := ab.Def.(*cardtext.ParameterizedDef); ok && d.Keyword == model.KeywordSuspend {
			return d, true
		}
	}
	return nil, false
}
