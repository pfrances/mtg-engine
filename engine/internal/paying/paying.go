// Package paying checks, announces and pays the costs of spells, abilities and effects (118, 601.2g-h, 602.2b), and activates the mana abilities they are paid with (106, 605).
// The two are one mechanic: whether a cost can be paid depends on the mana those abilities can add, and activating one of them pays a cost.
// It keeps nothing: what it changes is the players', the objects', the counters', the batch's and the triggers'.
// It asks the game for each thing that is another's, through the interfaces it declares.
package paying

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// ErrNotEnoughMana is returned when a player casts a spell or activates an ability whose mana cost the mana in their pool and what their mana abilities add can't pay (118.3, 601.2g).
var ErrNotEnoughMana = errors.New("not enough mana to pay the cost")

// ErrNotReversed is returned, along with why, when a declaration is refused after its player activated a mana ability that can't be reversed (734.1): what they activated stays.
var ErrNotReversed = errors.New("mana abilities that can't be reversed were activated")

// ErrNotEnoughLife is returned when a player activates an ability or casts a spell whose cost has them pay more life than their life total (119.4),
// or any life when a rule in force says they can't lose life (119.8).
var ErrNotEnoughLife = errors.New("not enough life to pay the cost")

// ErrNotEnoughCounters is returned when a player activates an ability whose cost removes more counters than the permanent has,
// or than there are among the permanents the cost names (118.3).
var ErrNotEnoughCounters = errors.New("not enough counters to pay the cost")

// ErrCantPutCounters is returned when a player activates an ability whose cost puts counters on its permanent, none of which a rule in force lets be put (614.17b, 601.2h).
var ErrCantPutCounters = errors.New("a rule in force keeps the counters the cost puts from being put")

// ErrUndefinedCost is returned when a player activates an ability whose cost refers to a number that is undefined for them: that of the colors of the color identity of a commander they don't have (903.4f).
var ErrUndefinedCost = errors.New("the cost refers to the color identity of a commander the player doesn't have")

// ErrIllegalPaid is returned when a player names for the cost of a spell or an ability something other than what it asks for: those to tap, to sacrifice or to return, the cards to discard or the object to choose,
// matching what its text says, or any for a cost that has them name none (118.3, 118.8, 601.2b, 602.2b).
var ErrIllegalPaid = errors.New("illegal object named for the cost")

// ErrTapped is returned when a {T} cost names a permanent that's already tapped (107.5).
var ErrTapped = errors.New("permanent is already tapped")

// ErrSummoningSick is returned when a player activates the {T} ability of a creature they haven't controlled continuously since their most recent turn began (302.6).
var ErrSummoningSick = errors.New("creature hasn't been under its controller's control since their most recent turn began")

// sighting is what having a source and its controller match objects against a filter asks.
type sighting interface {
	Matcher(source model.ObjectID, you model.PlayerID) func(*model.ObjectFilter, model.ObjectID) bool
}

// board is what reading the battlefield and who controls each permanent asks.
type board interface {
	Battlefield() []model.ObjectID
	Controller(id model.ObjectID) model.PlayerID
}

// costChoosing is what having a player make a choice while paying a cost asks.
type costChoosing interface {
	Choose(c choices.Choice) []choices.Option
}

// counterReading is what reading the counters on an object asks (122.1).
type counterReading interface {
	CountersOn(id model.ObjectID) model.Counters
}

// playerFunds is what reading a player's mana pool and payable life asks (118.3, 119.4, 119.8).
type playerFunds interface {
	spendableReading
	PayableLife(p model.PlayerID) int
}

// counterChecking is what checking whether counters can be put on a permanent as a cost asks (614.17b).
type counterChecking interface {
	Puttable(p model.ProposedCounters) model.Counters
}

// tapping is what tapping or untapping a permanent as a cost or mana ability asks (107.5, 605.3b).
type tapping interface {
	SetTapped(id model.ObjectID, tapped bool)
}

// staticsReading is what telling whether a static ability applies in a layer asks (613.1).
type staticsReading interface {
	StaticsApply() bool
}

