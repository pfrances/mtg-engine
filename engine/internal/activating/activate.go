package activating

import (
	"errors"
	"fmt"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/pricing"
	"mtg-engine/engine/internal/rules"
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

// abilityHolding is what checking that a player may activate an ability of an object asks: that it is theirs, as its controller or, having none, its owner (602.2, 108.4a).
type abilityHolding interface {
	Exists(id model.ObjectID) bool
	IsPhasedOut(id model.ObjectID) bool
	Controller(id model.ObjectID) model.PlayerID
}

// abilityChecking is what validating that a player may activate an ability of an object asks (602.1, 602.2, 117.1b, 113.6).
type abilityChecking interface {
	abilityHolding
	CheckInGame(p model.PlayerID) error
	HasPriority(p model.PlayerID) bool
	Zone(id model.ObjectID) model.Zone
	Characteristics(id model.ObjectID) layers.Characteristics
	Label(id model.ObjectID) string
	Name(id model.ObjectID) string
}

// activationPayment is what announcing targets and counters and paying costs with mana abilities for an activation asks (601.2b-h, 602.2b).
type activationPayment interface {
	Announce(source model.ObjectID, a *cardtext.ActivatedDef, x int, modes []int, targets [][]model.Target, division [][]int, p model.PlayerID) ([]int, error) // the modes as kept
	CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error
	AnnounceCounters(p model.PlayerID, id model.ObjectID, cost payment.Payment) payment.Payment
	ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error)
}

// abilityStacking is what putting an activated ability on the stack and recording its choices and activation asks (602.2a, 602.5b, 606.3, 107.3a).
type abilityStacking interface {
	PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID
	Number() int
	SetLoyaltyActivatedTurn(id model.ObjectID, turn int)
	MarkActivated(id model.ObjectID, k cardtext.AbilityKey, turn int)
	SetChoices(id model.ObjectID, modes []int, targets [][]model.Target, division [][]int)
	SetX(id model.ObjectID, x int)
	SetPaid(id model.ObjectID, paid []model.ObjectID)
}

// costPaying is what paying an activated ability's costs and retaining priority asks (601.2h, 118.3, 117.3c).
type costPaying interface {
	PayCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int)
	RetainPriority()
}

// announcing is what having the player choose the modes, targets and divisions of an ability they activate, and what they name for its cost, asks (601.2b-d, 602.2b).
type announcing interface {
	ChooseX(p model.PlayerID, id model.ObjectID, values []int, least int) int
	Options(a model.Announcement, source model.ObjectID, you model.PlayerID, x int) choices.Options
	ChooseAnnounced(id model.ObjectID, o choices.Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool)
	AnnounceNamedToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID
	CheckTap(id model.ObjectID) error
}

// Perform activates the ability as [Activate] does, having the player choose X, the modes, targets and divisions and what they name for its cost
// (601.2b-d, 602.2b) if they may begin to activate it; one who may not is asked nothing, and the activation says why.
func Perform(g interface {
	abilityChecking
	restrictionReading
	ruleFinding
	costDetermining
	activationPayment
	abilityStacking
	costPaying
	xListing
	announcing
}, p model.PlayerID, id model.ObjectID, named model.AbilityID) error {
	ability := indexOf(g, id, named)
	a, key, activations, err := mayBegin(g, p, id, ability)
	if err != nil {
		return err
	}
	if a.Cost.Tap {
		if err := g.CheckTap(id); err != nil {
			return fmt.Errorf("activating an ability of %s: %w", g.Name(id), payment.Refused(err)) // 602.5a: it can't begin to be activated
		}
	}
	var announced spellcast.Announced
	announced.X = g.ChooseX(p, id, payableX(g, p, id, a, key, &activations), 0)
	announcement := a.Announcement(nil)
	modes, targets, division, ok := g.ChooseAnnounced(id, g.Options(announcement, id, p, announced.X), p)
	if ok {
		if announcement.Modal {
			announced.Modes = modes
		}
		announced.Targets, announced.Division = targets, division
		cost := activations.Payable(activations.Cost(g, id, a, announced.X), id)
		announced.Paid = g.AnnounceNamedToPay(p, id, cost, announced.X)
	}
	return Activate(g, p, id, ability, announced)
}

