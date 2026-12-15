package engine

import (
	"iter"
	"math"
	"slices"

	"mtg-engine/model"
)

// Costs are checked, announced and paid for spells, abilities and effects (118, 601.2g-h, 602.2b).
// The mechanic keeps nothing: what it changes is the players', the objects' and the counters'.
// It asks the game for each thing that is another's, through the interfaces below.

// costSighting is what having a source and its controller match objects against a filter asks.
type costSighting interface {
	Matcher(source ObjectID, you PlayerID) func(*ObjectFilter, ObjectID) bool
}

// costBoard is what reading the battlefield and who controls each permanent asks.
type costBoard interface {
	Battlefield() []ObjectID
	Controller(id ObjectID) PlayerID
}

// costChoosing is what having a player make a choice while paying a cost asks.
type costChoosing interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	Choose(c Choice) []Option
}

// costBracketing is how actions that happen at once while paying a cost are bracketed (603.2, 601.2h).
type costBracketing interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	BeginSimultaneous()
	EndSimultaneous()
}

// counterReading is what reading the counters on an object asks (122.1).
type counterReading interface {
	CountersOn(id ObjectID) model.Counters
}

// playerFunds is what reading a player's mana pool and payable life asks (118.3, 119.4, 119.8).
type playerFunds interface {
	Pool(p PlayerID) Mana
	PayableLife(p PlayerID) int
}

// costChoosables is what checking whether a spell's additional cost that chooses has a matching object asks (118.8).
type costChoosables interface {
	Choosable(p PlayerID, id ObjectID, c Cost) iter.Seq[ObjectID]
}

// costCounterChecking is what checking whether counters can be put on a permanent as a cost asks (614.17b).
type costCounterChecking interface {
	Puttable(p model.ProposedCounters) model.Counters
}

// costTapping is what tapping or untapping a permanent as a cost or mana ability asks (107.5, 605.3b).
type costTapping interface {
	SetTapped(id ObjectID, tapped bool)
}

// sacrificeListing is what finding the permanents a player may sacrifice as a cost asks (701.21a).
type sacrificeListing interface {
	costBoard
	costSighting
}

// tapCandidateListing is what finding the untapped permanents a player may tap, or checking named cost permanents, asks (118.3).
type tapCandidateListing interface {
	sacrificeListing
	Tapped(id ObjectID) bool
}

// countersAmongListing is what listing the counters a cost may remove from among matching permanents asks (118.3).
type countersAmongListing interface {
	Battlefield() []ObjectID
	costSighting
	counterReading
}

// counterAnnouncing is what having a player name the counters a cost removes asks (602.2b).
type counterAnnouncing interface {
	countersAmongListing
	costChoosing
}

// chosenCounterRemoving is what removing the counters chosen for a cost all at once asks (122.1, 603.10a).
type chosenCounterRemoving interface {
	costBracketing
	RemoveCounters(id ObjectID, kind CounterKind, n int)
}

// costSacrificing is what sacrificing permanents all at once as a cost asks (701.21a, 601.2h).
type costSacrificing interface {
	costBracketing
	Sacrifice(id ObjectID) model.LeftZone
}

// lifePayment is what an optional payment of life ("you may pay N life") asks (118.12, 119.4, 119.8).
type lifePayment interface {
	InGame(p PlayerID) bool
	PayableLife(p PlayerID) int
	LoseLife(p PlayerID, n int)
	costChoosing
}

// manaPayment is what paying a mana cost from a player's mana pool asks (118.3a).
type manaPayment interface {
	Pool(p PlayerID) Mana
	SpendMana(p PlayerID, m Mana)
	costChoosing
}

// costChecking is what checking whether a player can pay a cost asks (601.2h).
type costChecking interface {
	tapChecking
	playerFunds
	costCounterChecking
	countersAmongListing
}

// costAffording is what checking whether a player could pay a cost, including named permanents and additional choices, asks (118.3, 118.8).
type costAffording interface {
	costChecking
	tapCandidateListing
	costChoosables
}