// countersAmongListing is what listing the counters a cost may remove from among matching permanents asks (118.3).
type countersAmongListing interface {
	Battlefield() []model.ObjectID
	sighting
	CounterOptions(ids ...model.ObjectID) []choices.Option
}

// counterAnnouncing is what having a player name the counters a cost removes asks (602.2b).
type counterAnnouncing interface {
	countersAmongListing
	costChoosing
}

// counterRemoving is what removing counters as a cost asks (118.3): those of a kind from the permanent, or those named from among several, all at once.
type counterRemoving interface {
	RemoveCounters(id model.ObjectID, kind model.CounterKind, n int)
	RemoveChosenCounters(chosen []choices.Option)
}

// sacrificing is what sacrificing permanents all at once as a cost asks (701.21a, 601.2h).
type sacrificing interface {
	Sacrifice(ids ...model.ObjectID)
}

// returning is what returning permanents to their owners' hands all at once as a cost asks (400.3, 601.2h).
type returning interface {
	ReturnToHand(ids ...model.ObjectID)
}

// discardingCards is what discarding cards all at once as a cost asks (701.9a, 601.2h).
type discardingCards interface {
	Discard(ids ...model.ObjectID)
}

// lifePayment is what an optional payment of life ("you may pay N life") asks (118.12, 119.4, 119.8).
type lifePayment interface {
	InGame(p model.PlayerID) bool
	PayableLife(p model.PlayerID) int
	LoseLife(p model.PlayerID, n int)
	costChoosing
}

// effectManaPayment is what an optional payment of mana as a spell or ability resolves asks (118.12, 609.4b, 605.3a).
type effectManaPayment interface {
	InGame(p model.PlayerID) bool
	SpendAsThough(p model.PlayerID) model.SpendAsThough
	manaAbilitiesActivating
}

// declarationPayment is what paying the cost of a declaration of attackers asks (508.1h-j, 609.4b).
type declarationPayment interface {
	SpendAsThough(p model.PlayerID) model.SpendAsThough
	manaAbilitiesActivating
}

// manaPayment is what paying a mana cost from a player's mana pool asks (118.3a).
type manaPayment interface {
	spendableReading
	SpendMana(p model.PlayerID, m model.Mana, use model.ManaUse)
	costChoosing
}

// checking is what checking whether a player can pay a cost asks (601.2h).
type checking interface {
	stayChecking
	tapChecking
	playerFunds
	counterChecking
	counterReading
	countersAmongListing
	spendRestricting
	conditionReading
}

// costPaying is what paying a cost asks (601.2h).
type costPaying interface {
	manaPayment
	tapping
	LoseLife(p model.PlayerID, n int)
	PutCountersOn(putter model.PlayerID, id model.ObjectID, c model.Counters)
	counterRemoving
	sacrificing
	returning
	discardingCards
	exiling
}

// exiling is what exiling a card to pay a cost asks.
type exiling interface {
	Exile(id model.ObjectID)
}

// canAfford reports whether player p could pay the cost of the object, with X at x: that they could name what the cost has them name (118.3, 118.8), and then pay it all with the mana in their pool
// and that of the sources, which they could tap for mana first, except what the cost taps (see [usableSources]): the one payment [ReadyProposal] makes.
// What they could tap is searched for with the payment ([payableNaming]); what they could sacrifice, return, discard or choose is tried in turn, another only once the payment has disqualified one.
func canAfford(g checking, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource) bool {
	cost := pay.Cost()
	if !namesSomething(cost) {
		return canPayNaming(g, p, id, pay, x, sources) == nil
	}
	if payment.TapsNamed(cost) {
		_, ok := payableNaming(g, p, id, pay, x, sources, 0)
		if g.RecomputesTapping() {
			compareNaming(g, p, id, pay, x, sources, 0, ok)
		}
		return ok
	}
	// What they sacrifice, return, discard or choose leaves the mana as payable, but for a permanent whose mana takes sacrificing it: they name those last.
	nameable := mayName(g, p, id, cost)
	slices.SortStableFunc(nameable, func(a, b model.ObjectID) int { return sacrificedForMana(sources, a) - sacrificedForMana(sources, b) })
	disqualified := false
	for named := range namings(nameable, namedCount(cost)) {
		err := canPayNaming(g, p, id, pay, x, sources, named...)
		if err == nil {
			return true
		}
		disqualified = disqualified || errors.Is(err, ErrIllegalPaid)
		if !disqualified { // the first is the one the mana pays best, so naming others wouldn't mend it
			return false
		}
	}
	return false
}

