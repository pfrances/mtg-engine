package engine

import (
	"errors"
	"math"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Costs are checked, announced and paid for spells, abilities and effects (118, 601.2g-h, 602.2b).
// The mechanic keeps nothing: what it changes is the players', the objects' and the counters'.
// It asks the game for each thing that is another's, through the interfaces below.

// ErrNotEnoughMana is returned when a player casts a spell or activates an ability whose mana cost the mana in their pool and what their mana abilities add can't pay (118.3, 601.2g).
var ErrNotEnoughMana = errors.New("not enough mana to pay the cost")

// ErrNotEnoughLife is returned when a player activates an ability or casts a spell whose cost has them pay more life than their life total (119.4),
// or any life when a rule in force says they can't lose life (119.8).
var ErrNotEnoughLife = errors.New("not enough life to pay the cost")

// ErrNotEnoughCounters is returned when a player activates an ability whose cost removes more counters than the permanent has,
// or than there are among the permanents the cost names (118.3).
var ErrNotEnoughCounters = errors.New("not enough counters to pay the cost")

// ErrCantPutCounters is returned when a player activates an ability whose cost puts counters on its permanent, none of which a rule in force lets be put (614.17b, 601.2h).
var ErrCantPutCounters = errors.New("a rule in force keeps the counters the cost puts from being put")

// ErrIllegalPaid is returned when a player names for the cost of a spell or an ability something other than what it asks for: the permanent to tap, those to sacrifice or the object to choose,
// matching what its text says, or any for a cost that has them name none (118.3, 118.8, 601.2b, 602.2b).
var ErrIllegalPaid = errors.New("illegal object named for the cost")

// ErrTapped is returned when a {T} cost names a permanent that's already tapped (107.5).
var ErrTapped = errors.New("permanent is already tapped")

// ErrSummoningSick is returned when a player activates the {T} ability of a creature they haven't controlled continuously since their most recent turn began (302.6).
var ErrSummoningSick = errors.New("creature hasn't been under its controller's control since their most recent turn began")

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

// counterReading is what reading the counters on an object asks (122.1).
type counterReading interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	CountersOn(id ObjectID) model.Counters
}

// playerFunds is what reading a player's mana pool and payable life asks (118.3, 119.4, 119.8).
type playerFunds interface {
	Pool(p PlayerID) Mana
	PayableLife(p PlayerID) int
}

// costCounterChecking is what checking whether counters can be put on a permanent as a cost asks (614.17b).
type costCounterChecking interface {
	Puttable(p model.ProposedCounters) model.Counters
}

// costTapping is what tapping or untapping a permanent as a cost or mana ability asks (107.5, 605.3b).
type costTapping interface {
	SetTapped(id ObjectID, tapped bool)
}

// nameableListing is what listing what a player may name to pay a cost asks (118.3, 118.8, 701.21a).
type nameableListing interface {
	costBoard
	costSighting
	Exiled() []ObjectID
	Tapped(id ObjectID) bool
}

// countersAmongListing is what listing the counters a cost may remove from among matching permanents asks (118.3).
type countersAmongListing interface {
	Battlefield() []ObjectID
	costSighting
	CounterOptions(ids ...ObjectID) []Option
}

// counterAnnouncing is what having a player name the counters a cost removes asks (602.2b).
type counterAnnouncing interface {
	countersAmongListing
	costChoosing
}

// namedAnnouncing is what having a player name what a cost has them name asks (601.2b).
type namedAnnouncing interface {
	nameableListing
	costChoosing
}

// costCounterRemoving is what removing counters as a cost asks (118.3): those of a kind from the permanent, or those named from among several, all at once.
type costCounterRemoving interface {
	RemoveCounters(id ObjectID, kind CounterKind, n int)
	RemoveChosenCounters(chosen []Option)
}

// costSacrificing is what sacrificing permanents all at once as a cost asks (701.21a, 601.2h).
type costSacrificing interface {
	Sacrifice(ids ...ObjectID)
}

// lifePayment is what an optional payment of life ("you may pay N life") asks (118.12, 119.4, 119.8).
type lifePayment interface {
	InGame(p PlayerID) bool
	PayableLife(p PlayerID) int
	LoseLife(p PlayerID, n int)
	costChoosing
}

// effectManaPayment is what an optional payment of mana as a spell or ability resolves asks (118.12, 609.4b, 605.3a).
type effectManaPayment interface {
	InGame(p PlayerID) bool
	SpendAsThough(p PlayerID) model.SpendAsThough
	manaAbilitiesPaying
}

// manaPayment is what paying a mana cost from a player's mana pool asks (118.3a).
type manaPayment interface {
	Pool(p PlayerID) Mana
	SpendMana(p PlayerID, m Mana)
	costChoosing
}

