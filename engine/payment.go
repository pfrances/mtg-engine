package engine

import "mtg-engine/model"

// payment is a cost as its controller pays it (601.2h, 602.2b, 608.2d): its mana symbols as the mana they may spend pays them (609.4b), its Phyrexian ones as they announced
// paying them (107.4f, 601.2b), and what they named of it (602.2b). None of it changes the cost, which [Action.Cost] and [Game.CastCost] show (609.4b for the spend).
// [paying] makes one; [costs.checkCost] checks it and [costs.payCost] pays it. Only its constructor and its methods name its fields; a method that changes
// the payment returns the changed one.
type payment struct {
	// cost is the cost with its mana as it is paid: [paying] and the Phyrexian announcement rewrite its Mana; the rest is the cost's.
	cost Cost
	// named is what the cost has its controller name, as they named it (601.2b, 602.2b): the permanent they tap, those they sacrifice, or the object they choose ([toName] says how many).
	named []ObjectID
	// removed is the counters the cost has its controller remove from among the permanents, as they named them (602.2b): one option of [OptionKindCounter] each.
	removed []Option
	// lifeSymbols is how many Phyrexian mana symbols its controller announced paying with life (601.2b, 107.4f).
	lifeSymbols int
	// spend is how its controller may spend mana to pay it (609.4b).
	spend model.SpendAsThough
}

// phyrexianLife is the life that pays a Phyrexian mana symbol instead of mana (107.4f).
const phyrexianLife = 2

// paying returns the payment of the cost by a controller who may spend mana so (609.4b): each mana symbol any mana may then pay is paid as generic mana is,
// and a Phyrexian one paid with mana will be too ([payment.PayingWithMana]). Every check and payment of the cost reads it, from the check that the player can afford it to the mana they pay.
// Only the symbols [model.SpendAsThough.AnyManaPays] names are converted: never {S} (107.4h), and a restriction on how mana may be spent would still apply to the generic mana
// (Mycosynth Lattice's ruling of 2004-12-01).
func paying(c Cost, s model.SpendAsThough) payment {
	pay := payment{cost: c, spend: s}
	if s == 0 {
		return pay
	}
	for color, n := range c.Mana.Symbols {
		if n > 0 && s.AnyManaPays(Color(color)) {
			pay.cost.Mana.Generic += n
			pay.cost.Mana.Symbols[color] = 0
		}
	}
	return pay
}

// PayingWithMana returns the payment with one of its Phyrexian mana symbols of the color paid with one mana of that color (107.4f), or with any mana if the cost can be so paid (609.4b).
func (pay payment) PayingWithMana(color Color) payment {
	pay.cost.Mana.Phyrexian[color]--
	if pay.spend.AnyManaPays(color) {
		pay.cost.Mana.Generic++
	} else {
		pay.cost.Mana.Symbols[color]++
	}
	return pay
}

// PayingWithLife returns the payment with one of its Phyrexian mana symbols of the color paid with 2 life (107.4f).
func (pay payment) PayingWithLife(color Color) payment {
	pay.cost.Mana.Phyrexian[color]--
	pay.lifeSymbols++
	return pay
}

// Naming returns the payment with what its controller names for the cost (601.2b, 602.2b), which [costs.checkNamed] checks.
func (pay payment) Naming(named []ObjectID) payment {
	pay.named = named
	return pay
}

// Removing returns the payment with the counters its controller names to remove from among the permanents (602.2b), which [costs.checkCost] checks.
func (pay payment) Removing(counters []Option) payment {
	pay.removed = counters
	return pay
}

// Cost returns the cost with its mana as it is paid.
func (pay payment) Cost() Cost { return pay.cost }

// Named returns what its controller named for the cost besides counters (601.2b, 602.2b).
func (pay payment) Named() []ObjectID { return pay.named }

// Removed returns the counters its controller named to remove from among the permanents (602.2b), one option of [OptionKindCounter] each.
func (pay payment) Removed() []Option { return pay.removed }

// LifeSymbols returns how many Phyrexian mana symbols of the cost are paid with life (107.4f), which compleated counts (702.150a).
func (pay payment) LifeSymbols() int { return pay.lifeSymbols }

// PaysLife reports whether the payment may have its controller pay life, with the value x announced for X (119.4): life to pay, or a Phyrexian mana symbol, which 2 life may pay (107.4f).
func (pay payment) PaysLife(x int) bool {
	return pay.Life(x) > 0 || pay.cost.Mana.Phyrexian != (Mana{})
}

// Life returns the life the payment has its controller pay, with the value x announced for X (119.4).
func (pay payment) Life(x int) int { return pay.cost.Life.WithX(x) + pay.lifeSymbols*phyrexianLife }

// Tapped returns the permanents paying the cost taps (107.5, 118.3): the source, whose ability the cost is of, for its {T}, and the one its controller names to tap.
func (pay payment) Tapped(source ObjectID) []ObjectID {
	var ids []ObjectID
	if pay.cost.Tap {
		ids = append(ids, source)
	}
	if pay.cost.TapUntapped != nil {
		ids = append(ids, pay.named...)
	}
	return ids
}

// Sacrificed returns the permanents paying the cost sacrifices (701.21a): those its controller names for it, and the source, whose ability the cost is of, if it says so.
func (pay payment) Sacrificed(source ObjectID) []ObjectID {
	var ids []ObjectID
	if pay.cost.SacrificeN.N > 0 {
		ids = append(ids, pay.named...)
	}
	if pay.cost.SacrificeSelf {
		ids = append(ids, source)
	}
	return ids
}