// costPaying is what paying a cost asks (601.2h).
type costPaying interface {
	manaPayment
	costTapping
	LoseLife(p PlayerID, n int)
	PutCountersOn(putter PlayerID, id ObjectID, c model.Counters)
	chosenCounterRemoving
	costSacrificing
}

// costs is the checking, announcing and paying of costs.
type costs struct{}

// canAfford reports whether player p could pay the cost of the object, with X at x: that there is something to tap, sacrifice or choose for what the cost has them name (118.3, 118.8),
// as many to sacrifice as it has them, and the mana in their pool and that of the sources, which they could tap for mana first,
// except the object itself when the cost taps it (see [withoutTapped]): the one payment [mana.payWithManaAbilities] makes.
func (c costs) canAfford(g costAffording, p PlayerID, id ObjectID, pay payment, x int, sources []manaSource) bool {
	if pay.TapUntapped != nil && len(c.tapCandidates(g, p, id, pay.Cost)) == 0 {
		return false
	}
	if n := 0; pay.SacrificeN.N > 0 {
		for range c.sacrificable(g, p, id, pay.Cost) {
			if n++; n == pay.SacrificeN.N {
				break
			}
		}
		if n < pay.SacrificeN.N {
			return false
		}
	}
	sources = withoutTapped(sources, id, pay.Cost) // the payment never taps what its cost taps
	if c.checkCost(g, p, id, pay, x, sources) != nil {
		return false
	}
	if pay.Choose == nil {
		return true
	}
	for range g.Choosable(p, id, pay.Cost) { // a spell's additional cost that chooses needs something to choose (118.8, 601.2b); it comes last, as it allocates the view the filter reads
		return true
	}
	return false
}

// checkNamed returns why what player p names as the cost of the source's ability, in paid, isn't legal, if it isn't ([ErrIllegalPaid]): one untapped permanent they control that
// matches, for a cost that has them tap one, as many different permanents they control that match as the cost has them sacrifice, and nothing for another cost.
func (c costs) checkNamed(g tapCandidateListing, p PlayerID, source ObjectID, cost Cost, paid []ObjectID) error {
	switch {
	case cost.TapUntapped != nil:
		if len(paid) != 1 || !slices.Contains(c.tapCandidates(g, p, source, cost), paid[0]) {
			return ErrIllegalPaid
		}
	case cost.SacrificeN.N > 0:
		candidates := c.sacrificeCandidates(g, p, source, cost)
		distinct := len(slices.Compact(slices.Sorted(slices.Values(paid)))) == len(paid)
		if len(paid) != cost.SacrificeN.N || !distinct || slices.ContainsFunc(paid, func(id ObjectID) bool { return !slices.Contains(candidates, id) }) {
			return ErrIllegalPaid
		}
	case len(paid) != 0:
		return ErrIllegalPaid
	}
	return nil
}

// tapCandidates returns the untapped permanents player p controls that match what the cost has them tap (118.3), for the ability of the source; none for a cost that taps none.
func (costs) tapCandidates(g tapCandidateListing, p PlayerID, source ObjectID, cost Cost) []ObjectID {
	if cost.TapUntapped == nil {
		return nil
	}
	matches := g.Matcher(source, p)
	var out []ObjectID
	for _, id := range g.Battlefield() {
		if g.Controller(id) == p && !g.Tapped(id) && matches(cost.TapUntapped, id) {
			out = append(out, id)
		}
	}
	return out
}

// sacrificeCandidates returns the permanents player p controls that match what the cost has them sacrifice (701.21a), for the ability of the source; none for a cost that sacrifices none.
func (c costs) sacrificeCandidates(g sacrificeListing, p PlayerID, source ObjectID, cost Cost) []ObjectID {
	return slices.Collect(c.sacrificable(g, p, source, cost))
}

