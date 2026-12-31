package activating

import (
	"errors"
	"fmt"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/pricing"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

var (
	// ErrNotFunctioning is returned when a player activates an ability of an object in a zone the ability doesn't function in (113.6).
	ErrNotFunctioning = errors.New("the ability doesn't function in the zone the object is in")
	// ErrNoActivatedAbility is returned when a player activates an ability of an object that isn't an activated ability it has (602.1), or is a mana ability (605.3a-b).
	ErrNoActivatedAbility = errors.New("no such activated ability")
	// ErrCantActivateNow is returned when a player activates an ability that a restriction on its use forbids them to activate now (602.5b, 602.5d, 606.3).
	ErrCantActivateNow = errors.New("can't activate this ability now")
)

// Perform activates the ability as [Activate] does, having the player choose X, the modes, targets and divisions and what they name for its cost
// (601.2b-d, 602.2b) if they may begin to activate it; one who may not is asked nothing, and the activation says why.
func Perform(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, named model.AbilityID) error {
	ability := indexOf(w, id, named)
	a, key, activations, err := mayBegin(w, g, p, id, ability)
	if err != nil {
		return err
	}
	if a.Cost.Tap {
		if err := g.CheckTap(id); err != nil {
			return fmt.Errorf("activating an ability of %s: %w", w.Name(id), payment.Refused(err)) // 602.5a: it can't begin to be activated
		}
	}
	var announced spellcast.Announced
	announced.X = g.ChooseX(p, id, payableX(w, g, p, id, a, key, &activations), 0)
	announcement := a.Announcement(nil)
	modes, targets, division, ok := g.ChooseAnnounced(id, g.TargetOptions(announcement, id, layers.ObjectState{}, p, announced.X), p)
	if ok {
		if announcement.Modal {
			announced.Modes = modes
		}
		announced.Targets, announced.Division = targets, division
		cost := activations.Payable(activations.Cost(w, g, id, a, announced.X), id)
		announced.Paid = g.AnnounceNamedToPay(p, id, cost, announced.X, id)
	}
	return Activate(w, g, p, id, ability, announced)
}

// Activate has player p activate the activated ability of the index, among the abilities of an object they control or, it having no controller, own (602.2),
// in a zone the ability functions in (113.6), with what they announce for it,
// its modes, the value of X, its targets and their divisions (601.2b-d, 602.2b), announced before its total cost is determined (601.2f): the ability goes on the stack as an object that isn't a card (602.2a),
// they pay its cost (601.2h), and they receive priority again (117.3c).
func Activate(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, ability int, announced spellcast.Announced) error {
	a, key, activations, err := mayBegin(w, g, p, id, ability)
	if err != nil {
		return err
	}
	if !a.Cost.LegalX(announced.X) {
		return fmt.Errorf("activating an ability of %s: %w", w.Name(id), rules.ErrIllegalX) // 601.2b, 107.1b, 107.3
	}
	if len(announced.Times) > 0 {
		return fmt.Errorf("activating an ability of %s: %w", w.Name(id), rules.ErrIllegalTimes) // 702.33c: it is a spell's cost
	}
	modes, err := g.AnnounceTargets(id, layers.ObjectState{}, a, announced.X, announced.Modes, announced.Targets, announced.Division, p)
	if err != nil {
		return fmt.Errorf("activating an ability of %s: %w", w.Name(id), err) // 602.2b, 601.2b-d
	}
	announced.Modes = modes
	// 601.2f: the total cost, determined once the modes, X and targets are announced, is the activation cost with what the rules in force add and take.
	// Its hybrid and Phyrexian mana symbols are announced with them (601.2b).
	cost := activations.Payable(activations.Cost(w, g, id, a, announced.X), id).Naming(announced.Paid) // 609.4b: how they may spend mana to pay it; 602.2b: what they name to pay it with
	if err := g.CheckAffordable(p, id, cost, announced.X); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", w.Name(id), payment.Refused(err)) // 601.2g-h
	}
	cost = g.AnnounceCounters(p, id, cost) // the counters it removes are named as the ability is activated (602.2b)
	cost, err = g.ReadyProposal(p, id, cost, announced.X)
	if err != nil {
		return fmt.Errorf("activating an ability of %s: %w", w.Name(id), payment.Refused(err)) // 601.2g-h
	}
	putOnStack(w, g, p, id, a, key, cost, announced)
	return nil
}

// mayBegin returns the ability player p would activate and the rules about their activations, or why they may not begin to activate it (602.1-602.5, 113.6, 117.1b).
func mayBegin(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, ability int) (*cardtext.ActivatedDef, cardtext.AbilityKey, RuleSet, error) {
	var none cardtext.AbilityKey
	if err := g.CheckInGame(p); err != nil {
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", rules.Label(w, id), err)
	}
	if !g.HasPriority(p) {
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", rules.Label(w, id), rules.ErrNoPriority) // 602.2, 117.1b
	}
	if !isTheirs(w, p, id) {
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", rules.Label(w, id), rules.ErrNoSuchPermanent)
	}
	a, key := activatedAt(w.Characteristics(id), ability)
	if a == nil { // 602.1, 605.3b
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", w.Name(id), ErrNoActivatedAbility)
	}
	if !a.Zones.Has(w.Zone(id)) {
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", w.Name(id), ErrNotFunctioning) // 113.6
	}
	activations := RulesFor(w, rules.EffectsInForce(w), p) // one walk, shared by these checks and the cost
	if err := mayActivate(w, p, id, a, key, &activations); err != nil {
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", w.Name(id), err)
	}
	return a, key, activations, nil
}

