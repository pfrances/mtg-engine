// Package payment is a cost as its controller pays it (601.2h, 602.2b, 608.2d), as casting a spell, activating an ability and the paying of costs each name it.
// It says what pays each mana symbol (107.4f, 609.4b), and asks the game for nothing: whether its controller can pay it is the paying of costs'.
package payment

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// Payment is a cost as its controller pays it (601.2h, 602.2b, 608.2d): its mana symbols as the mana they may spend pays them (609.4b), its hybrid and Phyrexian ones as they announced
// paying them (107.4e-f, 601.2b), and what they named of it (602.2b). None of it changes the cost, which engine.Action.Cost and engine.Game.CastCost show (609.4b for the spend).
// [Of] makes one; a method that changes the payment returns the changed one.
type Payment struct {
	// cost is the cost with its mana as announced: [Of] and the announcements of hybrid and Phyrexian symbols rewrite its Mana; the rest is the cost's.
	// The generic mana improvised is still in it: [Payment.Mana] takes it off.
	cost model.Cost
	// named is what the cost has its controller name, as they named it (601.2b, 602.2b): the permanents they tap, sacrifice or return, the cards they discard, or the object they choose (the paying of costs says how many).
	named []model.ObjectID
	// removed is the counters the cost has its controller remove from among the permanents, as they named them (602.2b): one option of [choices.OptionKindCounter] each.
	removed []choices.Option
	// lifeSymbols is how many Phyrexian mana symbols its controller announced paying with life (601.2b, 107.4f).
	lifeSymbols int
	// spend is how its controller may spend mana to pay it (609.4b).
	spend model.SpendAsThough
	// use is what the cost is of, which tells what mana may be spent on it (106.6).
	use model.ManaUse
	// kept is the mana symbols of what the cost is paid toward, a mana ability's for a spell say: its generic mana is paid with that mana last (601.2g-h).
	kept model.Mana
	// improvise is whether the spell has improvise (702.126a); improvisable are then the artifacts its controller may still tap for its generic mana, and improvised those they tap.
	improvise                bool
	improvisable, improvised []model.ObjectID
}

// PhyrexianLife is the life that pays a Phyrexian mana symbol instead of mana (107.4f).
const PhyrexianLife = 2

// Of returns the payment of the cost by a controller who may spend mana so (609.4b): each mana symbol any mana may then pay is paid as generic mana is,
// and a Phyrexian one paid with mana will be too ([Payment.PayingWithMana]). A hybrid symbol is one if any mana may pay either of its halves (107.4e), and then has nothing to announce.
// Every check and payment of the cost reads it, from the check that the player can afford it to the mana they pay.
// Only the symbols [model.SpendAsThough.AnyManaPays] names are converted: never {S} (107.4h), and a restriction on how mana may be spent would still apply to the generic mana
// (Mycosynth Lattice's ruling of 2004-12-01).
func Of(c model.Cost, s model.SpendAsThough) Payment {
	pay := Payment{cost: c, spend: s}
	if s == 0 {
		return pay
	}
	for color, n := range c.Mana.Symbols {
		if n > 0 && s.AnyManaPays(model.Color(color)) {
			pay.cost.Mana.Generic += n
			pay.cost.Mana.Symbols[color] = 0
		}
	}
	for h, n := range c.Mana.Hybrid {
		if n == 0 {
			continue
		}
		if halves := model.HybridSymbol(h).Halves(); s.AnyManaPays(halves[0]) || s.AnyManaPays(halves[1]) {
			pay.cost.Mana.Generic += int(n)
			pay.cost.Mana.Hybrid[h] = 0
		}
	}
	return pay
}

// PayingHybrid returns the payment with one of its hybrid mana symbols paid with one mana of the color, one of its halves (107.4e).
func (pay Payment) PayingHybrid(symbol model.HybridSymbol, color model.Color) Payment {
	pay.cost.Mana.Hybrid[symbol]--
	pay.cost.Mana.Symbols[color]++
	return pay
}

// PayingWithMana returns the payment with one of its Phyrexian mana symbols of the color paid with one mana of that color (107.4f), or with any mana if the cost can be so paid (609.4b).
func (pay Payment) PayingWithMana(color model.Color) Payment {
	pay.cost.Mana.Phyrexian[color]--
	if pay.spend.AnyManaPays(color) {
		pay.cost.Mana.Generic++
	} else {
		pay.cost.Mana.Symbols[color]++
	}
	return pay
}

// PayingWithLife returns the payment with one of its Phyrexian mana symbols of the color paid with 2 life (107.4f).
func (pay Payment) PayingWithLife(color model.Color) Payment {
	pay.cost.Mana.Phyrexian[color]--
	pay.lifeSymbols++
	return pay
}

// For returns the payment of the cost of the use, which restrictions on spending mana read (106.6).
func (pay Payment) For(use model.ManaUse) Payment {
	pay.use = use
	return pay
}

// Keeping returns the payment of a cost paid toward another with these mana symbols, whose mana pays generic mana last (601.2g-h).
func (pay Payment) Keeping(symbols model.Mana) Payment {
	pay.kept = symbols
	return pay
}

// Improvising returns the payment of a spell with improvise (702.126a), whose artifacts the paying of costs then gives it ([Payment.OfferingToImprovise]).
func (pay Payment) Improvising() Payment {
	pay.improvise = true
	return pay
}