// sacrificable yields the permanents player p controls that match what the cost has them sacrifice (701.21a), for the ability of the source; none for a cost that sacrifices none.
// It is a sequence so that [costs.canAfford], which needs only some of them, builds no slice of them.
func (costs) sacrificable(g sacrificeListing, p PlayerID, source ObjectID, cost Cost) iter.Seq[ObjectID] {
	return func(yield func(ObjectID) bool) {
		if cost.SacrificeN.N == 0 {
			return
		}
		matches := g.Matcher(source, p)
		for _, id := range g.Battlefield() {
			if g.Controller(id) == p && matches(cost.SacrificeN.Filter, id) && !yield(id) {
				return
			}
		}
	}
}

// checkCostAtStage returns what [costs.checkCost] refuses the cost with, as a [CastError] at the stage of casting it is refused at.
func (c costs) checkCostAtStage(g costChecking, p PlayerID, id ObjectID, pay payment, x int, sources []manaSource) error {
	if err := c.checkCost(g, p, id, pay, x, sources); err != nil {
		return refused(costStage(err), err)
	}
	return nil
}

// checkCost returns why player p can't pay the cost, with the value x announced for X, if they can't (601.2h: unpayable costs can't be paid):
// X is illegal (107.1b, 107.3), or a part of it can't be paid. The object is what it is the cost of: the permanent whose activated ability it is, or the spell.
// The mana is paid from their pool and the mana abilities of the sources, which the game would activate for them (601.2g): none once they have activated those they chose.
func (c costs) checkCost(g costChecking, p PlayerID, id ObjectID, pay payment, x int, sources []manaSource) error {
	if !legalX(pay.Cost, x) {
		return ErrIllegalX // 107.1b, 107.3
	}
	if pay.Tap {
		if err := (mana{}).checkTap(g, id); err != nil {
			return err // 107.5, 302.6, 602.5a
		}
	}
	pool := g.Pool(p)
	if !canPayPhyrexian(pool, pay, x, math.MaxInt, sources) { // with life enough to pay it all
		return ErrNotEnoughMana // 118.3
	}
	if pay.paysLife(x) && !canPayPhyrexian(pool, pay, x, g.PayableLife(p), sources) {
		return ErrNotEnoughLife // 119.4, 119.8, 107.4f
	}
	if rc := pay.RemoveCounters; rc.N > 0 && g.CountersOn(id).Of(rc.Kind) < rc.N {
		return ErrNotEnoughCounters // 118.3
	}
	if pc := pay.PutCounters; pc.N > 0 && g.Puttable(model.ProposedCounters{Putter: p, Object: id, Counters: model.CountersOf(pc.Kind, pc.N)}).IsZero() {
		return ErrCantPutCounters // 614.17b, 601.2h: counters no rule lets be put can't be put as a cost
	}
	if ra := pay.RemoveCountersAmong; ra.N > 0 {
		available := c.countersAmong(g, p, id, ra)
		if len(available) < ra.N {
			return ErrNotEnoughCounters // 118.3
		}
		if !hasEach(available, pay.removed) {
			return ErrNotEnoughCounters // 601.2h: a counter it named is gone, with its permanent or otherwise
		}
	}
	return nil
}

// announceCounters has player p name the counters the cost removes from among the permanents (602.2b, 601.2b): it returns the payment with them. If there are fewer than the cost
// has them remove, it is returned as it is, which [costs.checkCost] refuses (118.3).
func (c costs) announceCounters(g counterAnnouncing, p PlayerID, id ObjectID, pay payment) payment {
	ra := pay.RemoveCountersAmong
	if ra.N == 0 {
		return pay
	}
	options := c.countersAmong(g, p, id, ra)
	if len(options) < ra.N {
		return pay
	}
	pay.removed = g.Choose(Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionRemoveCounters}, Options: options, Least: ra.N, Most: ra.N})
	return pay
}

// countersAmong returns the counters on the permanents that match what the cost has player p remove them from, for the ability of the source (118.3), one option for each counter
// that is on them, which is every counter they could name.
func (c costs) countersAmong(g countersAmongListing, p PlayerID, source ObjectID, cost model.CountersAmongCost) []Option {
	matches := g.Matcher(source, p)
	var ids []ObjectID
	for _, id := range g.Battlefield() {
		if matches(cost.Filter, id) {
			ids = append(ids, id)
		}
	}
	return c.counterOptions(g, ids...)
}