// putOnStack puts the ability of the object player p activates on the stack (602.2a), with the targets they chose (601.2c), and has them pay its cost (601.2h);
// they then receive priority again (117.3c). The object is its source, which has it, granted or not (113.7).
func putOnStack(w *world.State, g Asks, p model.PlayerID, source model.ObjectID, a *cardtext.ActivatedDef, key cardtext.AbilityKey,
	cost payment.Payment, announced spellcast.Announced,
) {
	// TODO(#434): reveal a card whose ability is activated from a hidden zone (602.2a), for which this package has no reveal yet.
	id := g.PutAbility(source, a, p)
	if a.Loyalty {
		w.Objects.SetLoyaltyActivatedTurn(source, w.Turn.Number()) // 606.3
	}
	if a.OncePerTurn {
		w.Objects.MarkUsed(source, key, w.Turn.Number()) // 602.5b
	}
	g.SetChoices(id, announced.Modes, announced.Targets, announced.Division)
	w.Objects.SetX(id, announced.X) // 107.3a
	w.Objects.SetPaid(id, announced.Paid)
	g.PayCost(p, source, cost, announced.X)
	g.RetainPriority()
}

// mayActivate returns why player p may not begin to activate the ability of the object now, priority aside: it isn't theirs (602.2), or a restriction
// on its use or a rule in force forbids it (602.5).
func mayActivate(w *world.State, p model.PlayerID, id model.ObjectID, a *cardtext.ActivatedDef, key cardtext.AbilityKey, activations *RuleSet,
) error {
	if !isTheirs(w, p, id) {
		return rules.ErrNoSuchPermanent
	}
	if err := Restriction(w, p, id, a, key); err != nil {
		return err
	}
	if !activations.Allows(w, id, a.Loyalty) {
		return rules.ErrCantActivate // 602.5, 101.2: its restriction allows it and a rule prohibits it
	}
	return nil
}

// isTheirs reports whether the object is one player p may activate abilities of (602.2): it exists and they control it, which for a card outside the battlefield
// and the stack is owning it (108.4a). A phased-out permanent isn't one (702.26b): no ability functions in its zone, but the refusal is that there is no such permanent.
func isTheirs(w *world.State, p model.PlayerID, id model.ObjectID) bool {
	return w.Objects.Exists(id) && !w.Objects.IsPhasedOut(id) && w.Controller(id) == p
}

// Options returns what player p can choose as they activate the ability of the object, whatever the moment (601.2b-d, 602.2b): none for an ID
// no object has or an ability that isn't an activated ability it has that functions where it is.
func Options(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, named model.AbilityID, announced spellcast.Announced,
) choices.Options {
	if !w.Objects.Exists(id) {
		return choices.Options{}
	}
	a, key := activatedAt(w.Characteristics(id), indexOf(w, id, named))
	if a == nil || !a.Zones.Has(w.Zone(id)) {
		return choices.Options{}
	}
	o := g.TargetOptions(a.Announcement(nil), id, layers.ObjectState{}, p, announced.X)
	activations := RulesFor(w, rules.EffectsInForce(w), p)
	// What they may name to pay, as the rules in force make the total cost with the X announced (paying.NameableToPay, 602.2b, 601.2f).
	o.Paid = g.NameableToPay(p, id, activations.Payable(activations.Cost(w, g, id, a, announced.X), id), announced.X)
	o.X = payableX(w, g, p, id, a, key, &activations)
	return o
}

// indexOf returns the place among the abilities of the object, as they are now, of the one named (113.2c): -1 if it has it no longer, or there is no such object.
func indexOf(w *world.State, id model.ObjectID, named model.AbilityID,
) int {
	if !w.Objects.Exists(id) {
		return -1
	}
	c := w.Characteristics(id)
	return c.AbilityIndex(named)
}

// activatedAt returns the activated ability, not a mana ability, that is the one of the index among the abilities of an object with the characteristics (602.1, 605.3b),
// and which instance it is (602.5c); nil if that one isn't, or there is none. The index is valid as long as the abilities are the same, within one decision.
func activatedAt(c layers.Characteristics, i int) (*cardtext.ActivatedDef, cardtext.AbilityKey) {
	if i < 0 || i >= len(c.Abilities) {
		return nil, cardtext.AbilityKey{}
	}
	a, _ := c.Abilities[i].Def.(*cardtext.ActivatedDef)
	return a, c.Abilities[i].Key
}

// payableX returns the values of X, ascending, that player p can pay for activating the ability of the source, as the rules in force make its total cost (602.2b, 601.2f-h);
// none if they may not begin to activate it now ([mayActivate]).
func payableX(w *world.State, g Asks, p model.PlayerID, source model.ObjectID, a *cardtext.ActivatedDef, key cardtext.AbilityKey, activations *RuleSet,
) []int {
	if !a.Cost.HasX() || mayActivate(w, p, source, a, key, activations) != nil {
		return nil
	}
	affords, mana := g.AffordingUpTo(p)
	ceiling := pricing.XCeiling(a.Cost, mana, activations.reductions(w, source, a), rules.PayableLife(w, w.Players, p))
	return pricing.PayableValues(pricing.XValues{}, ceiling, func(x int) bool {
		return affords(source, activations.Payable(activations.Cost(w, g, source, a, x), source), x)
	})
}
