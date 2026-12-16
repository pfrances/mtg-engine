package engine

import "mtg-engine/model"

// payment is a cost as its controller pays it (601.2h, 602.2b, 608.2d): its mana symbols as the mana they may spend pays them (609.4b), its Phyrexian ones as they announced
// paying them (107.4f, 601.2b), and what they named of it (602.2b). None of it changes the cost, which [Action.Cost] and [Game.CastCost] show (609.4b for the spend).
// [paying] makes one; [costs.checkCost] checks it and [costs.payCost] pays it.
type payment struct {
	// Cost is the cost with its mana as it is paid: [paying] and the Phyrexian announcement rewrite its Mana; the rest is the cost's.
	Cost

	// named is what the cost has its controller name, as they named it (601.2b, 602.2b): the permanent they tap, those they sacrifice, or the object they choose ([toName] says how many).
	named []ObjectID
	// removed is the counters the cost has its controller remove from among the permanents, as they named them (602.2b): one option of [OptionKindCounter] each.
	removed []Option
	// phyrexianLife is the life the cost has its controller pay for the Phyrexian mana symbols they announced paying with life (601.2b, 107.4f).
	phyrexianLife int
	// spend is how its controller may spend mana to pay it (609.4b).
	spend model.SpendAsThough
}

// paying returns the payment of the cost by a controller who may spend mana so (609.4b): each mana symbol any mana may then pay is paid as generic mana is,
// and a Phyrexian one paid with mana will be too ([payment.payingWithMana]). Every check and payment of the cost reads it, from the check that the player can afford it to the mana they pay.
// Only the symbols [model.SpendAsThough.AnyManaPays] names are converted: never {S} (107.4h), and a restriction on how mana may be spent would still apply to the generic mana
// (Mycosynth Lattice's ruling of 2004-12-01).
func paying(c Cost, s model.SpendAsThough) payment {
	pay := payment{Cost: c, spend: s}
	if s == 0 {
		return pay
	}
	for color, n := range pay.Mana.Symbols {
		if n > 0 && s.AnyManaPays(Color(color)) {
			pay.Mana.Generic += n
			pay.Mana.Symbols[color] = 0
		}
	}
	return pay
}

// payingWithMana returns the payment with one of its Phyrexian mana symbols of the color paid with one mana of that color (107.4f), or with any mana if the cost can be so paid (609.4b).
func (pay payment) payingWithMana(color Color) payment {
	pay.Mana.Phyrexian[color]--
	if pay.spend.AnyManaPays(color) {
		pay.Mana.Generic++
	} else {
		pay.Mana.Symbols[color]++
	}
	return pay
}

// payingWithLife returns the payment with one of its Phyrexian mana symbols of the color paid with 2 life (107.4f).
func (pay payment) payingWithLife(color Color) payment {
	pay.Mana.Phyrexian[color]--
	pay.phyrexianLife += phyrexianLife
	return pay
}

// paysLife reports whether the payment may have its controller pay life, with the value x announced for X (119.4): life to pay, or a Phyrexian mana symbol, which 2 life may pay (107.4f).
func (pay payment) paysLife(x int) bool { return pay.life(x) > 0 || pay.Mana.Phyrexian != (Mana{}) }

// life returns the life the payment has its controller pay, with the value x announced for X (119.4).
func (pay payment) life(x int) int { return pay.Life.WithX(x) + pay.phyrexianLife }

// naming returns the payment with what its controller names for the cost (601.2b, 602.2b), which [costs.checkNamed] checks.
func (pay payment) naming(named []ObjectID) payment {
	pay.named = named
	return pay
}

// tapped returns the permanents paying the cost taps (107.5, 118.3): the source, whose ability the cost is of, for its {T}, and the one its controller names to tap.
func (pay payment) tapped(source ObjectID) []ObjectID {
	var ids []ObjectID
	if pay.Tap {
		ids = append(ids, source)
	}
	if pay.TapUntapped != nil {
		ids = append(ids, pay.named...)
	}
	return ids
}

// sacrificed returns the permanents paying the cost sacrifices (701.21a): those its controller names for it, and the source, whose ability the cost is of, if it says so.
func (pay payment) sacrificed(source ObjectID) []ObjectID {
	var ids []ObjectID
	if pay.SacrificeN.N > 0 {
		ids = append(ids, pay.named...)
	}
	if pay.SacrificeSelf {
		ids = append(ids, source)
	}
	return ids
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