// counterOptions returns one option of [OptionKindCounter] for each counter on the objects.
func (costs) counterOptions(g counterReading, ids ...ObjectID) []Option {
	var options []Option
	for _, id := range ids {
		for kind, n := range g.CountersOn(id).All() {
			for range n {
				options = append(options, Option{Kind: OptionKindCounter, Object: id, Counter: kind})
			}
		}
	}
	return options
}

// payCost has player p pay the cost, which [costs.checkCost] says they can, with the value x announced for X (601.2h).
// The object is what it is the cost of: the permanent whose activated ability it is, or the spell.
func (c costs) payCost(g costPaying, p PlayerID, id ObjectID, pay payment, x int) {
	c.pay(g, p, id, pay.Mana.WithX(x))
	if pay.Tap {
		g.SetTapped(id, true)
	}
	g.LoseLife(p, pay.life(x)) // 119.4: paying life is losing it
	if rc := pay.RemoveCounters; rc.N > 0 {
		g.RemoveCounters(id, rc.Kind, rc.N)
	}
	if pc := pay.PutCounters; pc.N > 0 {
		g.PutCountersOn(p, id, model.CountersOf(pc.Kind, pc.N)) // 606.4: its controller puts them
	}
	c.removeChosenCounters(g, pay.removed)
	if pay.SacrificeSelf {
		c.sacrificeAsCost(g, id)
	}
}

// pay has player p pay the cost from their mana pool, which can pay it (118.3a): each symbol with mana of its own type, the generic part with the mana they choose.
// The object is what it is the cost of.
func (costs) pay(g manaPayment, p PlayerID, id ObjectID, cost ManaCost) {
	g.SpendMana(p, cost.Symbols)
	if cost.Generic == 0 {
		return
	}
	c := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPayMana}, Least: cost.Generic, Most: cost.Generic}
	pool := g.Pool(p)
	for _, color := range [...]Color{ColorColorless, ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
		c.Options = append(c.Options, slices.Repeat([]Option{{Kind: OptionKindMana, Color: color}}, pool[color])...)
	}
	var generic Mana
	for _, o := range g.Choose(c) {
		generic[o.Color]++
	}
	g.SpendMana(p, generic)
}

// removeChosenCounters removes the counters of the options, one each, all at once (122.1, 603.10a).
func (costs) removeChosenCounters(g chosenCounterRemoving, options []Option) {
	g.BeginSimultaneous()
	for _, o := range options {
		g.RemoveCounters(o.Object, o.Counter, 1)
	}
	g.EndSimultaneous()
}

// sacrificeAsCost has the permanents sacrificed all at once as a cost is paid (701.21a, 601.2h): the one path of "Sacrifice [this]", of a mana ability's, and of "Sacrifice N [filter]".
func (costs) sacrificeAsCost(g costSacrificing, ids ...ObjectID) {
	g.BeginSimultaneous()
	for _, id := range ids {
		g.Sacrifice(id)
	}
	g.EndSimultaneous()
}

// mayPayLife has the player pay n life if they choose to, "you may pay [n] life", the choice being about the object, and reports whether they do (118.12):
// they can't choose to if they have left the game (800.4f), if they have less life (119.4), or if they can't lose life (119.8). Every optional payment of life
// a spell, an ability or a replacement effect asks for goes through it; a cost's goes through the payment of costs.
func (costs) mayPayLife(g lifePayment, p PlayerID, n int, about ObjectID) bool {
	if n < 0 || !g.InGame(p) || g.PayableLife(p) < n {
		return false
	}
	c := Choice{Player: p, Object: about, Purpose: model.Purpose{Action: model.ActionPayLife}, Options: []Option{{Kind: OptionKindDo}}, Most: 1}
	if len(g.Choose(c)) == 0 {
		return false
	}
	g.LoseLife(p, n) // 119.4
	return true
}
