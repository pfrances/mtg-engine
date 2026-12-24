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

// manaSource is a permanent the game could tap for mana to pay a cost for its controller (601.2g), with what each way of activating its mana abilities adds.
type manaSource struct {
	id      model.ObjectID
	options []manaOption
}

// manaOption is one way of activating a mana ability: the ability, the color chosen for one that adds mana of a color of its controller's choice, the mana it adds (605.3b),
// whether its cost sacrifices its permanent, and the terms its mana carries, nil for none (106.6).
type manaOption struct {
	ability   int
	color     model.Color
	mana      model.Mana
	sacrifice bool
	terms     *model.ManaTerms
}

// irreversible reports whether the mana ability has an effect the game can't take back: damage, such as Ancient Tomb's, or sacrificing its permanent, such as a Treasure's.
// With priority the game never activates one, and for a payment asked while no player has priority it does (see [manaSources]).
func irreversible(a *cardtext.ManaDef) bool { return a.Damage > 0 || a.Cost.SacrificeSelf }

// usableSources returns the sources whose mana can be spent on the cost, of the object, and leave it payable (118.3, 601.2h): not mana the player may not spend on it (106.6),
// not the permanents that paying it taps, whose ability it is or which its controller names, as they couldn't be tapped for it once tapped for mana; nor a mana ability that sacrifices
// a permanent the cost sacrifices, a Treasure's, as none would be left to sacrifice. It is the only place that excludes them.
func usableSources(g spendRestricting, p model.PlayerID, sources []manaSource, id model.ObjectID, pay payment.Payment) []manaSource {
	tapped, sacrificed := pay.Tapped(id), pay.Sacrificed(id)
	restricted := func(s manaSource) bool {
		return slices.ContainsFunc(s.options, func(o manaOption) bool { return o.terms != nil })
	}
	if len(tapped) == 0 && len(sacrificed) == 0 && !slices.ContainsFunc(sources, restricted) {
		return sources
	}
	usable := make([]manaSource, 0, len(sources))
	for _, s := range sources {
		if slices.Contains(tapped, s.id) {
			continue
		}
		leaves := slices.Contains(sacrificed, s.id)
		refused := func(o manaOption) bool {
			return leaves && o.sacrifice || o.terms != nil && !g.Allows(p, *o.terms, pay.Use())
		}
		if slices.ContainsFunc(s.options, refused) {
			s.options = slices.DeleteFunc(slices.Clone(s.options), refused) // a new list: the source's is the caller's
		}
		if len(s.options) > 0 {
			usable = append(usable, s)
		}
	}
	return usable
}

// sacrificedForMana returns 1 if one of the sources is the permanent and a mana ability of it sacrifices it, and 0 otherwise.
func sacrificedForMana(sources []manaSource, id model.ObjectID) int {
	for _, s := range sources {
		if s.id == id && slices.ContainsFunc(s.options, func(o manaOption) bool { return o.sacrifice }) {
			return 1
		}
	}
	return 0
}

// canPayWith reports whether the mana in the pool, with one way of activating each of the sources at most, pays the cost, X already a number (118.3, 107.3a):
// whether some choice of the colors of the sources pays every mana symbol, and the generic mana with what is left. With a limit, the sources tapped for it must also be ones it accepts.
//
// It searches which source to tap which way, and leaves a source out if its mana pays nothing still unpaid. What no way of paying the mana goes on from is remembered.
// Which sources are tapped matters to a limit, so it is asked of each set tried, but of one only among those that sources alike make.
// What it tries still grows as the number of ways to choose the sources among those unlike each other, when the limit accepts none.
func canPayWith(pool model.Mana, cost model.ManaCost, sources []manaSource, limit tapLimit) bool {
	need := unpaid(cost, pool)
	if need == (model.ManaCost{}) {
		return limit.stays == nil || limit.stays(nil)
	}
	var twin []bool // of each source, whether it is alike the one before it
	if limit.stays != nil {
		sources, twin = limit.grouped(sources)
	}
	isTwin := func(i int) bool { return i < len(twin) && twin[i] }
	type state struct {
		source, least int
		need          model.ManaCost
	}
	failed := map[state]bool{} // from which the sources from that one on can't pay what is left
	var tapped []model.ObjectID
	paid := 0 // the times the mana was paid
	// pays takes the sources from i on, the one at i being activated no earlier in its options than least: sources alike are tapped first ones first, in the order of their options.
	var pays func(i, least int, need model.ManaCost) bool
	pays = func(i, least int, need model.ManaCost) bool {
		if need == (model.ManaCost{}) {
			paid++
			return limit.stays == nil || limit.stays(tapped)
		}
		at := state{i, least, need}
		if i == len(sources) || failed[at] {
			return false
		}
		before, used := paid, false
		options := sources[i].options
		for j := least; j < len(options); j++ {
			after := unpaid(need, options[j].mana)
			if after == need || slices.ContainsFunc(options[least:j], func(e manaOption) bool { return unpaid(need, e.mana) == after }) {
				continue // it pays nothing, or what an earlier way pays
			}
			used = true
			next := 0
			if isTwin(i + 1) {
				next = j
			}
			if limit.stays != nil {
				tapped = append(tapped, sources[i].id)
			}
			found := pays(i+1, next, after)
			if limit.stays != nil {
				tapped = tapped[:len(tapped)-1]
			}
			if found {
				return true
			}
		}
		if !used || limit.stays != nil { // with no limit, leaving out a source that pays never helps, as mana added never makes a cost harder to pay
			untapped := i + 1 // those alike it are left untapped with it
			for isTwin(untapped) {
				untapped++
			}
			if pays(untapped, 0, need) {
				return true
			}
		}
		if paid == before {
			failed[at] = true
		}
		return false
	}
	return pays(0, 0, need)
}