// checkCost returns why player p can't pay the cost, with the value x announced for X, if they can't (601.2h: unpayable costs can't be paid):
// X is illegal (107.1b, 107.3), or a part of it can't be paid. The object is what it is the cost of: the permanent whose activated ability it is, or the spell.
// The mana is paid from their pool and the mana abilities of the sources, which the game would activate for them (601.2g): none once they have activated those they chose.
func checkCost(g checking, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource) error {
	cost := pay.Cost()
	if !cost.LegalX(x) {
		return rules.ErrIllegalX // 107.1b, 107.3
	}
	if err := checkNamed(g, p, id, pay); err != nil {
		return err // 118.3, 118.8, 701.21a
	}
	if err := checkUnnamed(g, p, id, pay, x, sources); err != nil {
		return err
	}
	return checkTapping(g, p, id, pay, x, sources)
}

// checkUnnamed is [checkCost] of the parts of the cost that have nothing to do with what is named for it.
func checkUnnamed(g checking, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource) error {
	cost := pay.Cost()
	if cost.Tap {
		if err := CheckTap(g, id); err != nil {
			return err // 107.5, 302.6, 602.5a
		}
	}
	if cost.LifePerCommanderColor {
		return ErrUndefinedCost // 903.4f
	}
	pool := fundsFor(g, p, pay.Use(), sources)
	if !canPayAnyWay(pool, pay, x, math.MaxInt, sources, tapLimit{}) { // with life enough to pay it all
		return ErrNotEnoughMana // 118.3
	}
	if (pay.PaysLife(x) || slices.ContainsFunc(sources, manaSource.costly)) && !canPayAnyWay(pool, pay, x, g.PayableLife(p), sources, tapLimit{}) {
		return ErrNotEnoughLife // 119.4, 119.8, 107.4f
	}
	if rc := cost.RemoveCounters; rc.N > 0 && g.CountersOn(id).Of(rc.Kind) < rc.N {
		return ErrNotEnoughCounters // 118.3
	}
	if pc := cost.PutCounters; pc.N > 0 && g.Puttable(model.ProposedCounters{Putter: p, Object: id, Counters: model.CountersOf(pc.Kind, pc.N)}).IsZero() {
		return ErrCantPutCounters // 614.17b, 601.2h: counters no rule lets be put can't be put as a cost
	}
	if ra := cost.RemoveCountersAmong; ra.N > 0 {
		available := countersAmong(g, p, id, ra)
		if len(available) < ra.N {
			return ErrNotEnoughCounters // 118.3
		}
		if !hasEach(available, pay.Removed()) {
			return ErrNotEnoughCounters // 601.2h: a counter it named is gone, with its permanent or otherwise
		}
	}
	return nil
}

// checkTapping returns [ErrIllegalPaid] if each way of paying the mana with the sources leaves what player p names no longer what the cost asks for (601.2g-h).
func checkTapping(g checking, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource) error {
	if len(sources) == 0 || !namesSomething(pay.Cost()) {
		return nil
	}
	pool, life := fundsFor(g, p, pay.Use(), sources), g.PayableLife(p)
	limit := namedLimit(g, p, id, pay)
	kept := limit.stays == nil || canPayAnyWay(pool, pay, x, life, sources, limit)
	if g.RecomputesTapping() && kept != canPayAnyWay(pool, pay, x, life, sources, exhaustiveLimit(g, p, id, pay)) {
		g.Report(fmt.Errorf("%w: the mana of object %d's cost is payable with what it names kept is %t, want %t", layers.ErrRecomputed, id, kept, !kept))
	}
	if !kept {
		return ErrIllegalPaid
	}
	return nil
}

