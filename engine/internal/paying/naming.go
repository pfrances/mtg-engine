package paying

// What a cost has its controller name besides counters (601.2b, 602.2b): what they may name, what they could name and still pay it all, and the announcing of it.

import (
	"cmp"
	"fmt"
	"iter"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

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

// NameableToPay returns what player p may name for the cost and then pay it, as [canAfford] says: of the permanents to tap, those in a naming without whose mana they can pay the rest (118.3, 601.2g-h),
// the members of one such naming first. What they sacrifice, return, discard or choose is all they may name ([mayName]), as it leaves the mana as payable, but for a permanent
// whose mana ability sacrifices it: naming it may have the spell refused, so those come last ([sacrificedForManaLast]). Tapping for that mana may still disqualify one of them, which the cast or the activation then refuses.
func NameableToPay(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int) []model.ObjectID {
	cost := pay.Cost()
	nameable := mayName(w, p, id, cost)
	if cost.SacrificeN.N > 0 || cost.Return.N > 0 {
		sacrificedForManaLast(manaSources(w, g, p), nameable)
		return nameable
	}
	if !payment.TapsNamed(cost) {
		return nameable
	}
	sources := manaSources(w, g, p)
	var out []model.ObjectID
	if first, ok := payableNaming(w, g, p, id, pay, x, sources, 0); ok {
		out = slices.Clone(first.named)
		for _, o := range nameable {
			if _, ok := payableNaming(w, g, p, id, pay, x, sources, o); ok && !slices.Contains(first.named, o) {
				out = append(out, o)
			}
		}
	}
	if w.Checks.Sampled(&w.Checks.Tapping) {
		for _, o := range nameable {
			compareNaming(w, g, p, id, pay, x, sources, o, slices.Contains(out, o))
		}
	}
	return out
}

// foundNaming is what the search for a way to pay found: a naming, and the payment of the mana that leaves it.
type foundNaming struct {
	named []model.ObjectID

	tapped []model.ObjectID // the mana sources that payment taps
}

// payableNaming returns what player p could name for a cost that taps, holding the permanent of must if it isn't 0, and then pay it all, as [canAfford] counts their mana;
// ok is false if there is nothing. It doesn't try the namings one by one: the search for a way to pay the mana asks, of the sources it taps, whether a naming is left ([openLimit]).
func payableNaming(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource, must model.ObjectID) (found foundNaming, ok bool) {
	cost := pay.Cost()
	now := mayName(w, p, id, cost)
	found.named, ok = namingAmong(cost, stillToName(w, g, p, id, cost, now, nil, false), must) // what they name if nothing is tapped for the mana
	sources = usableSources(w, p, sources, id, pay)
	if !ok || !cost.LegalX(x) || checkUnnamed(w, g, p, id, pay, x, sources) != nil {
		return foundNaming{}, false
	}
	if len(sources) > 0 && !canPayAnyWay(fundsFor(w, p, pay.Use(), sources), pay, x, allowing(rules.PayableLife(w, w.Players, p)), sources, openLimit(w, g, p, id, pay, now, must, &found)) {
		return foundNaming{}, false
	}
	return found, true
}

// leftToName is what a cost that taps may still name once some permanents are tapped.
type leftToName struct {
	ids []model.ObjectID
	// power is what each counts for in a cost that taps for power, the lowest it has had so far ([lowerPowers]); nil for another cost.
	power map[model.ObjectID]int
}

// namingAmong returns a naming of the cost among what is left to name, holding must if it isn't 0; ok is false if there is none.
func namingAmong(cost model.Cost, left leftToName, must model.ObjectID) (named []model.ObjectID, ok bool) {
	if cost.TapPower.Least > 0 {
		return powerfulNaming(cost.TapPower.Least, left, must)
	}
	n := namedCount(cost)
	if must != 0 {
		if !slices.Contains(left.ids, must) {
			return nil, false
		}
		named = append(named, must)
	}
	for _, id := range left.ids {
		if len(named) < n && id != must {
			named = append(named, id)
		}
	}
	return named, len(named) == n
}

// openLimit is the limit of a cost whose controller has named nothing yet (601.2g-h, 118.3): once the sources are tapped, a naming that holds must, if it isn't 0, is left
// among what was nameable, none of it tapped for the mana. It keeps in found the last naming it accepts, that of the payment found. Sources alike are taken as one ([lookalikes]), unless
// an effect lasts "for as long as" a condition, as for [namedLimit].
func openLimit(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, now []model.ObjectID, must model.ObjectID, found *foundNaming) tapLimit {
	cost := pay.Cost()
	disqualifies := tappingCanDisqualify(w, cost)
	likes := lookalikes{source: id, named: []model.ObjectID{must}}
	return tapLimit{
		stays: func(tapped []model.ObjectID) bool {
			named, ok := namingAmong(cost, stillToName(w, g, p, id, cost, now, tapped, disqualifies), must)
			if ok {
				found.named = named
				found.tapped = slices.Clone(tapped)
			}
			return ok
		},
		alike: func(a, b model.ObjectID) bool { return !w.Effects.Conditional() && likes.alike(w, a, b) },
	}
}

// stillToName returns what of the nameable is left to name once the permanents are tapped: the others, and, if tapping can disqualify one, those still nameable then.
func stillToName(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, cost model.Cost, now, tapped []model.ObjectID, disqualifies bool) leftToName {
	left := leftToName{ids: slices.DeleteFunc(slices.Clone(now), func(o model.ObjectID) bool { return slices.Contains(tapped, o) })}
	if cost.TapPower.Least > 0 {
		left.power = powersOf(w, left.ids)
	}
	if disqualifies && len(tapped) > 0 {
		g.SupposeTapped(tapped, func() {
			after := mayName(w, p, id, cost)
			left.ids = slices.DeleteFunc(left.ids, func(o model.ObjectID) bool { return !slices.Contains(after, o) })
			lowerPowers(w, left.power)
		})
	}
	return left
}

// namingsCompared bounds the namings the game's checks try in full as they compare them with the search ([compareNaming]).
const namingsCompared = 1 << 10

// compareNaming reports a difference between what the search says, whether player p could name for the cost something that holds must, if it isn't 0, and then pay it,
// and each naming tried in full (engine's Checks.RecomputeEvery). Past [namingsCompared] namings, one that pays is still a difference if the search found none.
func compareNaming(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource, must model.ObjectID, found bool) {
	tried, full := 0, false
	for named := range allNamings(pay.Cost(), mayName(w, p, id, pay.Cost())) {
		if tried++; tried > namingsCompared {
			break
		}
		if (must == 0 || slices.Contains(named, must)) && payableInFull(w, g, p, id, pay.Naming(named), x, sources) {
			full = true
			break
		}
	}
	if full != found && (full || tried <= namingsCompared) {
		w.Checks.Report(fmt.Errorf("%w: a naming holding %d for object %d's cost is payable is %t, want %t", layers.ErrRecomputed, must, id, found, full))
	}
}

// allNamings returns each naming of the cost among the nameable.
func allNamings(cost model.Cost, nameable []model.ObjectID) iter.Seq[[]model.ObjectID] {
	if cost.TapPower.Least > 0 {
		return func(yield func([]model.ObjectID) bool) {
			for n := 1; n <= len(nameable); n++ {
				for named := range namings(nameable, n) {
					if !yield(named) {
						return
					}
				}
			}
		}
	}
	return namings(nameable, namedCount(cost))
}

// payableInFull reports whether player p can pay the cost naming what the payment does, with the limit on the sources tapped computed in full ([exhaustiveLimit]).
func payableInFull(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource) bool {
	sources = usableSources(w, p, sources, id, pay)
	if !pay.Cost().LegalX(x) || checkNamed(w, p, id, pay) != nil || checkUnnamed(w, g, p, id, pay, x, sources) != nil {
		return false
	}
	return len(sources) == 0 || canPayAnyWay(fundsFor(w, p, pay.Use(), sources), pay, x, allowing(rules.PayableLife(w, w.Players, p)), sources, exhaustiveLimit(w, g, p, id, pay))
}

// canPayNaming returns why player p couldn't pay the cost naming these for it, if they couldn't, as [canAfford] counts their mana.
func canPayNaming(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource, named ...model.ObjectID) error {
	pay = pay.Naming(named)
	return checkCost(w, g, p, id, pay, x, usableSources(w, p, sources, id, pay))
}

// mayName returns what player p may name to pay the cost, of the ability of the source or of the source as a spell: the untapped permanents they control that match what they tap (118.3),
// the permanents they control that match what they sacrifice (701.21a) or return (400.3), the cards of their hand but the source that match what they discard (701.9a), or the permanents and cards
// in exile that match what they choose (118.8); none for a cost that has them name nothing.
func mayName(w *world.State, p model.PlayerID, source model.ObjectID, cost model.Cost) []model.ObjectID {
	among := w.Battlefield()
	filter := namedFilter(cost)
	var pays func(id model.ObjectID) bool
	switch {
	case payment.TapsNamed(cost):
		pays = func(id model.ObjectID) bool { return w.Controller(id) == p && !w.Objects.Object(id).Tapped() }
	case cost.SacrificeN.N > 0:
		pays = func(id model.ObjectID) bool { return w.Controller(id) == p && rules.CanBeSacrificed(w, id) }
	case cost.Return.N > 0:
		pays = func(id model.ObjectID) bool { return w.Controller(id) == p }
	case cost.Discard.N > 0:
		among = w.Objects.Hand(p)
		pays = func(id model.ObjectID) bool { return id != source } // the spell is on the stack as it is paid for, and a card isn't discarded twice (601.2a, 118.3)
	case cost.Choose != nil:
		among = slices.Concat(among, w.Objects.Exiled())
		pays = func(model.ObjectID) bool { return true } // nothing is paid with it
	default:
		return nil
	}
	if payment.TapsNamed(cost) && cost.Tap || (cost.SacrificeN.N > 0 || cost.Return.N > 0) && (cost.SacrificeSelf || cost.ExileSelf) { // 107.5, 118.3: the cost taps, sacrifices or exiles the source besides, and nothing is tapped or leaves twice
		among = slices.DeleteFunc(slices.Clone(among), func(id model.ObjectID) bool { return id == source })
	}
	matches := matcher(w, source, p)
	var out []model.ObjectID
	for _, id := range among {
		if pays(id) && matches(filter, id) {
			out = append(out, id)
		}
	}
	return out
}

// matcher returns whether an object matches a filter, as the source and the player see it. A filter that is the source itself matches no other object,
// which it knows before it reads one.
func matcher(w *world.State, source model.ObjectID, you model.PlayerID) func(*model.ObjectFilter, model.ObjectID) bool {
	v := w.View(source, you)
	return func(f *model.ObjectFilter, id model.ObjectID) bool {
		return (!f.This || id == source) && f.Matches(v, v.Object(id))
	}
}

// namedLimit returns the limit the cost puts on the sources tapped for its mana (601.2g-h, 118.3): what the player names for it is still nameable once they are tapped,
// as a permanent may give another what the cost asks of it only while untapped, Juniper Order Advocate's +1/+1. It asks nothing for a cost that has them name nothing,
// nor for one tapping can't change what it may name ([tappingCanDisqualify]), and takes sources alike as one ([lookalikes]), unless an effect lasts "for as long as"
// a condition, which may read one of two alike and not the other (611.2b).
func namedLimit(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment) tapLimit {
	if !namesSomething(pay.Cost()) || !tappingCanDisqualify(w, pay.Cost()) {
		return tapLimit{}
	}
	limit := exhaustiveLimit(w, g, p, id, pay)
	if w.Effects.Conditional() {
		return limit
	}
	likes := lookalikes{source: id, named: pay.Named()}
	limit.alike = func(a, b model.ObjectID) bool { return likes.alike(w, a, b) }
	return limit
}

// exhaustiveLimit is [namedLimit] in full, which the game's checks compare it with: it asks it of any cost that has them name something, and takes no two sources as alike.
func exhaustiveLimit(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment) tapLimit {
	announced := pay // a copy the closure keeps: capturing the parameter would put it on the heap for every cost
	return tapLimit{
		stays: func(tapped []model.ObjectID) bool {
			if len(tapped) == 0 {
				return true // the game is as it is, which [checkNamed] has read
			}
			var err error
			g.SupposeTapped(tapped, func() { err = checkNamed(w, p, id, announced) })
			if least := announced.Cost().TapPower.Least; err == nil && least > 0 {
				named := announced.Named()
				return totalPower(powersBrought(w, g, named, tapped), named) >= least
			}
			return err == nil
		},
		alike: func(model.ObjectID, model.ObjectID) bool { return false },
	}
}

// tappingCanDisqualify reports whether tapping permanents can change whether an object is one the cost may name: its filter says "untapped", or has a condition,
// which can read a permanent being tapped (no tapping untaps one, so "tapped" is never lost), and a static ability that applies in a layer can change those with it (613.1, 611.3a).
// So can the end of a resolution's effect lasting "for as long as" a permanent is untapped, which the Asks' SupposeTapped ends (611.2b).
func tappingCanDisqualify(w *world.State, cost model.Cost) bool {
	f := namedFilter(cost)
	return f.Untapped || f.Where != nil || staticsApply(w) || w.Effects.Conditional()
}

// staticsApply reports whether a static ability applies in a layer (613.1).
func staticsApply(w *world.State) bool { return w.Layers.Summary(w).Layered != 0 }

// namesSomething reports whether the cost has its controller name objects besides counters (601.2b, 602.2b).
func namesSomething(cost model.Cost) bool { return namedFilter(cost) != nil }

// namedFilter returns what the cost has its controller name objects by, nil for a cost that has them name none.
func namedFilter(cost model.Cost) *model.ObjectFilter {
	switch {
	case cost.TapPower.Least > 0:
		return cost.TapPower.Filter
	case cost.TapUntapped.N > 0:
		return cost.TapUntapped.Filter
	case cost.SacrificeN.N > 0:
		return cost.SacrificeN.Filter
	case cost.Return.N > 0:
		return cost.Return.Filter
	case cost.Discard.N > 0:
		return cost.Discard.Filter
	}
	return cost.Choose
}

// checkNamed returns [ErrIllegalPaid] unless what player p names to pay the cost is what it has them name: objects all different, that they may name ([mayName]), as many as it counts ([namedCount]).
func checkNamed(w *world.State, p model.PlayerID, id model.ObjectID, pay payment.Payment) error {
	cost, named := pay.Cost(), pay.Named()
	nameable := mayName(w, p, id, cost)
	for i, o := range named {
		if !slices.Contains(nameable, o) || slices.Contains(named[:i], o) {
			return ErrIllegalPaid
		}
	}
	if least := cost.TapPower.Least; least > 0 {
		if totalPower(powersOf(w, named), named) < least {
			return ErrIllegalPaid // 702.122a
		}
		return nil
	}
	if len(named) != namedCount(cost) {
		return ErrIllegalPaid
	}
	return nil
}

// sacrificedForManaLast puts last, of what may be named to be sacrificed or returned, the permanents whose mana ability sacrifices them ([sacrificedForMana]):
// naming one leaves its mana out of the payment ([usableSources]), so that engine.DefaultChooser, which names the first, names one only if there is nothing else.
func sacrificedForManaLast(sources []manaSource, nameable []model.ObjectID) {
	slices.SortStableFunc(nameable, func(a, b model.ObjectID) int {
		return cmp.Compare(sacrificedForMana(sources, a), sacrificedForMana(sources, b))
	})
}

// AnnounceNamedToPay has player p name what the cost of the object has them name besides counters, among what they may name and then pay it ([NameableToPay], 601.2b, 602.2b),
// asked about the object given, as the spell or ability resolving that has them cast it is (608.2g), and returns it: none if there isn't enough for them to name,
// which [checkCost] refuses (118.3, 118.8).
func AnnounceNamedToPay(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, about model.ObjectID) []model.ObjectID {
	if pay.Cost().TapPower.Least > 0 {
		return announcePower(w, g, p, id, pay, x) // the cost of an activation only (crew), asked about its object
	}
	return announceAmong(g, p, pay.Cost(), NameableToPay(w, g, p, id, pay, x), about)
}

// announceAmong has player p name, among the nameable, as many as the cost has them name, asked about the object; none if there are fewer.
func announceAmong(g Asks, p model.PlayerID, cost model.Cost, nameable []model.ObjectID, about model.ObjectID) []model.ObjectID {
	n := namedCount(cost)
	if !namesSomething(cost) || len(nameable) < n {
		return nil
	}
	var purpose model.Purpose // none to choose an object, which pays nothing
	switch {
	case cost.SacrificeN.N > 0:
		purpose.Action = model.ActionSacrifice
	case cost.Return.N > 0:
		purpose.Action = model.ActionReturnToHand
	case cost.Discard.N > 0:
		purpose.Action = model.ActionDiscard
	}
	var named []model.ObjectID
	for _, o := range g.Choose(choices.Choice{Player: p, Object: about, Purpose: purpose, Options: choosing.ObjectOptions(nameable), Least: n, Most: n}) {
		named = append(named, o.Object)
	}
	return named
}

// namedCount returns how many objects a cost that counts them has its controller name besides counters (601.2b, 602.2b): the number they tap, sacrifice, return or discard,
// or the one they choose; 0 for none. A cost has one such part at most, as what they name is one list ([model.OracleCard.Check]).
func namedCount(c model.Cost) int {
	switch {
	case c.TapUntapped.N > 0:
		return c.TapUntapped.N
	case c.SacrificeN.N > 0:
		return c.SacrificeN.N
	case c.Return.N > 0:
		return c.Return.N
	case c.Discard.N > 0:
		return c.Discard.N
	case c.Choose != nil:
		return 1
	}
	return 0
}