// tapLimit is what a cost that names permanents asks of the sources tapped for its mana (601.2g-h); its zero value asks nothing.
type tapLimit struct {
	stays func(tapped []model.ObjectID) bool // whether what is named is still nameable once they are tapped
	alike func(a, b model.ObjectID) bool     // whether tapping one of two sources or the other is the same to stays
}

// grouped returns the sources with those alike next to each other, and of each whether it is alike the one before it.
func (l tapLimit) grouped(sources []manaSource) ([]manaSource, []bool) {
	rest := slices.Clone(sources)
	grouped := make([]manaSource, 0, len(sources))
	twin := make([]bool, 0, len(sources))
	for len(rest) > 0 {
		first := rest[0]
		grouped, twin = append(grouped, first), append(twin, false)
		others := rest[:0]
		for _, s := range rest[1:] {
			if slices.Equal(s.options, first.options) && l.alike(first.id, s.id) {
				grouped, twin = append(grouped, s), append(twin, true)
			} else {
				others = append(others, s)
			}
		}
		rest = others
	}
	return grouped, twin
}

// firstAlike returns, for each of the sources alike one before it, the first it is alike; none for a limit that asks nothing.
func (l tapLimit) firstAlike(sources []manaSource) map[model.ObjectID]model.ObjectID {
	if l.stays == nil {
		return nil
	}
	grouped, twin := l.grouped(sources)
	like := map[model.ObjectID]model.ObjectID{}
	var first model.ObjectID
	for i, s := range grouped {
		if twin[i] {
			like[s.id] = first
		} else {
			first = s.id
		}
	}
	return like
}

// canPayAnyWay reports whether a player who can pay that much life can pay the cost, with X at x, whose hybrid mana symbols each get paid with mana of one of their halves (107.4e)
// and whose Phyrexian ones with mana of its color or 2 life (107.4f): the mana as [canPayWith] says, and the life of the symbols paid with it, with the life the cost already has them pay, being at most the life they can pay (119.4).
// A cost without such a symbol is paid the one way it has. A life total at or below 0 pays no life but 0.
func canPayAnyWay(pool model.Mana, pay payment.Payment, x, life int, sources []manaSource, limit tapLimit) bool {
	mana := pay.Cost().Mana
	for h, n := range mana.Hybrid {
		if n > 0 {
			symbol := model.HybridSymbol(h)
			halves := symbol.Halves()
			return canPayAnyWay(pool, pay.PayingHybrid(symbol, halves[0]), x, life, sources, limit) || canPayAnyWay(pool, pay.PayingHybrid(symbol, halves[1]), x, life, sources, limit)
		}
	}
	for color, n := range mana.Phyrexian {
		if n > 0 {
			return canPayAnyWay(pool, pay.PayingWithMana(model.Color(color)), x, life, sources, limit) || canPayAnyWay(pool, pay.PayingWithLife(model.Color(color)), x, life, sources, limit)
		}
	}
	due := pay.Life(x)
	return (due <= 0 || life >= due) && canPayWith(pool, mana.WithX(x), sources, limit)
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

// amount returns how many mana the mana is, whatever their types.
func amount(mana model.Mana) int {
	n := 0
	for _, of := range mana {
		n += of
	}
	return n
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