// hasEach reports whether the available options include every one of the wanted, each as many times as it is wanted.
func hasEach(available, wanted []choices.Option) bool {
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

// AnnounceCounters has player p name the counters the cost removes from among the permanents (602.2b, 601.2b): it returns the payment with them. If there are fewer than the cost
// has them remove, it is returned as it is, which [checkCost] refuses (118.3).
func AnnounceCounters(g counterAnnouncing, p model.PlayerID, id model.ObjectID, pay payment.Payment) payment.Payment {
	ra := pay.Cost().RemoveCountersAmong
	if ra.N == 0 {
		return pay
	}
	options := countersAmong(g, p, id, ra)
	if len(options) < ra.N {
		return pay
	}
	return pay.Removing(g.Choose(choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionRemoveCounters}, Options: options, Least: ra.N, Most: ra.N}))
}

// countersAmong returns the counters on the permanents that match what the cost has player p remove them from, for the ability of the source (118.3), one option for each counter
// of the cost's kind that is on them, which is every counter they could name.
func countersAmong(g countersAmongListing, p model.PlayerID, source model.ObjectID, cost model.CountersAmongCost) []choices.Option {
	matches := g.Matcher(source, p)
	var ids []model.ObjectID
	for _, id := range g.Battlefield() {
		if matches(cost.Filter, id) {
			ids = append(ids, id)
		}
	}
	options := g.CounterOptions(ids...)
	if cost.Kind == 0 {
		return options
	}
	return slices.DeleteFunc(options, func(o choices.Option) bool { return o.Counter != cost.Kind })
}

// spellPaying is what paying the total cost of a spell asks.
type spellPaying interface {
	costPaying
	SetColorsSpent(id model.ObjectID, c model.Colors)
}

// PaySpellCost has player p pay the total cost of the spell, as [PayCost] does, and notes on it the colors of the mana spent (601.2h).
func PaySpellCost(g spellPaying, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int) {
	g.SetColorsSpent(id, PayCost(g, p, id, pay, x))
}

// PayCost has player p pay the cost, which [checkCost] says they can, with the value x announced for X (601.2h): every part of it, in the order the engine picks, as the rules allow any.
// What is tapped is before anything leaves, and the permanents sacrificed, then those returned, leave last, each group at once: no part takes away what another is paid with.
// The object is what it is the cost of: the object whose activated ability it is, or the spell.
// It returns the colors of the mana spent (105.2).
func PayCost(g costPaying, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int) model.Colors {
	cost := pay.Cost()
	spent := payMana(g, p, id, cost.Mana.WithX(x), pay)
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
	g.Discard(pay.Discarded(id)...)    // 701.9a
	g.Sacrifice(pay.Sacrificed(id)...) // 701.21a
	g.ReturnToHand(pay.Returned()...)  // 400.3
	if cost.ExileFromGraveyard {
		g.Exile(id) // 701.13a
	}
	return spent
}

// payMana has player p pay the cost from their mana pool, which can pay it (118.3a): each symbol with mana of its own type, the generic part with the mana they choose.
// The object is what it is the cost of, and the payment says what mana may be spent on it (106.6) and which mana what the cost is paid toward needs: that is offered last.
// It returns the colors of the mana spent.
func payMana(g manaPayment, p model.PlayerID, id model.ObjectID, cost model.ManaCost, pay payment.Payment) model.Colors {
	use := pay.Use()
	g.SpendMana(p, cost.Symbols, use)
	if cost.Generic == 0 {
		return colorsOf(cost.Symbols)
	}
	c := choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPayMana}, Least: cost.Generic, Most: cost.Generic}
	pool := g.SpendablePool(p, use)
	var kept, spare model.Mana
	for color, n := range pool {
		kept[color] = min(n, pay.Kept()[color])
		spare[color] = n - kept[color]
	}
	for _, mana := range [...]model.Mana{spare, kept} {
		for _, color := range [...]model.Color{model.ColorColorless, model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen} {
			c.Options = append(c.Options, slices.Repeat([]choices.Option{{Kind: choices.OptionKindMana, Color: color}}, mana[color])...)
		}
	}
	var generic model.Mana
	for _, o := range g.Choose(c) {
		generic[o.Color]++
	}
	g.SpendMana(p, generic, use)
	return colorsOf(cost.Symbols) | colorsOf(generic)
}

