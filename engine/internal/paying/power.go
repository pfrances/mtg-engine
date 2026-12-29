package paying

// A cost that has its controller tap any number of permanents with total power N or greater (702.122a), as crew does.

import (
	"cmp"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/model"
)

// powerReading is what reading the power of permanents asks.
type powerReading interface {
	Characteristics(id model.ObjectID) layers.Characteristics
}

// powersOf returns the power of each of the permanents.
func powersOf(g powerReading, ids []model.ObjectID) map[model.ObjectID]int {
	powers := make(map[model.ObjectID]int, len(ids))
	for _, id := range ids {
		powers[id] = g.Characteristics(id).Power
	}
	return powers
}

// lowerPowers lowers each power to that of the permanent as the game is now, if it is lower.
func lowerPowers(g powerReading, powers map[model.ObjectID]int) {
	for id, power := range powers {
		powers[id] = min(power, g.Characteristics(id).Power)
	}
}

// powerSupposing is what reading the power of permanents as if others were tapped asks.
type powerSupposing interface {
	powerReading
	tapSupposing
}

// powersBrought returns what each of the permanents brings to a total power as the mana is paid by tapping the sources: the lower of its power now and once they are tapped,
// as the total has to be there both as the permanents are named and as they are tapped (601.2g-h). Every count of a total power is this one, so a set whose powers rise and fall
// by tapping may be refused although its sum now, its sum then or both reach the total. No known card does it.
func powersBrought(g powerSupposing, ids, sources []model.ObjectID) map[model.ObjectID]int {
	powers := powersOf(g, ids)
	if len(sources) > 0 {
		g.SupposeTapped(sources, func() { lowerPowers(g, powers) })
	}
	return powers
}

// totalPower returns what the powers of the permanents add up to, a negative one counting as negative (107.1b).
func totalPower(powers map[model.ObjectID]int, ids []model.ObjectID) int {
	total := 0
	for _, id := range ids {
		total += powers[id]
	}
	return total
}

// powerfulNaming returns permanents among what is left to name whose total power is least or greater, must among them if it isn't 0, the others of the greatest power first,
// only as many as it takes; ok is false if there are none. A permanent of no power or less is never among the others, as it adds nothing (107.1c).
func powerfulNaming(least int, left leftToName, must model.ObjectID) (named []model.ObjectID, ok bool) {
	total := 0
	if must != 0 {
		if !slices.Contains(left.ids, must) {
			return nil, false
		}
		named, total = append(named, must), left.power[must]
	}
	others := slices.Clone(left.ids)
	slices.SortStableFunc(others, func(a, b model.ObjectID) int { return cmp.Compare(left.power[b], left.power[a]) })
	for _, id := range others {
		if total >= least || left.power[id] <= 0 {
			break
		}
		if id != must {
			named, total = append(named, id), total+left.power[id]
		}
	}
	return named, total >= least
}

// announcePower has player p name any number of what they may name and then pay the cost with, their total power its least or greater (702.122a), asked about the object:
// one option for each, with what it brings as the mana of the naming put first is paid, so that naming them in order reaches the total with it. None if they can't pay.
func announcePower(g namedPaying, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int) []model.ObjectID {
	least := pay.Cost().TapPower.Least
	nameable := NameableToPay(g, p, id, pay, x)
	first, _ := payableNaming(g, p, id, pay, x, manaSources(g, p), 0) // the naming NameableToPay puts first, for the sources its payment taps
	left := leftToName{ids: nameable, power: powersBrought(g, nameable, first.tapped)}
	fewest, ok := powerfulNaming(least, left, 0)
	if !ok {
		return nil
	}
	options := choosing.ObjectOptions(nameable)
	for i := range options {
		options[i].Number = left.power[options[i].Object]
	}
	var named []model.ObjectID
	for _, o := range g.Choose(choices.Choice{Player: p, Object: id, Options: options, Least: len(fewest), Most: len(options), LeastTotal: least}) {
		named = append(named, o.Object)
	}
	return named
}