// costChecking is what checking whether a player can pay a cost asks (601.2h).
type costChecking interface {
	nameableListing
	tapChecking
	playerFunds
	costCounterChecking
	counterReading
	countersAmongListing
}

// costPaying is what paying a cost asks (601.2h).
type costPaying interface {
	manaPayment
	costTapping
	LoseLife(p PlayerID, n int)
	PutCountersOn(putter PlayerID, id ObjectID, c model.Counters)
	costCounterRemoving
	costSacrificing
}

// costs is the checking, announcing and paying of costs.
type costs struct{}

// canAfford reports whether player p could pay the cost of the object, with X at x: that they could name what the cost has them name (118.3, 118.8), and then pay it all with the mana in their pool
// and that of the sources, which they could tap for mana first, except what the cost taps (see [withoutTapped]): the one payment [mana.readyProposal] makes.
func (c costs) canAfford(g costChecking, p PlayerID, id ObjectID, pay payment.Payment, x int, sources []manaSource) bool {
	cost := pay.Cost()
	nameable := c.nameable(g, p, id, cost)
	if cost.TapUntapped == nil { // whatever they sacrifice or choose, the rest of the cost is as payable
		return c.canPayNaming(g, p, id, pay, x, sources, nameable[:min(toName(cost), len(nameable))]...)
	}
	return slices.ContainsFunc(nameable, func(tapped ObjectID) bool { return c.canPayNaming(g, p, id, pay, x, sources, tapped) })
}

// nameableToPay returns what player p may name for the cost and then pay it, as [costs.canAfford] says: of the permanents to tap, those without whose mana they can pay the rest (118.3, 601.2g-h).
// What they sacrifice or choose leaves the rest of the cost as payable, so it is all they may name ([costs.nameable]).
func (c costs) nameableToPay(g affordabilityChecking, p PlayerID, id ObjectID, pay payment.Payment, x int) []ObjectID {
	cost := pay.Cost()
	nameable := c.nameable(g, p, id, cost)
	if cost.TapUntapped == nil {
		return nameable
	}
	sources := mana{}.manaAvailable(g, p)
	return slices.DeleteFunc(nameable, func(tapped ObjectID) bool { return !c.canPayNaming(g, p, id, pay, x, sources, tapped) })
}

// canPayNaming reports whether player p could pay the cost naming these for it, as [costs.canAfford] counts their mana.
func (c costs) canPayNaming(g costChecking, p PlayerID, id ObjectID, pay payment.Payment, x int, sources []manaSource, named ...ObjectID) bool {
	pay = pay.Naming(named)
	return c.checkCost(g, p, id, pay, x, withoutTapped(sources, id, pay)) == nil
}

// nameable returns what player p may name to pay the cost, of the ability of the source or of the source as a spell: the untapped permanents they control that match what they tap (118.3),
// the permanents they control that match what they sacrifice (701.21a), or the permanents and cards in exile that match what they choose (118.8); none for a cost that has them name nothing.
func (costs) nameable(g nameableListing, p PlayerID, source ObjectID, cost Cost) []ObjectID {
	among := g.Battlefield()
	var filter *ObjectFilter
	var pays func(id ObjectID) bool
	switch {
	case cost.TapUntapped != nil:
		filter = cost.TapUntapped
		pays = func(id ObjectID) bool { return g.Controller(id) == p && !g.Tapped(id) }
	case cost.SacrificeN.N > 0:
		filter = cost.SacrificeN.Filter
		pays = func(id ObjectID) bool { return g.Controller(id) == p }
	case cost.Choose != nil:
		among, filter = slices.Concat(among, g.Exiled()), cost.Choose
		pays = func(ObjectID) bool { return true } // nothing is paid with it
	default:
		return nil
	}
	if cost.TapUntapped != nil && cost.Tap || cost.SacrificeN.N > 0 && cost.SacrificeSelf { // 107.5, 118.3: the cost taps or sacrifices the source besides, and nothing is tapped or sacrificed twice
		among = slices.DeleteFunc(slices.Clone(among), func(id ObjectID) bool { return id == source })
	}
	matches := g.Matcher(source, p)
	var out []ObjectID
	for _, id := range among {
		if pays(id) && matches(filter, id) {
			out = append(out, id)
		}
	}
	return out
}

