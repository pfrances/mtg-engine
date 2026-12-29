package activating

import (
	"errors"
	"fmt"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrNoSuspend is returned when a player tries to suspend a card that isn't in their hand with suspend (702.62a).
var ErrNoSuspend = errors.New("no card with suspend in the player's hand")

// suspendReading is what finding whether a card of a player's hand may be suspended asks (702.62a).
type suspendReading interface {
	ruleViews // of how the player may spend mana (609.4b)
	InHand(p model.PlayerID, id model.ObjectID) bool
	Characteristics(id model.ObjectID) layers.Characteristics
	CanBeginFromHand(p model.PlayerID, id model.ObjectID) error // why they couldn't begin to cast it (601.3, 702.62c)
}

// suspendPaying is what paying the cost to suspend a card asks (116.2f, 702.62a).
type suspendPaying interface {
	CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error
	ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error)
	PayCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int)
}

// suspendExiling is what exiling the suspended card with its time counters asks (702.62a).
type suspendExiling interface {
	Move(m objects.ZoneChange) model.LeftZone
	PutCountersInExile(id model.ObjectID, kind model.CounterKind, n int) // on a card in exile (122.1)
}

// suspending is what validating and performing the special action of suspending a card asks (116.2f, 702.62a, 117.3c).
type suspending interface {
	suspendReading
	RulesEffects() []rules.Effect
	suspendPaying
	suspendExiling
	CheckInGame(p model.PlayerID) error
	HasPriority(p model.PlayerID) bool
	Label(id model.ObjectID) string
	RetainPriority()
}

// Suspend has player p, who has priority, exile the card from their hand with its time counters by paying its suspend cost: a special action, which uses no stack (116.2f, 702.62a).
// They may if they could begin to cast it from their hand, which its timing and whatever keeps it from being cast say (702.62c).
func Suspend(g suspending, p model.PlayerID, id model.ObjectID) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("suspending %s: %w", g.Label(id), err)
	}
	if !g.HasPriority(p) {
		return fmt.Errorf("suspending %s: %w", g.Label(id), rules.ErrNoPriority)
	}
	suspend, ok := suspendOf(g, p, id)
	if !ok {
		return fmt.Errorf("suspending %s: %w", g.Label(id), ErrNoSuspend)
	}
	if err := g.CanBeginFromHand(p, id); err != nil {
		return fmt.Errorf("suspending %s: %w", g.Label(id), err)
	}
	_, pay := suspendCost(g, g.RulesEffects(), p, suspend)
	if err := g.CheckAffordable(p, id, pay, 0); err != nil {
		return fmt.Errorf("suspending %s: %w", g.Label(id), err)
	}
	pay, err := g.ReadyProposal(p, id, pay, 0)
	if err != nil {
		return fmt.Errorf("suspending %s: %w", g.Label(id), err)
	}
	g.PayCost(p, id, pay, 0)
	exiled := g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneExile}})
	g.PutCountersInExile(exiled.Became, model.CounterKindTime, suspend.N)
	g.RetainPriority() // 117.3c
	return nil
}

// Suspensions calls yield for each card among those of the hand of player p that they could suspend now, were they to pay its suspend cost, with that cost and how it is paid, by the rules in force among the effects.
func Suspensions(g suspendReading, effects []rules.Effect, p model.PlayerID, hand []model.ObjectID, yield func(id model.ObjectID, cost cardtext.Cost, pay payment.Payment)) {
	for _, id := range hand {
		if suspend, ok := suspendOf(g, p, id); ok && g.CanBeginFromHand(p, id) == nil {
			cost, pay := suspendCost(g, effects, p, suspend)
			yield(id, cost, pay)
		}
	}
}

// suspendCost returns the cost to suspend a card with the ability and how it is paid. Suspending is neither casting a spell nor activating an ability,
// so no mana restricted to either pays it (106.6).
func suspendCost(g ruleViews, effects []rules.Effect, p model.PlayerID, suspend *cardtext.ParameterizedDef) (cardtext.Cost, payment.Payment) {
	cost := cardtext.Cost{Mana: suspend.Cost}
	return cost, payment.Of(cost, rules.Spending(rules.Of[model.SpendMana](g, effects), p)) // 609.4b
}

// suspendOf returns the suspend ability of the card, if it is in the hand of player p and has one.
func suspendOf(g suspendReading, p model.PlayerID, id model.ObjectID) (*cardtext.ParameterizedDef, bool) {
	if !g.InHand(p, id) {
		return nil, false
	}
	for _, ab := range g.Characteristics(id).Abilities {
		if d, ok := ab.Def.(*cardtext.ParameterizedDef); ok && d.Keyword == model.KeywordSuspend {
			return d, true
		}
	}
	return nil, false
}
