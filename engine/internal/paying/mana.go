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

// ErrActivationCondition is returned when a player activates a mana ability whose condition isn't met, "Activate only if ..." (602.5b).
var ErrActivationCondition = errors.New("the ability's condition for activating it isn't met")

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
	mark    uint64 // the bit both halves of a source split by [freeWaysFirst] have, 0 for one that isn't
}

// costly reports whether one of the ways of activating a mana ability of the source asks mana or life.
func (s manaSource) costly() bool {
	return slices.ContainsFunc(s.options, func(o manaOption) bool { return o.asksMana() || o.life > 0 })
}

// asksMana reports whether one of the ways of activating a mana ability of the source asks mana.
func (s manaSource) asksMana() bool { return slices.ContainsFunc(s.options, manaOption.asksMana) }

// reserves reports whether one of the ways of activating a mana ability of the source adds mana that is reserved.
func (s manaSource) reserves() bool {
	return slices.ContainsFunc(s.options, func(o manaOption) bool { return o.reserved })
}

// restricted reports whether the mana of one of the ways of activating a mana ability of the source carries terms (106.6).
func (s manaSource) restricted() bool {
	return slices.ContainsFunc(s.options, func(o manaOption) bool { return o.terms != nil })
}

// manaOption is one way of activating a mana ability: the ability, the color chosen for one that adds mana of a color of its controller's choice, the mana it adds (605.3b),
// the generic mana and the life its cost asks, whether that cost sacrifices its permanent, and the terms its mana carries, nil for none (106.6).
type manaOption struct {
	ability   int
	color     model.Color
	mana      model.Mana
	generic   int
	life      int
	sacrifice bool
	terms     *model.ManaTerms
	also      model.Mana // what of the mana triggered mana abilities add (605.1b): the terms aren't its
	reserved  bool       // whether the terms keep the mana from every ability that asks mana ([markReserved])
}

// asksMana reports whether the way of activating asks mana, which other mana has to pay first (601.2h).
func (o manaOption) asksMana() bool { return o.generic > 0 }

// freeWaysFirst returns the sources as [canPayWith] takes them: every source with its ways that ask no mana, then every source with those that do, so that any of the first
// can pay for any of the second. A source with ways of both kinds is in each, marked so that it is taken once; past 64 of them two share a mark, and only one of the two is taken.
func freeWaysFirst(sources []manaSource) []manaSource {
	var free, asking []manaSource
	mixed := 0
	for _, s := range sources {
		ofFree, ofAsking := s, s
		ofFree.options = slices.DeleteFunc(slices.Clone(s.options), manaOption.asksMana)
		ofAsking.options = slices.DeleteFunc(slices.Clone(s.options), func(o manaOption) bool { return !o.asksMana() })
		if len(ofFree.options) > 0 && len(ofAsking.options) > 0 {
			ofFree.mark, ofAsking.mark = 1<<(mixed%64), 1<<(mixed%64)
			mixed++
		}
		if len(ofFree.options) > 0 {
			free = append(free, ofFree)
		}
		if len(ofAsking.options) > 0 {
			asking = append(asking, ofAsking)
		}
	}
	return append(free, asking...)
}

// irreversible reports whether the mana ability has an effect the game can't take back: damage, such as Ancient Tomb's, paying life, such as Spire of Industry's,
// or sacrificing its permanent, such as a Treasure's. With priority the game never activates one, and for a payment asked while no player has priority it does (see [manaSources]).
func irreversible(a *cardtext.ManaDef) bool {
	return a.Damage > 0 || a.Cost.SacrificeSelf || a.Cost.Life.WithX(0) > 0
}

// abilityPayment returns the payment of the cost of the mana ability of the permanent (605.3a), which mana restricted to other uses can't pay (106.6).
func abilityPayment(id model.ObjectID, a *cardtext.ManaDef) payment.Payment {
	return payment.Of(a.Cost, 0).For(model.ManaUse{Source: id})
}

