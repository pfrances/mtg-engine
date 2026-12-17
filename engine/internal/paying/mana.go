package paying

import (
	"errors"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// colorSet is a set of colors (105.1); its zero value is the empty set.
type colorSet uint8

// colorsWhere returns the set of the five colors (105.1) the predicate holds for; colorless isn't one (105.2c).
func colorsWhere(f func(model.Color) bool) colorSet {
	var s colorSet
	for c := model.ColorWhite; c <= model.ColorGreen; c++ {
		if f(c) {
			s |= 1 << c
		}
	}
	return s
}

// allFiveColors returns the set of the five colors (105.1).
func allFiveColors() colorSet { return colorsWhere(func(model.Color) bool { return true }) }

// has reports whether the set holds the color, one of the five.
func (s colorSet) has(c model.Color) bool { return s&(1<<c) != 0 }

// ErrNoManaAbility is returned when a player taps for mana a permanent that has no "{T}: Add ..." mana ability (605.1a).
var ErrNoManaAbility = errors.New("permanent has no mana ability")

// ErrNoColorChosen is returned when a player activates a mana ability that adds mana of a color they choose without choosing one (605.3b).
var ErrNoColorChosen = errors.New("no color chosen for the mana")

// ErrColorCantBeAdded is returned when a player chooses a type of mana that the mana ability they activate can't add, such as colorless for one that adds mana of any color (106.1a).
var ErrColorCantBeAdded = errors.New("the ability can't add mana of that type")

// ErrColorNotInIdentity is returned when a player chooses a color outside their commander's color identity for an ability that adds mana of a color in it (903.4).
var ErrColorNotInIdentity = errors.New("color not in the commander's color identity")

// ManaChoice names the mana ability a player activates and holds the choices they make as it resolves (605.3b);
// its zero value activates the first ability and makes no other choice, which is all a basic land needs.
type ManaChoice struct {
	// Ability is the index, among the permanent's abilities as they are now, static ones included, of the mana ability the player activates; 0, the first, is a basic land's only one.
	Ability int
	// Color is the color the player chooses for an ability that adds one mana of a color of their choice,
	// such as Birds of Paradise's "{T}: Add one mana of any color" or Arcane Signet's "{T}: Add one mana of any color in your commander's color identity" (903.4);
	// an ability that makes no choice ignores it.
	Color model.Color
}

// manaAt returns the mana ability that is the one of the index among the abilities of an object with the characteristics (605.1a); nil if that one isn't, or there is none.
// The index is valid as long as the abilities are the same, within one decision.
func manaAt(c layers.Characteristics, i int) *cardtext.ManaDef {
	if i < 0 || i >= len(c.Abilities) {
		return nil
	}
	a, _ := c.Abilities[i].Def.(*cardtext.ManaDef)
	return a
}

// oneOf returns one mana of the chosen color, for an ability that adds one mana of a color among those of the set (605.3b), or why the choice is illegal.
func oneOf(colors colorSet, chosen model.Color) (model.Mana, error) {
	if chosen == 0 {
		return model.Mana{}, ErrNoColorChosen
	}
	if chosen < model.ColorWhite || chosen > model.ColorGreen || !colors.has(chosen) {
		return model.Mana{}, ErrColorCantBeAdded // 105.2c: colorless isn't a color
	}
	var mana model.Mana
	mana[chosen] = 1
	return mana, nil
}

// paidFor is what a player pays a cost for, which says whether the payment may be undone, and so which mana abilities the game may activate for it.
type paidFor int

const (
	// paidForProposal is a payment for the spell or ability a player casts or activates: if they can't complete it, it is reversed, and the payment canceled (601.2, 601.2h, 602.2, 734.1).
	paidForProposal paidFor = iota + 1
	// paidForEffect is a payment an effect asks for as it resolves, for which the player may activate mana abilities (117.1d, 608.2g, 118.12). The game never undoes it,
	// so it offers the [irreversible] mana abilities for it alone, which is its policy, not a rule ([manaAvailable], #368).
	paidForEffect
)

// manaSource is a permanent the game could tap for mana to pay a cost for its controller (601.2g), with what each way of activating its mana abilities adds.
type manaSource struct {
	id      model.ObjectID
	options []manaOption
}

// manaOption is one way of activating a mana ability: the ability, the color chosen for one that adds mana of a color of its controller's choice, and the mana it adds (605.3b).
type manaOption struct {
	ability int
	color   model.Color
	mana    model.Mana
}

// irreversible reports whether the mana ability has an effect the game can't take back: damage, such as Ancient Tomb's, or sacrificing its permanent, such as a Treasure's.
// The game never activates one for a cast that may turn out illegal (see [manaAvailable]), but does for a payment an effect asks for (see [paidForEffect]).
func irreversible(a *cardtext.ManaDef) bool { return a.Damage > 0 || a.Cost.SacrificeSelf }

// withoutTapped returns the sources but for the permanents that paying the cost taps, whose ability it is or which its controller names (118.3): the mana of one, once tapped for it, couldn't be spent
// on a cost it could no longer be tapped for. It is the only place that excludes them.
func withoutTapped(sources []manaSource, id model.ObjectID, pay payment.Payment) []manaSource {
	tapped := pay.Tapped(id)
	if len(tapped) == 0 {
		return sources
	}
	return slices.DeleteFunc(slices.Clone(sources), func(s manaSource) bool { return slices.Contains(tapped, s.id) })
}

// canPayWith reports whether the mana in the pool, with one way of activating each of the sources at most, pays the cost, X already a number (118.3, 107.3a):
// whether some choice of the colors of the sources pays every mana symbol, and the generic mana with what is left.
func canPayWith(pool model.Mana, cost model.ManaCost, sources []manaSource) bool {
	need := unpaid(cost, pool)
	if need == (model.ManaCost{}) {
		return true
	}
	type state struct {
		source int
		need   model.ManaCost
	}
	failed := map[state]bool{} // what is left to pay, which the sources from that one on can't pay
	var pays func(i int, need model.ManaCost) bool
	pays = func(i int, need model.ManaCost) bool {
		if need == (model.ManaCost{}) {
			return true
		}
		if i == len(sources) || failed[state{i, need}] {
			return false
		}
		for _, o := range sources[i].options { // mana added never makes a cost harder to pay, so each source is used
			if pays(i+1, unpaid(need, o.mana)) {
				return true
			}
		}
		failed[state{i, need}] = true
		return false
	}
	return pays(0, need)
}

// canPayPhyrexian reports whether a player who can pay that much life can pay the cost, with X at x, whose Phyrexian mana symbols each get paid with mana of its color or 2 life (107.4f):
// the mana as [canPayWith] says, and the life of the symbols paid with it, with the life the cost already has them pay, being at most the life they can pay (119.4).
// A cost without such a symbol is paid the one way it has. A life total at or below 0 pays no life but 0.
func canPayPhyrexian(pool model.Mana, pay payment.Payment, x, life int, sources []manaSource) bool {
	mana := pay.Cost().Mana
	for color, n := range mana.Phyrexian {
		if n > 0 {
			return canPayPhyrexian(pool, pay.PayingWithMana(model.Color(color)), x, life, sources) || canPayPhyrexian(pool, pay.PayingWithLife(model.Color(color)), x, life, sources)
		}
	}
	due := pay.Life(x)
	return (due <= 0 || life >= due) && canPayWith(pool, mana.WithX(x), sources)
}

// unpaid returns what is left of the cost once the mana pays what it can: each mana symbol with mana of its type, then the generic mana with the rest (107.4).
func unpaid(cost model.ManaCost, mana model.Mana) model.ManaCost {
	rest := 0
	for color, n := range mana {
		paid := min(n, cost.Symbols[color])
		cost.Symbols[color] -= paid
		rest += n - paid
	}
	cost.Generic = max(cost.Generic-rest, 0)
	return cost
}

// withMana returns the pool with the mana added.
func withMana(pool model.Mana, mana model.Mana) model.Mana {
	pool.Add(mana)
	return pool
}

// shortfall returns how much mana the pool lacks to pay the cost: colored symbols it holds none of, and generic mana beyond what is left.
func shortfall(cost model.ManaCost, pool model.Mana) int {
	missing, left := 0, 0
	for color, n := range cost.Symbols {
		missing += max(n-pool[color], 0)
		left += max(pool[color]-n, 0)
	}
	return missing + max(cost.Generic-left, 0)
}
