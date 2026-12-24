package engine

import (
	"fmt"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/pricing"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Activation handles activating non-mana activated abilities, of permanents and of cards and emblems in other zones (602, 606.3, 113.6), and playing lands as a special action (116.2a, 305.1).
// The mechanic keeps nothing: what it changes is the objects', the players', the turn's and the zone changes'.
// It asks the game for each thing that is another's, through the interfaces below.

// ruleViews is what collecting the rules in force of one kind asks (613.11).
type ruleViews interface {
	View(source model.ObjectID, you model.PlayerID) model.View
}

// activationLazyReading is what reading an object as a scope sees it, once per object, asks (602.5, 602.2b).
type activationLazyReading interface {
	Lazy(id model.ObjectID) rules.LazyObject
}

// activationRuleBuilding is what collecting the rules in force about activating abilities from effects asks (602.5, 602.2b, 609.4b).
type activationRuleBuilding interface {
	ruleViews
	Active() model.PlayerID
}

// activationRuleFinding is what walking the rules in force and collecting those about activating abilities asks (602.5, 602.2b).
type activationRuleFinding interface {
	activationRuleBuilding
	RulesEffects() []rules.Effect
}

// abilityHolding is what checking that a player may activate an ability of an object asks: that it is theirs, as its controller or, having none, its owner (602.2, 108.4a).
type abilityHolding interface {
	Exists(id model.ObjectID) bool
	IsPhasedOut(id model.ObjectID) bool
	Controller(id model.ObjectID) model.PlayerID
}

// activationTiming is what checking sorcery-speed and once-per-turn loyalty timing asks (602.5d, 606.3).
type activationTiming interface {
	CanActAtSorcerySpeed(p model.PlayerID) bool
	LoyaltyActivatedTurn(id model.ObjectID) int
	Number() int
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

// abilityStacking is what putting an activated ability on the stack and recording its choices and loyalty activation asks (602.2a, 606.3, 107.3a).
type abilityStacking interface {
	PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID
	Number() int
	SetLoyaltyActivatedTurn(id model.ObjectID, turn int)
	SetChoices(id model.ObjectID, modes []int, targets [][]model.Target, division [][]int)
	SetX(id model.ObjectID, x int)
	SetPaid(id model.ObjectID, paid []model.ObjectID)
}

// activationCostPaying is what paying an activated ability's costs and retaining priority asks (601.2h, 118.3, 117.3c).
type activationCostPaying interface {
	PayCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int)
	RetainPriority()
}

// landFaceChecking is what checking whether a card has a face that is a land asks (305.1, 712.9).
type landFaceChecking interface {
	FormsFrom(id model.ObjectID) []model.Form // the forms it may be cast in from the zone it is in (601.3e)
	Zone(id model.ObjectID) model.Zone
	CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics
	Controller(id model.ObjectID) model.PlayerID
}

// landCounting is what comparing the number of lands a player can play this turn with the number they have played asks (305.2a).
type landCounting interface {
	ruleViews
	LandsPlayed(p model.PlayerID) int
}

// landPlaying is what validating and performing the special action of playing a land asks (116.2a, 305.1, 117.3c).
type landPlaying interface {
	CheckInGame(p model.PlayerID) error
	HasPriority(p model.PlayerID) bool
	CanActAtSorcerySpeed(p model.PlayerID) bool
	PlayedLand(p model.PlayerID)
	Move(m objects.ZoneChange) model.LeftZone
	RetainPriority()
	Label(id model.ObjectID) string
	Name(id model.ObjectID) string
}

// landPermitting is what asking whether a rule in force lets a player play a face of a card as a land asks (116.2a, 305.1).
type landPermitting interface {
	MayPlayLand(p model.PlayerID, id model.ObjectID, face model.Form, effects []rules.Effect) bool
}

// activationAnnouncing is what having the player choose the modes, targets and divisions of an ability they activate, and what they name for its cost, asks (601.2b-d, 602.2b).
type activationAnnouncing interface {
	choiceAsking
	Options(a model.Announcement, source model.ObjectID, you model.PlayerID, x int) Options
	ChooseAnnounced(id model.ObjectID, o Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool)
	AnnounceNamedToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID
	CheckTap(id model.ObjectID) error
}

// activation is the activation of non-mana activated abilities and the special action of playing a land.
type activation struct{}

// performActivation activates the ability as [activation.activateAbility] does, having the player choose X, the modes, targets and divisions and what they name for its cost
// (601.2b-d, 602.2b) if they may begin to activate it; one who may not is asked nothing, and the activation says why.
func (act activation) performActivation(g interface {
	abilityChecking
	activationTiming
	activationRuleFinding
	activationLazyReading
	activationPayment
	abilityStacking
	activationCostPaying
	activationXListing
	activationAnnouncing
}, p model.PlayerID, id model.ObjectID, ability int) error {
	a, activations, err := act.mayBegin(g, p, id, ability)
	if err != nil {
		return err
	}
	if a.Cost.Tap {
		if err := g.CheckTap(id); err != nil {
			return fmt.Errorf("activating an ability of %s: %w", g.Name(id), payment.Refused(err)) // 602.5a: it can't begin to be activated
		}
	}
	var announced spellcast.Announced
	announced.X = chooseX(g, p, id, act.payableX(g, p, id, a, &activations), 0)
	announcement := a.Announcement(nil)
	modes, targets, division, ok := g.ChooseAnnounced(id, g.Options(announcement, id, p, announced.X), p)
	if ok {
		if announcement.Modal {
			announced.Modes = modes
		}
		announced.Targets, announced.Division = targets, division
		cost := activations.payable(activations.cost(g, id, a, announced.X))
		announced.Paid = g.AnnounceNamedToPay(p, id, cost, announced.X)
	}
	return act.activateAbility(g, p, id, ability, announced)
}

// activateAbility has player p activate the activated ability of the index, among the abilities of an object they control or, it having no controller, own (602.2),
// in a zone the ability functions in (113.6), with what they announce for it,
// its modes, the value of X, its targets and their divisions (601.2b-d, 602.2b), announced before its total cost is determined (601.2f): the ability goes on the stack as an object that isn't a card (602.2a),
// they pay its cost (601.2h), and they receive priority again (117.3c).
func (act activation) activateAbility(g interface {
	abilityChecking
	activationTiming
	activationRuleFinding
	activationLazyReading
	activationPayment
	abilityStacking
	activationCostPaying
}, p model.PlayerID, id model.ObjectID, ability int, announced spellcast.Announced) error {
	a, activations, err := act.mayBegin(g, p, id, ability)
	if err != nil {
		return err
	}
	if !cardtext.LegalX(a.Cost, announced.X) {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrIllegalX) // 601.2b, 107.1b, 107.3
	}
	modes, err := g.Announce(id, a, announced.X, announced.Modes, announced.Targets, announced.Division, p)
	if err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err) // 602.2b, 601.2b-d
	}
	announced.Modes = modes
	// 601.2f: the total cost, determined once the modes, X and targets are announced, is the activation cost with what the rules in force add and take.
	// Its hybrid and Phyrexian mana symbols are announced with them (601.2b).
	cost := activations.payable(activations.cost(g, id, a, announced.X)).Naming(announced.Paid) // 609.4b: how they may spend mana to pay it; 602.2b: what they name to pay it with
	if err := g.CheckAffordable(p, id, cost, announced.X); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), payment.Refused(err)) // 601.2g-h
	}
	cost = g.AnnounceCounters(p, id, cost) // the counters it removes are named as the ability is activated (602.2b)
	cost, err = g.ReadyProposal(p, id, cost, announced.X)
	if err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), payment.Refused(err)) // 601.2g-h
	}
	act.activate(g, p, id, a, cost, announced)
	return nil
}