// usableSources returns the sources whose mana can be spent on the cost, of the object, and leave it payable (118.3, 601.2h): not mana the player may not spend on it (106.6),
// not the permanents that paying it taps, whose ability it is or which its controller names, as they couldn't be tapped for it once tapped for mana; nor a mana ability that sacrifices
// a permanent the cost sacrifices, a Treasure's, as none would be left to sacrifice. It is the only place that excludes them.
// It marks, among those left, the ways whose mana no mana ability may be paid with ([markReserved]).
func usableSources(g spendRestricting, p model.PlayerID, sources []manaSource, id model.ObjectID, pay payment.Payment) []manaSource {
	tapped, sacrificed := pay.Tapped(id), pay.Sacrificed(id)
	if len(tapped) == 0 && len(sacrificed) == 0 && !slices.ContainsFunc(sources, manaSource.restricted) {
		return sources
	}
	usable := make([]manaSource, 0, len(sources))
	for _, s := range sources {
		if slices.Contains(tapped, s.id) {
			continue
		}
		leaves := slices.Contains(sacrificed, s.id)
		refused := func(o manaOption) bool { return o.terms != nil && !g.Allows(p, *o.terms, pay.Use()) }
		changed := func(o manaOption) bool { return leaves && o.sacrifice || refused(o) }
		if slices.ContainsFunc(s.options, changed) {
			var options []manaOption // a new list: the source's is the caller's
			for _, o := range s.options {
				if refused(o) {
					o.mana, o.terms = o.also, nil // the triggered mana alone pays for it
				}
				if (!leaves || !o.sacrifice) && o.mana != (model.Mana{}) {
					options = append(options, o)
				}
			}
			s.options = options
		}
		if len(s.options) > 0 {
			usable = append(usable, s)
		}
	}
	markReserved(g, p, usable)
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

// manaSearch is where the search of [canPayWith] stands.
type manaSearch struct {
	source, least, life int            // the source taken next, the first of its options it may be activated with, and the life the sources from it on may ask
	need                model.ManaCost // what is left to pay
	taken               uint64         // the marks of the sources taken ([freeWaysFirst])
}

// take returns where the search stands once the way of activating the source it is at is taken, and whether that way can be and pays something of the cost.
// A way that asks mana adds it to what is left, which left takes back from the mana the way adds.
func (at manaSearch) take(cost model.ManaCost, o manaOption, left func(model.ManaCost, model.Mana) model.ManaCost) (manaSearch, bool) {
	if o.life > 0 && o.life > at.life || o.generic > 0 && !seeds(cost, at.need, o) {
		return at, false
	}
	need := at.need
	need.Generic += o.generic
	need = left(need, o.mana)
	return manaSearch{source: at.source + 1, life: at.life - o.life, need: need, taken: at.taken}, need != at.need
}

// canPayWith reports whether the mana in the pool, with one way of activating each of the sources at most, pays the cost, X already a number (118.3, 107.3a):
// whether some choice of the colors of the sources pays every mana symbol, and the generic mana with what is left. The life the ways taken ask is at most the life given (119.4),
// and the mana they ask is paid too (601.2h). With a limit, the sources tapped for it must also be ones it accepts.
//
// It searches which source to tap which way, and leaves a source out if its mana pays nothing still unpaid. What no way of paying the mana goes on from is remembered.
// Which sources are tapped matters to a limit, so it is asked of each set tried, but of one only among those that sources alike make.
// What it tries still grows as the number of ways to choose the sources among those unlike each other, when the limit accepts none.
//
// A way that asks mana adds it to what is left to pay, mana left over counting against it. It comes after the ways that ask none ([freeWaysFirst]), and each one taken needs mana
// to start from ([seeds]): what it adds then pays the next.
//
// Every mana counted here may pay what a way asks: [canPayReserving] takes out what may not.
func canPayWith(pool model.Mana, cost model.ManaCost, life int, sources []manaSource, limit tapLimit) bool {
	need := unpaid(cost, pool)
	if need == (model.ManaCost{}) {
		return limit.stays == nil || limit.stays(nil)
	}
	left := unpaid
	if slices.ContainsFunc(sources, manaSource.asksMana) {
		left = owed // the mana left over pays for what such a way asks
		need = left(cost, pool)
		sources = freeWaysFirst(sources)
	}
	var twin []bool // of each source, whether it is alike the one before it
	if limit.stays != nil {
		sources, twin = limit.grouped(sources)
	}
	isTwin := func(i int) bool { return i < len(twin) && twin[i] }
	failed := map[manaSearch]bool{} // from which the sources from that one on can't pay what is left
	var tapped []model.ObjectID
	paid := 0 // the times the mana was paid
	// pays takes the sources from i on, the one at i being activated no earlier in its options than least: sources alike are tapped first ones first, in the order of their options.
	var pays func(at manaSearch) bool
	pays = func(at manaSearch) bool {
		i, least, need := at.source, at.least, at.need
		if need.Symbols == (model.Mana{}) && need.Generic <= 0 {
			paid++
			return limit.stays == nil || limit.stays(tapped)
		}
		if i == len(sources) || failed[at] {
			return false
		}
		if at.taken&sources[i].mark != 0 {
			return pays(manaSearch{source: i + 1, life: at.life, need: need, taken: at.taken})
		}
		before, used := paid, false
		options := sources[i].options
		for j := least; j < len(options); j++ {
			o := options[j]
			next, helps := at.take(cost, o, left)
			sameAsEarlier := func(e manaOption) bool {
				return e.generic == o.generic && e.life <= o.life && left(need, e.mana) == left(need, o.mana)
			}
			if !helps || slices.ContainsFunc(options[least:j], sameAsEarlier) {
				continue // it pays nothing, or what an earlier way pays
			}
			used = true
			next.taken |= sources[i].mark
			if isTwin(i + 1) {
				next.least = j
			}
			if limit.stays != nil {
				tapped = append(tapped, sources[i].id)
			}
			found := pays(next)
			if limit.stays != nil {
				tapped = tapped[:len(tapped)-1]
			}
			if found {
				return true
			}
		}
		// With no limit, leaving out a source that pays never helps one that asks nothing, as mana added never makes a cost harder to pay.
		if !used || limit.stays != nil || sources[i].costly() || sources[i].mark != 0 {
			untapped := i + 1 // those alike it are left untapped with it
			for isTwin(untapped) {
				untapped++
			}
			if pays(manaSearch{source: untapped, life: at.life, need: need, taken: at.taken}) {
				return true
			}
		}
		if paid == before {
			failed[at] = true
		}
		return false
	}
	return pays(manaSearch{life: life, need: need})
}

// seeds reports whether the mana that has paid what is no longer needed of the cost can pay the mana the way of activating asks instead, and the cost still be paid:
// mana left over or paying generic mana can, as what the way adds pays that in its place, and mana paying a symbol can only if the way adds mana of that type to take over (601.2h).
func seeds(cost, need model.ManaCost, o manaOption) bool {
	spare := cost.Generic - need.Generic
	for color, n := range cost.Symbols {
		spare += min(n-need.Symbols[color], max(o.mana[color]-need.Symbols[color], 0))
	}
	return spare >= o.generic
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

// tapping returns the limit on the sources tapped besides the one of the object.
func (l tapLimit) tapping(id model.ObjectID) tapLimit {
	if stays := l.stays; stays != nil {
		l.stays = func(tapped []model.ObjectID) bool { return stays(append([]model.ObjectID{id}, tapped...)) }
	}
	return l
}

// after returns the sources as they stand once like has taken its from-th way, a reserved one: those alike it keep of their reserved ways that one and the later ones only,
// as which of them takes which way changes nothing. From the number of its ways, like takes none, and they keep none. A source left without a way is left out.
func (l tapLimit) after(sources []manaSource, like manaSource, from int) []manaSource {
	var left []manaSource
	for _, s := range sources {
		if s.id == like.id || slices.Equal(s.options, like.options) && (l.stays == nil || l.alike(like.id, s.id)) {
			var options []manaOption
			for j, o := range s.options {
				if j >= from || !o.reserved {
					options = append(options, o)
				}
			}
			s.options = options
		}
		if len(s.options) > 0 {
			left = append(left, s)
		}
	}
	return left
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
// and whose Phyrexian ones with mana of its color or 2 life (107.4f): the mana as [canPayReserving] says, and the life of the symbols paid with it, with the life the cost already has them pay, being at most the life they can pay (119.4).
// A cost without such a symbol is paid the one way it has. A life total at or below 0 pays no life but 0.
func canPayAnyWay(pool funds, pay payment.Payment, x, life int, sources []manaSource, limit tapLimit) bool {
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
	return (due <= 0 || life >= due) && canPayReserving(pool, mana.WithX(x), life-due, sources, limit)
}

// unpaid returns what is left of the cost once the mana pays what it can: each mana symbol with mana of its type, then the generic mana with the rest (107.4).
func unpaid(cost model.ManaCost, mana model.Mana) model.ManaCost {
	rest := owed(cost, mana)
	rest.Generic = max(rest.Generic, 0)
	return rest
}

// owed is [unpaid] with the mana left over once the cost is paid counted as generic mana below 0, which a further cost it is added to takes back.
func owed(cost model.ManaCost, mana model.Mana) model.ManaCost {
	rest := 0
	for color, n := range mana {
		paid := min(n, cost.Symbols[color])
		cost.Symbols[color] -= paid
		rest += n - paid
	}
	cost.Generic -= rest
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
