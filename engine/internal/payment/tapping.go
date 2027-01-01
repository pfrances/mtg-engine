package payment

import (
	"slices"

	"mtg-engine/model"
)

// Tapping is the abilities of a spell whose caster may tap permanents rather than pay its mana: convoke (702.51a) and improvise (702.126a).
// A second instance of either adds nothing (702.51d, 702.126c).
type Tapping struct{ Convoke, Improvise bool }

// TappingOf returns those the keywords of a spell give it.
func TappingOf(keywords model.KeywordSet) Tapping {
	return Tapping{Convoke: keywords.Has(model.KeywordConvoke), Improvise: keywords.Has(model.KeywordImprovise)}
}

// Helper is a permanent the caster of the spell may tap rather than pay one of its mana: any helper pays a generic mana, and a convoking creature
// a colored mana of one of its colors as well (702.51a).
type Helper struct {
	Permanent model.ObjectID
	Colors    model.Colors
	// Convokes says that it is a creature tapped to convoke the spell, not an artifact tapped to improvise it (702.51c).
	Convokes bool
}

// Tap is a helper tapped to pay one mana, of the color Pays, or generic for none.
type Tap struct {
	Permanent model.ObjectID
	Pays      model.Color
	// Convokes is the helper's.
	Convokes bool
}

// helping is what a payment keeps of the taps that pay for mana of a spell.
type helping struct {
	tapping Tapping
	// helpers are the permanents that may still be tapped, and taps those that are.
	helpers []Helper
	taps    []Tap
	// anyMana is the colored mana symbols of the cost that are paid as generic mana is, as any mana may pay them (609.4b):
	// the cost still has them, so only a creature of their color pays them by being tapped (702.51a, 702.126a).
	anyMana model.ManaCost
}

// Tapping returns the payment of a spell with those abilities, whose helpers the paying of costs then gives it ([Payment.Offering]).
func (pay Payment) Tapping(t Tapping) Payment {
	pay.help.tapping = t
	return pay
}

// TappingAbilities returns what lets permanents be tapped for the mana of the spell.
func (pay Payment) TappingAbilities() Tapping { return pay.help.tapping }

// Offering returns the payment with the permanents its caster may tap for its mana, none unless the spell lets them.
func (pay Payment) Offering(helpers []Helper) Payment {
	if pay.help.tapping != (Tapping{}) {
		pay.help.helpers = helpers
	}
	return pay
}

// Helpers returns the permanents its caster may still tap for its mana, but those they named for another part of the cost.
func (pay Payment) Helpers() []Helper {
	if !TapsNamed(pay.cost) || len(pay.named) == 0 {
		return pay.help.helpers
	}
	return slices.DeleteFunc(slices.Clone(pay.help.helpers), func(h Helper) bool { return slices.Contains(pay.named, h.Permanent) })
}

// TapsBy returns what tapping the helper could pay now, with the value x announced for X: a mana of each of its colors the cost still has, then a generic one.
func (pay Payment) TapsBy(h Helper, x int) []Tap {
	left, claimed := pay.leftAfterTaps(x)
	var taps []Tap
	for color := model.ColorWhite; color < model.ColorColorless; color++ {
		if h.Colors.Has(color) && (left.Symbols[color] > 0 || assignable(append(slices.Clip(claimed), color), pay.help.anyMana)) {
			taps = append(taps, Tap{Permanent: h.Permanent, Pays: color, Convokes: h.Convokes})
		}
	}
	if left.Generic > symbols(pay.help.anyMana)-len(claimed) {
		taps = append(taps, Tap{Permanent: h.Permanent, Convokes: h.Convokes})
	}
	return taps
}

// Tap returns the payment with the helper of the tap, one of [Payment.TapsBy], tapped rather than pay that mana (702.51b, 702.126b).
func (pay Payment) Tap(t Tap) Payment {
	pay.help.taps = append(slices.Clip(pay.help.taps), t)
	pay.help.helpers = slices.DeleteFunc(slices.Clone(pay.help.helpers), func(h Helper) bool { return h.Permanent == t.Permanent })
	return pay
}

// Convoked returns the creatures tapped to pay mana of the spell by convoking it (702.51c).
func (pay Payment) Convoked() []model.ObjectID {
	var ids []model.ObjectID
	for _, t := range pay.help.taps {
		if t.Convokes {
			ids = append(ids, t.Permanent)
		}
	}
	return ids
}

// ColorsTapped returns how many of the helpers tapped pay a mana of each color.
func (pay Payment) ColorsTapped() model.Mana {
	var colors model.Mana
	for _, t := range pay.help.taps {
		if t.Pays != 0 {
			colors[t.Pays]++
		}
	}
	return colors
}

// tapped returns the helpers tapped.
func (pay Payment) tapped() []model.ObjectID {
	var ids []model.ObjectID
	for _, t := range pay.help.taps {
		ids = append(ids, t.Permanent)
	}
	return ids
}

// leftAfterTaps returns the mana of the cost, with the value x announced for X, that the taps leave to pay with mana,
// and the colors of those that pay a colored symbol any mana may pay, which is generic mana of it (609.4b).
func (pay Payment) leftAfterTaps(x int) (left model.ManaCost, claimed []model.Color) {
	left = pay.cost.Mana.WithX(x)
	for _, t := range pay.help.taps {
		switch {
		case t.Pays != 0 && left.Symbols[t.Pays] > 0:
			left.Symbols[t.Pays]--
		case t.Pays != 0:
			claimed = append(claimed, t.Pays)
			left.Generic--
		default:
			left.Generic--
		}
	}
	return left, claimed
}

// assignable reports whether each color can be paid with a symbol of its own among those of the cost, a hybrid one taking either of its halves (107.4e).
func assignable(colors []model.Color, cost model.ManaCost) bool {
	if len(colors) == 0 {
		return true
	}
	color, rest := colors[0], colors[1:]
	if cost.Symbols[color] > 0 {
		cost.Symbols[color]--
		if assignable(rest, cost) {
			return true
		}
		cost.Symbols[color]++
	}
	for h, n := range cost.Hybrid {
		if halves := model.HybridSymbol(h).Halves(); n > 0 && (halves[0] == color || halves[1] == color) {
			cost.Hybrid[h]--
			if assignable(rest, cost) {
				return true
			}
			cost.Hybrid[h]++
		}
	}
	return false
}

// symbols returns how many colored and hybrid mana symbols the cost has.
func symbols(c model.ManaCost) int {
	n := 0
	for _, s := range c.Symbols {
		n += s
	}
	for _, h := range c.Hybrid {
		n += int(h)
	}
	return n
}