// mayBegin returns the ability player p would activate and the rules about their activations, or why they may not begin to activate it (602.1-602.5, 113.6, 117.1b).
func (act activation) mayBegin(g interface {
	abilityChecking
	activationTiming
	activationRuleFinding
	activationLazyReading
}, p model.PlayerID, id model.ObjectID, ability int) (*cardtext.ActivatedDef, activationSet, error) {
	if err := g.CheckInGame(p); err != nil {
		return nil, activationSet{}, fmt.Errorf("activating an ability of %s: %w", g.Label(id), err)
	}
	if !g.HasPriority(p) {
		return nil, activationSet{}, fmt.Errorf("activating an ability of %s: %w", g.Label(id), ErrNoPriority) // 602.2, 117.1b
	}
	if !act.isTheirs(g, p, id) {
		return nil, activationSet{}, fmt.Errorf("activating an ability of %s: %w", g.Label(id), ErrNoSuchPermanent)
	}
	a := activatedAt(g.Characteristics(id), ability)
	if a == nil { // 602.1, 605.3b
		return nil, activationSet{}, fmt.Errorf("activating ability %d of %s: %w", ability, g.Name(id), ErrNoActivatedAbility)
	}
	if !a.Zones.Has(g.Zone(id)) {
		return nil, activationSet{}, fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrNotFunctioning) // 113.6
	}
	activations := act.activationRules(g, g.RulesEffects(), p) // one walk, shared by these checks and the cost
	if err := act.mayActivate(g, p, id, a, &activations); err != nil {
		return nil, activationSet{}, fmt.Errorf("activating an ability of %s: %w", g.Name(id), err)
	}
	return a, activations, nil
}

