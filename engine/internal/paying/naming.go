package paying

// What a cost has its controller name besides counters (601.2b, 602.2b): what they may name, what they could name and still pay it all, and the announcing of it.

import (
	"iter"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// nameableListing is what listing what a player may name to pay a cost asks (118.3, 118.8, 701.21a).
type nameableListing interface {
	board
	sighting
	Exiled() []model.ObjectID
	HandOf(p model.PlayerID) []model.ObjectID // not to be kept
	Tapped(id model.ObjectID) bool
}

// tapSupposing is what reading the game as if permanents were tapped asks.
type tapSupposing interface {
	SupposeTapped(ids []model.ObjectID, read func())
}

// tapSampling is what comparing the limit on the sources tapped with its computation in full asks of the game's checks (engine's Checks.RecomputeEvery).
type tapSampling interface {
	RecomputesTapping() bool
	Report(err error)
}

// stayChecking is what checking whether what a cost names can still be named once permanents are tapped asks (601.2g-h).
type stayChecking interface {
	nameableListing
	tapSupposing
	alikeReading
	staticsReading
	tapSampling
}

// namedAnnouncing is what having a player name what a cost has them name asks (601.2b).
type namedAnnouncing interface {
	nameableListing
	costChoosing
}

// namings returns each way to name n of the permanents, those that come first in them first. What it yields holds until the next.
func namings(among []model.ObjectID, n int) iter.Seq[[]model.ObjectID] {
	return func(yield func([]model.ObjectID) bool) {
		named := make([]model.ObjectID, 0, n)
		var from func(i int) bool
		from = func(i int) bool {
			if len(named) == n {
				return yield(named)
			}
			for ; len(among)-i >= n-len(named); i++ {
				named = append(named, among[i])
				more := from(i + 1)
				named = named[:len(named)-1]
				if !more {
					return false
				}
			}
			return true
		}
		from(0)
	}
}

// NameableToPay returns what player p may name for the cost and then pay it, as [canAfford] says: of the permanents to tap, those without whose mana they can pay the rest (118.3, 601.2g-h).
// What they sacrifice, discard or choose is all they may name ([Nameable]), as it leaves the mana as payable: it is asked with priority, when no mana ability counted sacrifices its permanent.
// Tapping for that mana may still disqualify one of them, which the activation then refuses.
func NameableToPay(g affordabilityChecking, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int) []model.ObjectID {
	cost := pay.Cost()
	nameable := Nameable(g, p, id, cost)
	if cost.TapUntapped == nil {
		return nameable
	}
	sources := manaSources(g, p)
	return slices.DeleteFunc(nameable, func(tapped model.ObjectID) bool { return canPayNaming(g, p, id, pay, x, sources, tapped) != nil })
}

// canPayNaming returns why player p couldn't pay the cost naming these for it, if they couldn't, as [canAfford] counts their mana.
func canPayNaming(g checking, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource, named ...model.ObjectID) error {
	pay = pay.Naming(named)
	return checkCost(g, p, id, pay, x, usableSources(g, p, sources, id, pay))
}

// Nameable returns what player p may name to pay the cost, of the ability of the source or of the source as a spell: the untapped permanents they control that match what they tap (118.3),
// the permanents they control that match what they sacrifice (701.21a), the cards of their hand but the source that match what they discard (701.9a), or the permanents and cards
// in exile that match what they choose (118.8); none for a cost that has them name nothing.
func Nameable(g nameableListing, p model.PlayerID, source model.ObjectID, cost cardtext.Cost) []model.ObjectID {
	among := g.Battlefield()
	filter := namedFilter(cost)
	var pays func(id model.ObjectID) bool
	switch {
	case cost.TapUntapped != nil:
		pays = func(id model.ObjectID) bool { return g.Controller(id) == p && !g.Tapped(id) }
	case cost.SacrificeN.N > 0:
		pays = func(id model.ObjectID) bool { return g.Controller(id) == p }
	case cost.Discard.N > 0:
		among = g.HandOf(p)
		pays = func(id model.ObjectID) bool { return id != source } // the spell is on the stack as it is paid for, and a card isn't discarded twice (601.2a, 118.3)
	case cost.Choose != nil:
		among = slices.Concat(among, g.Exiled())
		pays = func(model.ObjectID) bool { return true } // nothing is paid with it
	default:
		return nil
	}
	if cost.TapUntapped != nil && cost.Tap || cost.SacrificeN.N > 0 && cost.SacrificeSelf { // 107.5, 118.3: the cost taps or sacrifices the source besides, and nothing is tapped or sacrificed twice
		among = slices.DeleteFunc(slices.Clone(among), func(id model.ObjectID) bool { return id == source })
	}
	matches := g.Matcher(source, p)
	var out []model.ObjectID
	for _, id := range among {
		if pays(id) && matches(filter, id) {
			out = append(out, id)
		}
	}
	return out
}

// namedLimit returns the limit the cost puts on the sources tapped for its mana (601.2g-h, 118.3): what the player names for it is still nameable once they are tapped,
// as a permanent may give another what the cost asks of it only while untapped, Juniper Order Advocate's +1/+1. It asks nothing for a cost that has them name nothing,
// nor for one tapping can't change what it may name ([tappingCanDisqualify]), and takes sources alike as one ([lookalikes]).
func namedLimit(g stayChecking, p model.PlayerID, id model.ObjectID, pay payment.Payment) tapLimit {
	if toName(pay.Cost()) == 0 || !tappingCanDisqualify(g, pay.Cost()) {
		return tapLimit{}
	}
	limit := exhaustiveLimit(g, p, id, pay)
	likes := lookalikes{source: id, named: pay.Named()}
	limit.alike = func(a, b model.ObjectID) bool { return likes.alike(g, a, b) }
	return limit
}

// exhaustiveLimit is [namedLimit] in full, which the game's checks compare it with: it asks it of any cost that has them name something, and takes no two sources as alike.
func exhaustiveLimit(g stayChecking, p model.PlayerID, id model.ObjectID, pay payment.Payment) tapLimit {
	announced := pay // a copy the closure keeps: capturing the parameter would put it on the heap for every cost
	return tapLimit{
		stays: func(tapped []model.ObjectID) bool {
			if len(tapped) == 0 {
				return true // the game is as it is, which [checkNamed] has read
			}
			var err error
			g.SupposeTapped(tapped, func() { err = checkNamed(g, p, id, announced) })
			return err == nil
		},
		alike: func(model.ObjectID, model.ObjectID) bool { return false },
	}
}

// tappingCanDisqualify reports whether tapping permanents can change whether an object is one the cost may name: what its filter says beyond the object's characteristics,
// controller and attachment can read a permanent being tapped, and a static ability that applies in a layer can change those with it (613.1, 611.3a).
// So can a resolution's effect lasting "for as long as" a permanent is untapped (611.2b), which neither this nor [tapSupposing] ends, and no card of the catalog has one.
func tappingCanDisqualify(g staticsReading, cost cardtext.Cost) bool {
	return namedFilter(cost).Where != nil || g.StaticsApply()
}

// namedFilter returns what the cost has its controller name objects by, nil for a cost that has them name none.
func namedFilter(cost cardtext.Cost) *model.ObjectFilter {
	switch {
	case cost.TapUntapped != nil:
		return cost.TapUntapped
	case cost.SacrificeN.N > 0:
		return cost.SacrificeN.Filter
	case cost.Discard.N > 0:
		return cost.Discard.Filter
	}
	return cost.Choose
}

// checkNamed returns [ErrIllegalPaid] unless what player p names to pay the cost is what it has them name: as many objects, all different, that they may name ([Nameable]).
func checkNamed(g nameableListing, p model.PlayerID, id model.ObjectID, pay payment.Payment) error {
	cost, named := pay.Cost(), pay.Named()
	if len(named) != toName(cost) {
		return ErrIllegalPaid
	}
	nameable := Nameable(g, p, id, cost)
	for i, o := range named {
		if !slices.Contains(nameable, o) || slices.Contains(named[:i], o) {
			return ErrIllegalPaid
		}
	}
	return nil
}

// AnnounceNamed has player p name what the cost of the object has them name besides counters (601.2b), as the object resolving asks them to, and returns it: none if there isn't enough
// for them to name, which [checkCost] refuses (118.3, 118.8).
func AnnounceNamed(g namedAnnouncing, p model.PlayerID, id model.ObjectID, cost cardtext.Cost, resolving model.ObjectID) []model.ObjectID {
	return announceAmong(g, p, cost, Nameable(g, p, id, cost), resolving)
}

// namedPaying is what having a player name what they pay an activation with asks (602.2b).
type namedPaying interface {
	namedAnnouncing
	affordabilityChecking
}

// AnnounceNamedToPay is [AnnounceNamed] for the cost of an activation of the object, among what they may name and then pay it ([NameableToPay], 602.2b).
func AnnounceNamedToPay(g namedPaying, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int) []model.ObjectID {
	return announceAmong(g, p, pay.Cost(), NameableToPay(g, p, id, pay, x), id)
}

// announceAmong has player p name, among the nameable, as many as the cost has them name, asked about the object; none if there are fewer.
func announceAmong(g namedAnnouncing, p model.PlayerID, cost cardtext.Cost, nameable []model.ObjectID, about model.ObjectID) []model.ObjectID {
	n := toName(cost)
	if n == 0 || len(nameable) < n {
		return nil
	}
	var purpose model.Purpose // none to choose an object, which pays nothing
	switch {
	case cost.SacrificeN.N > 0:
		purpose.Action = model.ActionSacrifice
	case cost.Discard.N > 0:
		purpose.Action = model.ActionDiscard
	}
	var named []model.ObjectID
	for _, o := range g.Choose(choosing.Choice{Player: p, Object: about, Purpose: purpose, Options: choosing.ObjectOptions(nameable), Least: n, Most: n}) {
		named = append(named, o.Object)
	}
	return named
}

// toName returns how many objects the cost has its controller name besides counters (601.2b, 602.2b): the one they tap, the number they sacrifice or discard, or the one they choose; 0 for none.
// A cost has one such part at most, as what they name is one list ([model.OracleCard.Check]).
func toName(c cardtext.Cost) int {
	switch {
	case c.TapUntapped != nil:
		return 1
	case c.SacrificeN.N > 0:
		return c.SacrificeN.N
	case c.Discard.N > 0:
		return c.Discard.N
	case c.Choose != nil:
		return 1
	}
	return 0
}
