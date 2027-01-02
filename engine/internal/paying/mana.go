package paying

import (
	"errors"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// manaTypes is a set of types of mana, the five colors and colorless (106.1b); its zero value is the empty set.
type manaTypes uint8

// colorsWhere returns the set of the five colors (105.1) the predicate holds for; colorless isn't one (105.2c).
func colorsWhere(f func(model.Color) bool) manaTypes {
	return typesWhere(f) &^ (1 << model.ColorColorless)
}

// typesWhere returns the set of the types of mana (106.1b) the predicate holds for.
func typesWhere(f func(model.Color) bool) manaTypes {
	var s manaTypes
	for c := model.ColorWhite; c <= model.ColorColorless; c++ {
		if f(c) {
			s |= 1 << c
		}
	}
	return s
}

// allTypes returns the set of the six types of mana (106.1b).
func allTypes() manaTypes { return typesWhere(func(model.Color) bool { return true }) }

// allFiveColors returns the set of the five colors (105.1).
func allFiveColors() manaTypes { return colorsWhere(func(model.Color) bool { return true }) }

// has reports whether the set holds the type of mana.
func (s manaTypes) has(c model.Color) bool { return s&(1<<c) != 0 }

// ErrNoManaAbility is returned when a player taps for mana a permanent that has no "{T}: Add ..." mana ability (605.1a).
var ErrNoManaAbility = errors.New("permanent has no mana ability")

// ErrNoColorChosen is returned when a player activates a mana ability that adds mana of a color, or type of mana (106.1b), they choose without choosing one (605.3b).
var ErrNoColorChosen = errors.New("no color chosen for the mana")

// ErrColorCantBeAdded is returned when a player chooses a type of mana that the mana ability they activate can't add, such as colorless for one that adds mana of any color (106.1a).
var ErrColorCantBeAdded = errors.New("the ability can't add mana of that type")

// ErrColorCombination is returned when a player chooses, for a mana ability that adds mana in any combination of colors, more or fewer mana than it adds.
var ErrColorCombination = errors.New("not as many mana chosen as the ability adds")

// ErrColorNotInIdentity is returned when a player chooses a color outside their commander's color identity for an ability that adds mana of a color in it (903.4).
var ErrColorNotInIdentity = errors.New("color not in the commander's color identity")

// ErrActivationCondition is returned when a player activates a mana ability whose condition isn't met, "Activate only if ..." (602.5b).
var ErrActivationCondition = errors.New("the ability's condition for activating it isn't met")

// ManaChoice is engine.ManaChoice, which documents it.
type ManaChoice struct {
	Ability     int
	Color       model.Color
	Combination model.Mana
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

// oneOf returns one mana of the chosen type, for an ability that adds one mana of a type among those of the set (605.3b), or why the choice is illegal.
func oneOf(types manaTypes, chosen model.Color) (model.Mana, error) {
	if chosen == 0 {
		return model.Mana{}, ErrNoColorChosen
	}
	if chosen < model.ColorWhite || chosen > model.ColorColorless || !types.has(chosen) {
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

// costly reports whether one of the ways of activating a mana ability of the source asks mana or life.
func (s manaSource) costly() bool {
	return slices.ContainsFunc(s.options, func(o manaOption) bool { return o.asksMana() || o.life > 0 })
}

// irreversible reports whether one of the ways of activating a mana ability of the source is one the game can't take back.
func (s manaSource) irreversible() bool {
	return slices.ContainsFunc(s.options, func(o manaOption) bool { return o.irreversible })
}

// noCostlier reports whether activating this way uses up no more than activating the other way does.
func (o manaOption) noCostlier(other manaOption) bool {
	return o.life <= other.life && o.damage <= other.damage
}

// asksMana reports whether one of the ways of activating a mana ability of the source asks mana.
func (s manaSource) asksMana() bool { return slices.ContainsFunc(s.options, manaOption.asksMana) }

// reserves reports whether one of the ways of activating a mana ability of the source adds mana that is reserved and asks nothing.
func (s manaSource) reserves() bool {
	return slices.ContainsFunc(s.options, manaOption.reservedAskingNothing)
}

// restricted reports whether the mana of one of the ways of activating a mana ability of the source carries terms (106.6).
func (s manaSource) restricted() bool {
	return slices.ContainsFunc(s.options, func(o manaOption) bool { return o.terms != nil })
}

// manaOption is one way of activating a mana ability: the ability, the color chosen for one that adds mana of a color of its controller's choice, or the combination chosen
// for one that adds mana in any combination of colors, the mana it adds (605.3b),
// the mana its cost asks as its controller may spend it (609.4b) and the life, whether that cost sacrifices its permanent, and the terms its mana carries, nil for none (106.6),
// with whether the activation can be taken back.
type manaOption struct {
	ability     int
	color       model.Color
	combination model.Mana
	mana        model.Mana
	asks        model.ManaCost
	life        int
	damage      int // what the ability deals to its controller as it resolves, none if all of it would be prevented
	shield      int // what the shields around them would prevent of it, together (615.7)
	sacrifice   bool
	terms       *model.ManaTerms
	also        model.Mana // what of the mana triggered mana abilities add (605.1b): the terms aren't its
	reserved    bool       // whether the terms keep the mana from every ability that asks mana ([markReserved])
	// irreversible tells that the game can't take the ability's activation back ([irreversible]).
	irreversible bool
}

// offered returns the option that offers this way of activating a mana ability of the permanent.
func (o manaOption) offered(source model.ObjectID) choices.Option {
	return choices.Option{Kind: choices.OptionKindObject, Object: source, Number: o.ability, Color: o.color, Mana: o.combination}
}

// asksMana reports whether the way of activating asks mana, which other mana has to pay first (601.2h).
func (o manaOption) asksMana() bool { return o.asks != (model.ManaCost{}) }

// reservedAskingNothing reports whether the way of activating asks no mana and adds mana that is reserved.
func (o manaOption) reservedAskingNothing() bool { return o.reserved && !o.asksMana() }

// free reports whether the way of activating asks no mana and no life, and adds mana, which an ability may not (107.1b).
func (o manaOption) free() bool { return !o.asksMana() && o.life == 0 && o.mana != (model.Mana{}) }

// irreversible reports whether the mana ability has an effect the game can't take back: damage, such as Ancient Tomb's, paying life, such as Spire of Industry's,
// or sacrificing its permanent, such as a Treasure's. The game doesn't reverse one activated as a player paid for an action that turns out illegal ([reversal]).
func irreversible(a *cardtext.ManaDef) bool {
	return a.Damage > 0 || a.Cost.SacrificeSelf || a.Cost.LifeFor(0) > 0
}

// abilityPayment returns the payment of the cost of the mana ability of the permanent (605.3a) by a controller who may spend mana so (609.4b), which mana restricted to other uses can't pay (106.6).
func abilityPayment(id model.ObjectID, a *cardtext.ManaDef, spend model.SpendAsThough) payment.Payment {
	return payment.Of(a.Cost, spend).For(model.ManaUse{Source: id})
}

// usableSources returns the sources whose mana can be spent on the cost, of the object, and leave it payable (118.3, 601.2h): not mana the player may not spend on it (106.6),
// not the permanents that paying it taps, whose ability it is or which its controller names, as they couldn't be tapped for it once tapped for mana; nor a mana ability that sacrifices
// a permanent the cost sacrifices, returns or exiles, a Treasure's, as none would be left to sacrifice, return or exile. It is the only place that excludes them.
// It marks, among those left, the ways whose mana no mana ability may be paid with ([markReserved]).
func usableSources(w *world.State, p model.PlayerID, sources []manaSource, id model.ObjectID, pay payment.Payment) []manaSource {
	tapped, sacrificed, returned := pay.Tapped(id), pay.Sacrificed(id), pay.Returned()
	exiles := pay.Cost().ExileSelf
	if len(tapped) == 0 && len(sacrificed) == 0 && len(returned) == 0 && !exiles && !slices.ContainsFunc(sources, manaSource.restricted) {
		return sources
	}
	usable := make([]manaSource, 0, len(sources))
	for _, s := range sources {
		if slices.Contains(tapped, s.id) {
			continue
		}
		leaves := slices.Contains(sacrificed, s.id) || slices.Contains(returned, s.id) || exiles && s.id == id
		refused := func(o manaOption) bool { return o.terms != nil && !allows(w, p, s.id, *o.terms, pay.Use()) }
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
	markReserved(w, p, usable)
	return usable
}

// allows reports whether player p may spend mana with those terms, from that source, on the use (106.6).
func allows(w *world.State, p model.PlayerID, source model.ObjectID, terms model.ManaTerms, use model.ManaUse) bool {
	return terms.Allows(w.View(source, p), use)
}

// spendablePool returns the mana in player p's pool that they may spend on the use (106.6).
func spendablePool(w *world.State, p model.PlayerID, use model.ManaUse) model.Mana {
	return w.Players.SpendablePool(p, func(t model.ManaTerms, source model.ObjectID) bool { return allows(w, p, source, t, use) })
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
	source, least int            // the source taken next and the first of its options it may be activated with
	allows        allowance      // what the sources from it on may use up
	need          model.ManaCost // what is left to pay
}

// take returns where the search stands once the way of activating the source it is at is taken, and whether that way can be and pays something of the cost.
func (at manaSearch) take(o manaOption) (manaSearch, bool) {
	left, within := at.allows.take(o)
	if !within {
		return at, false
	}
	need := unpaid(at.need, o.mana)
	return manaSearch{source: at.source + 1, allows: left, need: need}, need != at.need
}

// canPayWith reports whether the mana in the pool, with one way of activating each of the sources at most, pays the cost, X already a number (118.3, 107.3a):
// whether some choice of the colors of the sources pays every mana symbol, and the generic mana with what is left. The ways taken are within the allowance.
// With a limit, the sources tapped for it must also be ones it accepts.
//
// It searches which source to tap which way, and leaves a source out if its mana pays nothing still unpaid. What no way of paying the mana goes on from is remembered.
// Which sources are tapped matters to a limit, so it is asked of each set tried, but of one only among those that sources alike make.
// What it tries still grows as the number of ways to choose the sources among those unlike each other, when the limit accepts none.
//
// Where a way asks mana, which other mana has to pay first, [canPayChaining] searches instead.
//
// Every mana counted here may pay what a way asks: [canPayReserving] takes out what may not.
func canPayWith(pool model.Mana, cost model.ManaCost, allows allowance, sources []manaSource, limit tapLimit) bool {
	need := unpaid(cost, pool)
	if need == (model.ManaCost{}) {
		return limit.stays == nil || limit.stays(nil)
	}
	if slices.ContainsFunc(sources, manaSource.asksMana) {
		return canPayChaining(pool, cost, allows, sources, limit)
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
		before, used := paid, false
		options := sources[i].options
		for j := least; j < len(options); j++ {
			o := options[j]
			next, helps := at.take(o)
			sameAsEarlier := func(e manaOption) bool {
				return e.noCostlier(o) && unpaid(need, e.mana) == unpaid(need, o.mana)
			}
			if !helps || slices.ContainsFunc(options[least:j], sameAsEarlier) {
				continue // it pays nothing, or what an earlier way pays
			}
			used = true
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
		if !used || limit.stays != nil || sources[i].costly() || slices.ContainsFunc(options, at.allows.bounds) {
			untapped := i + 1 // those alike it are left untapped with it
			for isTwin(untapped) {
				untapped++
			}
			if pays(manaSearch{source: untapped, allows: at.allows, need: need}) {
				return true
			}
		}
		if paid == before {
			failed[at] = true
		}
		return false
	}
	return pays(manaSearch{allows: allows, need: need})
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
				if j >= from || !o.reservedAskingNothing() {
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

// canPayAnyWay reports whether a player with the allowance can pay the cost, with X at x, whose hybrid mana symbols each get paid with mana of one of their halves (107.4e)
// and whose Phyrexian ones with mana of its color or 2 life (107.4f): the mana as [canPayReserving] says, and the life of the symbols paid with it, with the life the cost already has them pay, being at most the life the allowance lets them pay (119.4).
// A cost without such a symbol is paid the one way it has. A life total at or below 0 pays no life but 0.
func canPayAnyWay(pool funds, pay payment.Payment, x int, allows allowance, sources []manaSource, limit tapLimit) bool {
	mana := pay.Cost().Mana
	for h, n := range mana.Hybrid {
		if n > 0 {
			symbol := model.HybridSymbol(h)
			halves := symbol.Halves()
			return canPayAnyWay(pool, pay.PayingHybrid(symbol, halves[0]), x, allows, sources, limit) || canPayAnyWay(pool, pay.PayingHybrid(symbol, halves[1]), x, allows, sources, limit)
		}
	}
	for color, n := range mana.Phyrexian {
		if n > 0 {
			return canPayAnyWay(pool, pay.PayingWithMana(model.Color(color)), x, allows, sources, limit) || canPayAnyWay(pool, pay.PayingWithLife(model.Color(color)), x, allows, sources, limit)
		}
	}
	due := pay.Life(x)
	return (due <= 0 || allows.life >= due) && canPayTapping(pool, pay, x, allows.keeping(due), sources, limit)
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