// activate puts the ability of the object player p activates on the stack (602.2a), with the targets they chose (601.2c), and has them pay its cost (601.2h);
// they then receive priority again (117.3c). The object is its source, which has it, granted or not (113.7).
func (activation) activate(g interface {
	abilityStacking
	activationCostPaying
}, p model.PlayerID, source model.ObjectID, a *cardtext.ActivatedDef, cost payment.Payment, announced spellcast.Announced) {
	// TODO(#434): reveal a card whose ability is activated from a hidden zone (602.2a), once the engine has reveals.
	id := g.PutAbility(source, a, p)
	if a.Loyalty {
		g.SetLoyaltyActivatedTurn(source, g.Number()) // 606.3
	}
	g.SetChoices(id, announced.Modes, announced.Targets, announced.Division)
	g.SetX(id, announced.X) // 107.3a
	g.SetPaid(id, announced.Paid)
	g.PayCost(p, source, cost, announced.X)
	g.RetainPriority()
}

// activationListing is what listing what can be chosen for an ability a player would activate asks.
type activationListing interface {
	Exists(id model.ObjectID) bool
	Zone(id model.ObjectID) model.Zone
	Characteristics(id model.ObjectID) layers.Characteristics
	Options(a model.Announcement, source model.ObjectID, you model.PlayerID, x int) Options // the modes and their legal targets
}

// activationOptions is [Game.ActivationOptions].
func (act activation) activationOptions(g interface {
	activationListing
	activationRuleFinding
	activationLazyReading
	activationXListing
	abilityHolding
	activationTiming
	NameableToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID
}, p model.PlayerID, id model.ObjectID, ability int, announced spellcast.Announced,
) Options {
	if !g.Exists(id) {
		return Options{}
	}
	a := activatedAt(g.Characteristics(id), ability)
	if a == nil || !a.Zones.Has(g.Zone(id)) {
		return Options{}
	}
	o := g.Options(a.Announcement(nil), id, p, announced.X)
	activations := act.activationRules(g, g.RulesEffects(), p)
	// What they may name to pay, as the rules in force make the total cost with the X announced ([paying.NameableToPay], 602.2b, 601.2f).
	o.Paid = g.NameableToPay(p, id, activations.payable(activations.cost(g, id, a, announced.X)), announced.X)
	o.X = act.payableX(g, p, id, a, &activations)
	return o
}

// activationXListing is what listing the values of X a player can pay for an ability asks (601.2f-h).
type activationXListing interface {
	AffordingUpTo(p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int)
	PayableLife(p model.PlayerID) int
}

// payableX returns the values of X, ascending, that player p can pay for activating the ability of the source, as the rules in force make its total cost (602.2b, 601.2f-h);
// none if they may not begin to activate it now ([activation.mayActivate]).
func (act activation) payableX(g interface {
	abilityHolding
	activationTiming
	activationLazyReading
	activationXListing
}, p model.PlayerID, source model.ObjectID, a *cardtext.ActivatedDef, activations *activationSet,
) []int {
	if !a.Cost.HasX() || act.mayActivate(g, p, source, a, activations) != nil {
		return nil
	}
	affords, mana := g.AffordingUpTo(p)
	ceiling := pricing.XCeiling(a.Cost, mana, activations.reductions(), g.PayableLife(p))
	return pricing.PayableValues(pricing.XValues{}, ceiling, func(x int) bool {
		return affords(source, activations.payable(activations.cost(g, source, a, x)), x)
	})
}