// checkCost returns why player p can't pay the cost, with the value x announced for X, if they can't (601.2h: unpayable costs can't be paid):
// X is illegal (107.1b, 107.3), or a part of it can't be paid. The object is what it is the cost of: the permanent whose activated ability it is, or the spell.
// The mana is paid from their pool and the mana abilities of the sources, which the game would activate for them (601.2g): none once they have activated those they chose.
func (c costs) checkCost(g costChecking, p PlayerID, id ObjectID, pay payment.Payment, x int, sources []manaSource) error {
	cost := pay.Cost()
	if !cardtext.LegalX(cost, x) {
		return ErrIllegalX // 107.1b, 107.3
	}
	if err := c.checkNamed(g, p, id, pay); err != nil {
		return err // 118.3, 118.8, 701.21a
	}
	if cost.Tap {
		if err := (mana{}).checkTap(g, id); err != nil {
			return err // 107.5, 302.6, 602.5a
		}
	}
	pool := g.Pool(p)
	if !canPayPhyrexian(pool, pay, x, math.MaxInt, sources) { // with life enough to pay it all
		return ErrNotEnoughMana // 118.3
	}
	if pay.PaysLife(x) && !canPayPhyrexian(pool, pay, x, g.PayableLife(p), sources) {
		return ErrNotEnoughLife // 119.4, 119.8, 107.4f
	}
	if rc := cost.RemoveCounters; rc.N > 0 && g.CountersOn(id).Of(rc.Kind) < rc.N {
		return ErrNotEnoughCounters // 118.3
	}
	if pc := cost.PutCounters; pc.N > 0 && g.Puttable(model.ProposedCounters{Putter: p, Object: id, Counters: model.CountersOf(pc.Kind, pc.N)}).IsZero() {
		return ErrCantPutCounters // 614.17b, 601.2h: counters no rule lets be put can't be put as a cost
	}
	if ra := cost.RemoveCountersAmong; ra.N > 0 {
		available := c.countersAmong(g, p, id, ra)
		if len(available) < ra.N {
			return ErrNotEnoughCounters // 118.3
		}
		if !hasEach(available, pay.Removed()) {
			return ErrNotEnoughCounters // 601.2h: a counter it named is gone, with its permanent or otherwise
		}
	}
	return nil
}

// hasEach reports whether the available options include every one of the wanted, each as many times as it is wanted.
func hasEach(available, wanted []Option) bool {
	left := slices.Clone(available)
	for _, w := range wanted {
		i := slices.Index(left, w)
		if i < 0 {
			return false
		}
		left = slices.Delete(left, i, i+1)
	}
	return true
}

// checkNamed returns [ErrIllegalPaid] unless what player p names to pay the cost is what it has them name: as many objects, all different, that they may name ([costs.nameable]).
func (c costs) checkNamed(g nameableListing, p PlayerID, id ObjectID, pay payment.Payment) error {
	cost, named := pay.Cost(), pay.Named()
	if len(named) != toName(cost) {
		return ErrIllegalPaid
	}
	nameable := c.nameable(g, p, id, cost)
	for i, o := range named {
		if !slices.Contains(nameable, o) || slices.Contains(named[:i], o) {
			return ErrIllegalPaid
		}
	}
	return nil
}

// announceNamed has player p name what the cost of the object has them name besides counters (601.2b), as the object resolving asks them to, and returns it: none if there isn't enough
// for them to name, which [costs.checkCost] refuses (118.3, 118.8).
func (c costs) announceNamed(g namedAnnouncing, p PlayerID, id ObjectID, cost Cost, resolving ObjectID) []ObjectID {
	n, nameable := toName(cost), c.nameable(g, p, id, cost)
	if n == 0 || len(nameable) < n {
		return nil
	}
	var purpose model.Purpose // none to choose an object, which pays nothing
	if cost.SacrificeN.N > 0 {
		purpose.Action = model.ActionSacrifice
	}
	var named []ObjectID
	for _, o := range g.Choose(Choice{Player: p, Object: resolving, Purpose: purpose, Options: choosing.ObjectOptions(nameable), Least: n, Most: n}) {
		named = append(named, o.Object)
	}
	return named
}

// announceCounters has player p name the counters the cost removes from among the permanents (602.2b, 601.2b): it returns the payment with them. If there are fewer than the cost
// has them remove, it is returned as it is, which [costs.checkCost] refuses (118.3).
func (c costs) announceCounters(g counterAnnouncing, p PlayerID, id ObjectID, pay payment.Payment) payment.Payment {
	ra := pay.Cost().RemoveCountersAmong
	if ra.N == 0 {
		return pay
	}
	options := c.countersAmong(g, p, id, ra)
	if len(options) < ra.N {
		return pay
	}
	return pay.Removing(g.Choose(Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionRemoveCounters}, Options: options, Least: ra.N, Most: ra.N}))
}