// colorsOf returns the colors of the mana, colorless being none (105.2c).
func colorsOf(m model.Mana) model.Colors {
	var colors []model.Color
	for c, n := range m {
		if n > 0 {
			colors = append(colors, model.Color(c))
		}
	}
	return model.NewColors(colors...)
}

// MayPayLife has the player pay n life if they choose to, "you may pay [n] life", the choice being about the object, and reports whether they do (118.12):
// they can't choose to if they have left the game (800.4f), if they have less life (119.4), or if they can't lose life (119.8). Every optional payment of life
// a spell, an ability or a replacement effect asks for goes through it; a cost's goes through the payment of costs.
func MayPayLife(g lifePayment, p model.PlayerID, n int, about model.ObjectID) bool {
	if n < 0 || !g.InGame(p) || g.PayableLife(p) < n {
		return false
	}
	if !choosesTo(g, p, model.ActionPayLife, about) {
		return false
	}
	g.LoseLife(p, n) // 119.4
	return true
}

// MayPayMana has the player pay the mana cost, X being 0, if they choose to, as the spell or ability the choice is about resolves, "unless [that player] pays {3}", and reports whether
// they do (118.12, 118.12a): they can't choose to if they have left the game (800.4f), or if their pool and the mana abilities they can activate, the irreversible ones too, don't pay it (608.2d, 608.2g).
// They pay it as a cast does ([readyPayment], [PayCost]), with the mana they may spend (609.4b), but nothing is undone: if they stop activating mana abilities before their pool pays it,
// they don't pay, and the mana they added stays in their pool (106.4), as they needn't reverse it (734.1).
func MayPayMana(g effectManaPayment, p model.PlayerID, cost model.ManaCost, about model.ObjectID) bool {
	if !g.InGame(p) {
		return false
	}
	pay := payment.Of(model.Cost{Mana: cost}, g.SpendAsThough(p))
	if checkCost(g, p, about, pay, 0, usableSources(g, p, manaSources(g, p), about, pay)) != nil || !choosesTo(g, p, model.ActionPayMana, about) {
		return false
	}
	pay, _, err := readyPayment(g, p, about, pay, 0)
	if err != nil {
		return false
	}
	PayCost(g, p, about, pay, 0)
	return true
}

// PayDeclaration has player p pay the mana cost of the attackers they declare (508.1h-j), with the mana abilities they activate for it (508.1i), none of which they have to (118.3c),
// and the mana they may spend (609.4b). The cost is of no object. If they don't pay it, it returns why, and reverses the mana abilities they activated (508.1, 734.1).
// If they can't be, as one is [irreversible], they stay activated, and the error is [ErrNotReversed] too.
// They are asked for no choice if their pool and the mana abilities they can activate don't pay it.
func PayDeclaration(g declarationPayment, p model.PlayerID, cost model.ManaCost) error {
	pay := payment.Of(model.Cost{Mana: cost}, g.SpendAsThough(p))
	if err := checkCost(g, p, 0, pay, 0, usableSources(g, p, manaSources(g, p), 0, pay)); err != nil {
		return err
	}
	pay, undo, err := readyPayment(g, p, 0, pay, 0)
	switch {
	case err == nil:
		PayCost(g, p, 0, pay, 0)
		return nil
	case !undo():
		return fmt.Errorf("%w: %w", ErrNotReversed, err)
	}
	return err
}

// choosesTo reports whether the player chooses to pay what they may (118.12), the action being how they pay it, the choice about the object.
func choosesTo(g costChoosing, p model.PlayerID, action model.Action, about model.ObjectID) bool {
	return len(g.Choose(choices.Choice{Player: p, Object: about, Purpose: model.Purpose{Action: action}, Options: []choices.Option{{Kind: choices.OptionKindDo}}, Most: 1})) > 0
}