// mayActivate returns why player p may not begin to activate the ability of the object now, priority aside: it isn't theirs (602.2), or the timing
// or a rule in force forbids it (602.5).
func (act activation) mayActivate(g interface {
	abilityHolding
	activationTiming
	activationLazyReading
}, p model.PlayerID, id model.ObjectID, a *cardtext.ActivatedDef, activations *activationSet,
) error {
	switch {
	case !act.isTheirs(g, p, id):
		return ErrNoSuchPermanent
	case !act.canActivateNow(g, p, id, a):
		return ErrCantActivateNow // 602.5d, 606.3
	case !activations.allows(g, id):
		return ErrCantActivate // 602.5, 101.2: the timing allows it and a rule prohibits it
	}
	return nil
}

// isTheirs reports whether the object is one player p may activate abilities of (602.2): it exists and they control it, which for a card outside the battlefield
// and the stack is owning it (108.4a). A phased-out permanent isn't one (702.26b): no ability functions in its zone, but the refusal is that there is no such permanent.
func (activation) isTheirs(g abilityHolding, p model.PlayerID, id model.ObjectID) bool {
	return g.Exists(id) && !g.IsPhasedOut(id) && g.Controller(id) == p
}

// canActivateNow reports whether the timing lets player p activate the ability of the object: a sorcery-speed ability, only in a main phase of their turn with the stack empty (602.5d),
// and a loyalty ability too only if none of that permanent's loyalty abilities has been activated this turn (606.3).
func (activation) canActivateNow(g activationTiming, p model.PlayerID, id model.ObjectID, a *cardtext.ActivatedDef) bool {
	if (a.SorcerySpeed || a.Loyalty) && !g.CanActAtSorcerySpeed(p) {
		return false
	}
	return !a.Loyalty || g.LoyaltyActivatedTurn(id) != g.Number()
}

// allowance returns whether player p may activate an ability of an object now, as [activationSet.allows] says, for a caller that has no walk of the rules in force
// of its own: it makes the one, and each question reads the rules it collected (602.5, 605.3).
func (act activation) allowance(g interface {
	activationRuleFinding
	activationLazyReading
}, p model.PlayerID) func(model.ObjectID) bool {
	activations := act.activationRules(g, g.RulesEffects(), p)
	return func(source model.ObjectID) bool { return activations.allows(g, source) }
}

// activationRules returns the rules about activating abilities among the effects, for the activations of player p now.
func (activation) activationRules(g activationRuleBuilding, effects []rules.Effect, p model.PlayerID) activationSet {
	prohibitions := rules.Of[model.ActivationProhibition](g, effects)
	a := model.Activation{Player: p, Active: g.Active()}
	kept := prohibitions[:0]
	for i := range prohibitions {
		if r := &prohibitions[i]; r.Mod.Activations == nil || r.Mod.Activations(r.View, a) {
			kept = append(kept, *r)
		}
	}
	return activationSet{prohibitions: kept, costs: rules.Of[model.ActivationCostEffect](g, effects), spend: rules.Spending(rules.Of[model.SpendMana](g, effects), p)}
}

// playLand has player p play the face of the land card from the zone it is in as a special action (116.2a, 305.1, 712.9).
func (act activation) playLand(g interface {
	landPlaying
	landFaceChecking
	landPermitting
	landCounting
	RulesEffects() []rules.Effect
}, p model.PlayerID, id model.ObjectID, face model.Form) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("playing %s: %w", g.Label(id), err)
	}
	if !g.HasPriority(p) || !g.CanActAtSorcerySpeed(p) {
		return fmt.Errorf("playing %s: %w", g.Label(id), ErrCantPlayLandNow)
	}
	effects := g.RulesEffects()              // the one walk of the rules in force the call makes
	if !act.hasLandPlayLeft(g, effects, p) { // 305.2b
		return fmt.Errorf("playing %s: %w", g.Label(id), ErrLandAlreadyPlayed)
	}
	if !act.isLandFace(g, id, face) {
		return fmt.Errorf("playing %s: %w", g.Name(id), ErrNotALand)
	}
	if !g.MayPlayLand(p, id, face, effects) {
		return fmt.Errorf("playing %s: %w", g.Label(id), ErrNoPermissionToPlay)
	}
	g.PlayedLand(p)
	g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: p, Form: face}}) // it enters with the face up it was played as (712.9)
	g.RetainPriority()                                                                                                     // 117.3c: playing a land is a special action (116.2a)
	return nil
}