// countersAmong returns the counters on the permanents that match what the cost has player p remove them from, for the ability of the source (118.3), one option for each counter
// that is on them, which is every counter they could name.
func (costs) countersAmong(g countersAmongListing, p PlayerID, source ObjectID, cost model.CountersAmongCost) []Option {
	matches := g.Matcher(source, p)
	var ids []ObjectID
	for _, id := range g.Battlefield() {
		if matches(cost.Filter, id) {
			ids = append(ids, id)
		}
	}
	return g.CounterOptions(ids...)
}

// payCost has player p pay the cost, which [costs.checkCost] says they can, with the value x announced for X (601.2h): every part of it, in the order the engine picks, as the rules allow any.
// What is tapped is before anything leaves, and the permanents sacrificed leave last, at once: no part takes away what another is paid with.
// The object is what it is the cost of: the permanent whose activated ability it is, or the spell.
func (c costs) payCost(g costPaying, p PlayerID, id ObjectID, pay payment.Payment, x int) {
	cost := pay.Cost()
	c.payMana(g, p, id, cost.Mana.WithX(x))
	for _, tapped := range pay.Tapped(id) {
		g.SetTapped(tapped, true) // 107.5, 118.3
	}
	g.LoseLife(p, pay.Life(x)) // 119.4: paying life is losing it
	if rc := cost.RemoveCounters; rc.N > 0 {
		g.RemoveCounters(id, rc.Kind, rc.N)
	}
	if pc := cost.PutCounters; pc.N > 0 {
		g.PutCountersOn(p, id, model.CountersOf(pc.Kind, pc.N)) // 606.4: its controller puts them
	}
	g.RemoveChosenCounters(pay.Removed())
	g.Sacrifice(pay.Sacrificed(id)...) // 701.21a
}

// payMana has player p pay the cost from their mana pool, which can pay it (118.3a): each symbol with mana of its own type, the generic part with the mana they choose.
// The object is what it is the cost of.
func (costs) payMana(g manaPayment, p PlayerID, id ObjectID, cost ManaCost) {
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

// mayPayLife has the player pay n life if they choose to, "you may pay [n] life", the choice being about the object, and reports whether they do (118.12):
// they can't choose to if they have left the game (800.4f), if they have less life (119.4), or if they can't lose life (119.8). Every optional payment of life
// a spell, an ability or a replacement effect asks for goes through it; a cost's goes through the payment of costs.
func (c costs) mayPayLife(g lifePayment, p PlayerID, n int, about ObjectID) bool {
	if n < 0 || !g.InGame(p) || g.PayableLife(p) < n {
		return false
	}
	if !c.choosesTo(g, p, model.ActionPayLife, about) {
		return false
	}
	g.LoseLife(p, n) // 119.4
	return true
}

// mayPayMana has the player pay the mana cost, X being 0, if they choose to, as the spell or ability the choice is about resolves, "unless [that player] pays {3}", and reports whether
// they do (118.12, 118.12a): they can't choose to if they have left the game (800.4f), or if their pool and the mana abilities they can activate, the irreversible ones too, don't pay it (608.2d, 608.2g).
// They pay it as a cast does ([mana.readyPayment], [costs.payCost]), with the mana they may spend (609.4b), but nothing is undone: if they stop activating mana abilities before their pool pays it,
// they don't pay, and the mana they added stays in their pool (106.4).
func (c costs) mayPayMana(g effectManaPayment, p PlayerID, cost ManaCost, about ObjectID) bool {
	if !g.InGame(p) {
		return false
	}
	pay := payment.Of(Cost{Mana: cost}, g.SpendAsThough(p))
	if c.checkCost(g, p, about, pay, 0, mana{}.manaSources(g, p, paidForEffect)) != nil || !c.choosesTo(g, p, model.ActionPayMana, about) {
		return false
	}
	pay, _, err := mana{}.readyPayment(g, p, about, pay, 0, paidForEffect)
	if err != nil {
		return false
	}
	c.payCost(g, p, about, pay, 0)
	return true
}

// choosesTo reports whether the player chooses to pay what they may (118.12), the action being how they pay it, the choice about the object.
func (costs) choosesTo(g costChoosing, p PlayerID, action model.Action, about ObjectID) bool {
	return len(g.Choose(Choice{Player: p, Object: about, Purpose: model.Purpose{Action: action}, Options: []Option{{Kind: OptionKindDo}}, Most: 1})) > 0
}

// toName returns how many objects the cost has its controller name besides counters (601.2b, 602.2b): the one they tap, the number they sacrifice or the one they choose; 0 for none.
// A cost has one such part at most, as what they name is one list ([model.OracleCard.Check]).
func toName(c Cost) int {
	switch {
	case c.TapUntapped != nil:
		return 1
	case c.SacrificeN.N > 0:
		return c.SacrificeN.N
	case c.Choose != nil:
		return 1
	}
	return 0
}