// Activate has player p activate the activated ability of the index, among the abilities of an object they control or, it having no controller, own (602.2),
// in a zone the ability functions in (113.6), with what they announce for it,
// its modes, the value of X, its targets and their divisions (601.2b-d, 602.2b), announced before its total cost is determined (601.2f): the ability goes on the stack as an object that isn't a card (602.2a),
// they pay its cost (601.2h), and they receive priority again (117.3c).
func Activate(g interface {
	abilityChecking
	restrictionReading
	ruleFinding
	costDetermining
	activationPayment
	abilityStacking
	costPaying
}, p model.PlayerID, id model.ObjectID, ability int, announced spellcast.Announced) error {
	a, key, activations, err := mayBegin(g, p, id, ability)
	if err != nil {
		return err
	}
	if !a.Cost.LegalX(announced.X) {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), rules.ErrIllegalX) // 601.2b, 107.1b, 107.3
	}
	if announced.Times != 0 {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), rules.ErrIllegalTimes) // 702.33c: it is a spell's cost
	}
	modes, err := g.Announce(id, a, announced.X, announced.Modes, announced.Targets, announced.Division, p)
	if err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err) // 602.2b, 601.2b-d
	}
	announced.Modes = modes
	// 601.2f: the total cost, determined once the modes, X and targets are announced, is the activation cost with what the rules in force add and take.
	// Its hybrid and Phyrexian mana symbols are announced with them (601.2b).
	cost := activations.Payable(activations.Cost(g, id, a, announced.X), id).Naming(announced.Paid) // 609.4b: how they may spend mana to pay it; 602.2b: what they name to pay it with
	if err := g.CheckAffordable(p, id, cost, announced.X); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), payment.Refused(err)) // 601.2g-h
	}
	cost = g.AnnounceCounters(p, id, cost) // the counters it removes are named as the ability is activated (602.2b)
	cost, err = g.ReadyProposal(p, id, cost, announced.X)
	if err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), payment.Refused(err)) // 601.2g-h
	}
	putOnStack(g, p, id, a, key, cost, announced)
	return nil
}

// mayBegin returns the ability player p would activate and the rules about their activations, or why they may not begin to activate it (602.1-602.5, 113.6, 117.1b).
func mayBegin(g interface {
	abilityChecking
	restrictionReading
	ruleFinding
	lazyReading
}, p model.PlayerID, id model.ObjectID, ability int) (*cardtext.ActivatedDef, cardtext.AbilityKey, RuleSet, error) {
	var none cardtext.AbilityKey
	if err := g.CheckInGame(p); err != nil {
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", g.Label(id), err)
	}
	if !g.HasPriority(p) {
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", g.Label(id), rules.ErrNoPriority) // 602.2, 117.1b
	}
	if !isTheirs(g, p, id) {
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", g.Label(id), rules.ErrNoSuchPermanent)
	}
	a, key := activatedAt(g.Characteristics(id), ability)
	if a == nil { // 602.1, 605.3b
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrNoActivatedAbility)
	}
	if !a.Zones.Has(g.Zone(id)) {
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrNotFunctioning) // 113.6
	}
	activations := RulesFor(g, g.RulesEffects(), p) // one walk, shared by these checks and the cost
	if err := mayActivate(g, p, id, a, key, &activations); err != nil {
		return nil, none, RuleSet{}, fmt.Errorf("activating an ability of %s: %w", g.Name(id), err)
	}
	return a, key, activations, nil
}

// putOnStack puts the ability of the object player p activates on the stack (602.2a), with the targets they chose (601.2c), and has them pay its cost (601.2h);
// they then receive priority again (117.3c). The object is its source, which has it, granted or not (113.7).
func putOnStack(g interface {
	abilityStacking
	costPaying
}, p model.PlayerID, source model.ObjectID, a *cardtext.ActivatedDef, key cardtext.AbilityKey,
	cost payment.Payment, announced spellcast.Announced,
) {
	// TODO(#434): reveal a card whose ability is activated from a hidden zone (602.2a), once the engine shows the cards revealed (#113).
	id := g.PutAbility(source, a, p)
	if a.Loyalty {
		g.SetLoyaltyActivatedTurn(source, g.Number()) // 606.3
	}
	if a.OncePerTurn {
		g.MarkActivated(source, key, g.Number()) // 602.5b
	}
	g.SetChoices(id, announced.Modes, announced.Targets, announced.Division)
	g.SetX(id, announced.X) // 107.3a
	g.SetPaid(id, announced.Paid)
	g.PayCost(p, source, cost, announced.X)
	g.RetainPriority()
}