// normalLandPlays is the number of lands a player can play in a turn when no rule in force increases it (305.2).
const normalLandPlays = 1

// hasLandPlayLeft reports whether the number of lands player p can play this turn, one and those the rules about them among the effects add (305.2),
// is greater than the number they have already played this turn (305.2a, 305.2b).
func (activation) hasLandPlayLeft(g landCounting, effects []rules.Effect, p model.PlayerID) bool {
	n := normalLandPlays
	for _, r := range rules.Of[model.AdditionalLandPlays](g, effects) {
		if r.Mod.About(r.View, p) {
			n += r.Mod.N
		}
	}
	return n > g.LandsPlayed(p)
}

// isLandFace reports whether the card has that face, [model.FormNormal] for the front, which is a land; the object's own zone and owner aside.
func (activation) isLandFace(g landFaceChecking, id model.ObjectID, face model.Form) bool {
	return slices.Contains(g.FormsFrom(id), face) && g.CharacteristicsIn(id, layers.ObjectState{Zone: g.Zone(id), Form: face, Controller: g.Controller(id)}).Types.Has(model.CardTypeLand)
}

// activationSet is what the rules in force say of the activations of one player now, which a call that asks about activating collects once, from its one walk of the rules,
// and then asks of each object: whether the player may activate its abilities (602.5), what it costs them (602.2b), and how they may pay it (609.4b).
// It lives on the caller's stack, and the call doesn't outlive the game's state it read.
type activationSet struct {
	prohibitions []rules.Rule[model.ActivationProhibition] // those whose filter covers the player's activation now: who they keep from activating and when, which doesn't depend on the permanent
	costs        []rules.Rule[model.ActivationCostEffect]
	spend        model.SpendAsThough // how the player may spend mana to pay for an activation (609.4b)
	asked        rules.LazyObject    // the object last asked about, as a scope reads it, which every question about it shares
}

// allows reports whether the player may activate an ability of the source, a mana ability included (602.5, 605.3): no prohibition has the source in its scope.
// It says nothing of the timing (602.5d), which [activation.canActivateNow] does: 101.2 has the prohibition win where the timing allows.
func (r *activationSet) allows(g activationLazyReading, source model.ObjectID) bool {
	obj := r.about(g, source)
	for i := range r.prohibitions {
		if p := &r.prohibitions[i]; obj.CoveredBy(p.View, p.Scope) {
			return false
		}
	}
	return true
}

// cost returns the total cost of activating the ability of the source with the value x announced for X (602.2b, 601.2f): its cost, with what the cost effects in force that
// cover the source add and take (Suppression Field, Training Grounds), in the order [pricing.Changes] says, X being generic mana while they apply.
// TODO(#158): a mana ability's cost has no mana until then, so no effect changes it, and this is asked for a [cardtext.ActivatedDef] only.
func (r *activationSet) cost(g activationLazyReading, source model.ObjectID, a *cardtext.ActivatedDef, x int) Cost {
	var effects pricing.Changes
	obj := r.about(g, source)
	for i := range r.costs {
		if c := &r.costs[i]; obj.CoveredBy(c.View, c.Scope) {
			effects.Add(c.Mod.CostChange)
		}
	}
	if effects.None() {
		return a.Cost
	}
	cost := a.Cost
	cost.Mana = pricing.LeavingX(effects.Apply(pricing.CountingX(cost.Mana, x)), x)
	return cost
}

// reductions returns the most generic mana the cost effects in force, whichever sources they cover, may take off a cost (601.2f).
func (r *activationSet) reductions() int {
	n := 0
	for _, c := range r.costs {
		n += pricing.ReducedBy(c.Mod.CostChange)
	}
	return n
}

// about returns the source as a scope reads it, built once for as long as the questions are about it.
func (r *activationSet) about(g activationLazyReading, source model.ObjectID) *rules.LazyObject {
	if !r.asked.Is(source) {
		r.asked = g.Lazy(source)
	}
	return &r.asked
}

// payable returns the cost of an activation as the player pays it (601.2h, 602.2b): with the mana the rules in force about them let them spend (609.4b), Chromatic Orrery's.
// [Game.Actions], [Game.ActivationOptions] and [activation.activateAbility] all read it, so an activation listed as payable is one the player can pay.
func (r *activationSet) payable(c Cost) payment.Payment { return payment.Of(c, r.spend) }