// OfferingToImprovise returns the payment with the artifacts its controller may tap for its generic mana, none unless it improvises.
func (pay Payment) OfferingToImprovise(artifacts []model.ObjectID) Payment {
	if pay.improvise {
		pay.improvisable = artifacts
	}
	return pay
}

// Improvisable returns the artifacts its controller may still tap for its generic mana (702.126a), but those they named for another part of the cost.
func (pay Payment) Improvisable() []model.ObjectID {
	if !TapsNamed(pay.cost) || len(pay.named) == 0 {
		return pay.improvisable
	}
	return slices.DeleteFunc(slices.Clone(pay.improvisable), func(id model.ObjectID) bool { return slices.Contains(pay.named, id) })
}

// Improvise returns the payment with those artifacts tapped, each rather than one generic mana (702.126a-b): no more than its generic mana.
func (pay Payment) Improvise(artifacts ...model.ObjectID) Payment {
	pay.improvised = append(slices.Clip(pay.improvised), artifacts...)
	pay.improvisable = slices.DeleteFunc(slices.Clone(pay.improvisable), func(id model.ObjectID) bool { return slices.Contains(artifacts, id) })
	return pay
}

// Improvises reports whether the payment is of a spell with improvise.
func (pay Payment) Improvises() bool { return pay.improvise }

// Mana returns the mana the payment has its controller pay, with the value x announced for X: the cost's, but the generic mana they improvised (702.126a).
func (pay Payment) Mana(x int) model.ManaCost {
	mana := pay.cost.Mana.WithX(x)
	mana.Generic -= len(pay.improvised)
	return mana
}

// Kept returns the mana symbols of what the cost is paid toward; none for a cost paid for itself.
func (pay Payment) Kept() model.Mana { return pay.kept }

// Use returns what the cost is of.
func (pay Payment) Use() model.ManaUse { return pay.use }

// Naming returns the payment with what its controller names for the cost (601.2b, 602.2b), which the paying of costs checks.
func (pay Payment) Naming(named []model.ObjectID) Payment {
	pay.named = named
	return pay
}

// Removing returns the payment with the counters its controller names to remove from among the permanents (602.2b), which the paying of costs checks.
func (pay Payment) Removing(counters []choices.Option) Payment {
	pay.removed = counters
	return pay
}

// Cost returns the cost with its mana as it is paid.
func (pay Payment) Cost() model.Cost { return pay.cost }

// Named returns what its controller named for the cost besides counters (601.2b, 602.2b).
func (pay Payment) Named() []model.ObjectID { return pay.named }

// Removed returns the counters its controller named to remove from among the permanents (602.2b), one option of [choices.OptionKindCounter] each.
func (pay Payment) Removed() []choices.Option { return pay.removed }

// LifeSymbols returns how many Phyrexian mana symbols of the cost are paid with life (107.4f), which compleated counts (702.150a).
func (pay Payment) LifeSymbols() int { return pay.lifeSymbols }

// PaysLife reports whether the payment may have its controller pay life, with the value x announced for X (119.4): life to pay, or a Phyrexian mana symbol, which 2 life may pay (107.4f).
func (pay Payment) PaysLife(x int) bool {
	return pay.Life(x) > 0 || pay.cost.Mana.Phyrexian != (model.Mana{})
}

// Life returns the life the payment has its controller pay, with the value x announced for X (119.4).
func (pay Payment) Life(x int) int { return pay.cost.LifeFor(x) + pay.lifeSymbols*PhyrexianLife }

// TapsNamed reports whether paying the cost taps what its controller names (118.3).
// It is a function, as a method would join the public API through [model.Cost].
func TapsNamed(c model.Cost) bool {
	return c.TapPower.Least > 0 || c.TapUntapped.N > 0
}

// Tapped returns the permanents paying the cost taps (107.5, 118.3): the source, whose ability the cost is of, for its {T}, those its controller names to tap, and those they improvise.
func (pay Payment) Tapped(source model.ObjectID) []model.ObjectID {
	var ids []model.ObjectID
	if pay.cost.Tap {
		ids = append(ids, source)
	}
	if TapsNamed(pay.cost) {
		ids = append(ids, pay.named...)
	}
	return append(ids, pay.improvised...)
}

// Sacrificed returns the permanents paying the cost sacrifices (701.21a): those its controller names for it, and the source, whose ability the cost is of, if it says so.
func (pay Payment) Sacrificed(source model.ObjectID) []model.ObjectID {
	var ids []model.ObjectID
	if pay.cost.SacrificeN.N > 0 {
		ids = append(ids, pay.named...)
	}
	if pay.cost.SacrificeSelf {
		ids = append(ids, source)
	}
	return ids
}

// Returned returns the permanents paying the cost returns to their owners' hands (400.3): those its controller names for it.
func (pay Payment) Returned() []model.ObjectID {
	if pay.cost.Return.N == 0 {
		return nil
	}
	return pay.named
}

// Discarded returns the cards paying the cost discards (701.9a): those its controller names for it, and the source, whose ability the cost is of, if it says so.
func (pay Payment) Discarded(source model.ObjectID) []model.ObjectID {
	var ids []model.ObjectID
	if pay.cost.Discard.N > 0 {
		ids = append(ids, pay.named...)
	}
	if pay.cost.DiscardSelf {
		ids = append(ids, source)
	}
	return ids
}