// mayActivate returns why player p may not begin to activate the ability of the object now, priority aside: it isn't theirs (602.2), or a restriction
// on its use or a rule in force forbids it (602.5).
func mayActivate(g interface {
	abilityHolding
	restrictionReading
	lazyReading
}, p model.PlayerID, id model.ObjectID, a *cardtext.ActivatedDef, key cardtext.AbilityKey, activations *RuleSet,
) error {
	if !isTheirs(g, p, id) {
		return rules.ErrNoSuchPermanent
	}
	if err := Restriction(g, p, id, a, key); err != nil {
		return err
	}
	if !activations.Allows(g, id, a.Loyalty) {
		return rules.ErrCantActivate // 602.5, 101.2: its restriction allows it and a rule prohibits it
	}
	return nil
}

// isTheirs reports whether the object is one player p may activate abilities of (602.2): it exists and they control it, which for a card outside the battlefield
// and the stack is owning it (108.4a). A phased-out permanent isn't one (702.26b): no ability functions in its zone, but the refusal is that there is no such permanent.
func isTheirs(g abilityHolding, p model.PlayerID, id model.ObjectID) bool {
	return g.Exists(id) && !g.IsPhasedOut(id) && g.Controller(id) == p
}

// listing is what listing what can be chosen for an ability a player would activate asks.
type listing interface {
	Exists(id model.ObjectID) bool
	Zone(id model.ObjectID) model.Zone
	Characteristics(id model.ObjectID) layers.Characteristics
	Options(a model.Announcement, source model.ObjectID, you model.PlayerID, x int) choices.Options // the modes and their legal targets
}

// Options returns what player p can choose as they activate the ability of the object, whatever the moment (601.2b-d, 602.2b): none for an ID
// no object has or an ability that isn't an activated ability it has that functions where it is.
func Options(g interface {
	listing
	ruleFinding
	costDetermining
	xListing
	abilityHolding
	restrictionReading
	NameableToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID
}, p model.PlayerID, id model.ObjectID, named model.AbilityID, announced spellcast.Announced,
) choices.Options {
	if !g.Exists(id) {
		return choices.Options{}
	}
	a, key := activatedAt(g.Characteristics(id), indexOf(g, id, named))
	if a == nil || !a.Zones.Has(g.Zone(id)) {
		return choices.Options{}
	}
	o := g.Options(a.Announcement(nil), id, p, announced.X)
	activations := RulesFor(g, g.RulesEffects(), p)
	// What they may name to pay, as the rules in force make the total cost with the X announced (paying.NameableToPay, 602.2b, 601.2f).
	o.Paid = g.NameableToPay(p, id, activations.Payable(activations.Cost(g, id, a, announced.X), id), announced.X)
	o.X = payableX(g, p, id, a, key, &activations)
	return o
}

// indexOf returns the place among the abilities of the object, as they are now, of the one named (113.2c): -1 if it has it no longer, or there is no such object.
func indexOf(g interface {
	Exists(id model.ObjectID) bool
	Characteristics(id model.ObjectID) layers.Characteristics
}, id model.ObjectID, named model.AbilityID,
) int {
	if !g.Exists(id) {
		return -1
	}
	c := g.Characteristics(id)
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

// xListing is what listing the values of X a player can pay for an ability asks (601.2f-h).
type xListing interface {
	AffordingUpTo(p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int)
	PayableLife(p model.PlayerID) int
}

// payableX returns the values of X, ascending, that player p can pay for activating the ability of the source, as the rules in force make its total cost (602.2b, 601.2f-h);
// none if they may not begin to activate it now ([mayActivate]).
func payableX(g interface {
	abilityHolding
	restrictionReading
	costDetermining
	xListing
}, p model.PlayerID, source model.ObjectID, a *cardtext.ActivatedDef, key cardtext.AbilityKey, activations *RuleSet,
) []int {
	if !a.Cost.HasX() || mayActivate(g, p, source, a, key, activations) != nil {
		return nil
	}
	affords, mana := g.AffordingUpTo(p)
	ceiling := pricing.XCeiling(a.Cost, mana, activations.reductions(g, source, a), g.PayableLife(p))
	return pricing.PayableValues(pricing.XValues{}, ceiling, func(x int) bool {
		return affords(source, activations.Payable(activations.Cost(g, source, a, x), source), x)
	})
}
