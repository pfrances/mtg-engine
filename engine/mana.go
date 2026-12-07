package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/model"
)

// colorSet is a set of colors (105.1); its zero value is the empty set.
type colorSet uint8

// colorsWhere returns the set of the five colors (105.1) the predicate holds for; colorless isn't one (105.2c).
func colorsWhere(f func(Color) bool) colorSet {
	var s colorSet
	for c := ColorWhite; c <= ColorGreen; c++ {
		if f(c) {
			s |= 1 << c
		}
	}
	return s
}

// allFiveColors returns the set of the five colors (105.1).
func allFiveColors() colorSet { return colorsWhere(func(Color) bool { return true }) }

// has reports whether the set holds the color, one of the five.
func (s colorSet) has(c Color) bool { return s&(1<<c) != 0 }

// ErrNotEnoughMana is returned when a player casts a spell without the mana in their pool to pay its cost (118.3).
var ErrNotEnoughMana = errors.New("not enough mana to pay the cost")

// ErrNoPriority is returned when a player without priority casts a spell (117.1) or activates a mana ability (605.3a).
var ErrNoPriority = errors.New("player doesn't have priority")

// ErrNoSuchPermanent is returned when an action names a permanent the player doesn't control.
var ErrNoSuchPermanent = errors.New("no such permanent under the player's control")

// ErrNoManaAbility is returned when a player taps for mana a permanent that has no "{T}: Add ..." mana ability (605.1a).
var ErrNoManaAbility = errors.New("permanent has no mana ability")

// ErrNoColorChosen is returned when a player activates a mana ability that adds mana of a color they choose without choosing one (605.3b).
var ErrNoColorChosen = errors.New("no color chosen for the mana")

// ErrColorCantBeAdded is returned when a player chooses a type of mana that the mana ability they activate can't add, such as colorless for one that adds mana of any color (106.1a).
var ErrColorCantBeAdded = errors.New("the ability can't add mana of that type")

// ErrTapped is returned when a {T} cost names a permanent that's already tapped (107.5).
var ErrTapped = errors.New("permanent is already tapped")

// ErrSummoningSick is returned when a player activates the {T} ability of a creature they haven't controlled continuously since their most recent turn began (302.6).
var ErrSummoningSick = errors.New("creature hasn't been under its controller's control since their most recent turn began")

// ManaChoice names the mana ability a player activates and holds the choices they make as it resolves (605.3b);
// its zero value activates the first ability and makes no other choice, which is all a basic land needs.
type ManaChoice struct {
	// Ability is the index, among the permanent's abilities, of the mana ability the player activates; 0, the first, is a basic land's only one.
	Ability int
	// Color is the color the player chooses for an ability that adds one mana of a color of their choice,
	// such as Birds of Paradise's "{T}: Add one mana of any color" or Arcane Signet's "{T}: Add one mana of any color in your commander's color identity" (903.4);
	// an ability that makes no choice ignores it.
	Color Color
}

// TapForMana activates the "{T}: Add ..." mana ability of a permanent the player controls that the choice names (305.6, 605.1a), with the choices it needs:
// it taps the permanent and adds the mana to the player's pool at once (605.3b).
func (g *Game) TapForMana(p PlayerID, id ObjectID, choice ManaChoice) error {
	return g.act(func(g *Game) error { return g.tapForMana(p, id, choice) })
}

func (g *Game) tapForMana(p PlayerID, id ObjectID, choice ManaChoice) error {
	if err := g.checkManaSource(p, id); err != nil {
		return fmt.Errorf("tapping %s for mana: %w", g.label(id), err)
	}
	abilities := g.characteristics(id).abilities
	if choice.Ability < 0 || choice.Ability >= len(abilities) || !abilities[choice.Ability].Mana.Exists() {
		return fmt.Errorf("tapping %s for mana: %w", g.Name(id), ErrNoManaAbility)
	}
	ability := abilities[choice.Ability].Mana
	mana, err := g.manaAdded(p, ability, choice)
	if err != nil {
		return fmt.Errorf("tapping %s for mana: %w", g.Name(id), err)
	}
	g.activateManaAbility(p, id, mana, ability)
	return nil
}

// manaAdded returns the mana the ability adds for player p with the choice they made, or why the choice is illegal.
func (g *Game) manaAdded(p PlayerID, ability model.ManaAbility, choice ManaChoice) (Mana, error) {
	switch ability.Kind {
	case model.ManaAbilityKindFixed:
		return ability.Mana, nil
	case model.ManaAbilityKindCommanderIdentity:
		if len(g.Commanders(p)) == 0 {
			return Mana{}, nil // 903.4f: without a commander, the ability adds nothing
		}
		mana, err := oneOf(g.commanderIdentityColors(p), choice.Color)
		if errors.Is(err, ErrColorCantBeAdded) {
			return Mana{}, ErrColorNotInIdentity
		}
		return mana, err
	case model.ManaAbilityKindAnyColor:
		return oneOf(allFiveColors(), choice.Color)
	case model.ManaAbilityKindOpponentLandColor:
		var colors colorSet
		for _, id := range g.battlefield {
			if g.controller(id) != p && g.characteristics(id).types.Has(CardTypeLand) {
				colors |= g.colorsCouldProduce(id)
			}
		}
		if colors == 0 {
			return Mana{}, nil // 106.7: no land could produce a color, so the ability adds nothing
		}
		return oneOf(colors, choice.Color)
	}
	return Mana{}, nil
}

// oneOf returns one mana of the chosen color, for an ability that adds one mana of a color among those of the set (605.3b), or why the choice is illegal.
func oneOf(colors colorSet, chosen Color) (Mana, error) {
	if chosen == 0 {
		return Mana{}, ErrNoColorChosen
	}
	if chosen < ColorWhite || chosen > ColorGreen || !colors.has(chosen) {
		return Mana{}, ErrColorCantBeAdded // 105.2c: colorless isn't a color
	}
	var mana Mana
	mana[chosen] = 1
	return mana, nil
}

// colorsCouldProduce returns the colors of mana the permanent's mana abilities could add, whatever their costs and whether they can be activated now (106.7).
// An ability that adds mana of a color another land could produce is left out, as no land of the catalog has one.
func (g *Game) colorsCouldProduce(id ObjectID) colorSet {
	var colors colorSet
	for _, a := range g.characteristics(id).abilities {
		switch a.Mana.Kind {
		case model.ManaAbilityKindFixed:
			colors |= colorsWhere(func(c Color) bool { return a.Mana.Mana[c] > 0 })
		case model.ManaAbilityKindAnyColor:
			colors |= allFiveColors()
		case model.ManaAbilityKindCommanderIdentity:
			colors |= g.commanderIdentityColors(g.controller(id))
		case model.ManaAbilityKindOpponentLandColor:
		}
	}
	return colors
}

// commanderIdentityColors returns the colors of player p's commanders' color identity (903.4), empty without a commander (903.4f).
func (g *Game) commanderIdentityColors(p PlayerID) colorSet {
	var colors colorSet
	for _, commander := range g.Commanders(p) {
		colors |= colorsWhere(g.cards[commander].entry.inColorIdentity)
	}
	return colors
}

// checkManaSource returns why player p can't tap the permanent to activate one of its mana abilities, if they can't.
func (g *Game) checkManaSource(p PlayerID, id ObjectID) error {
	if err := g.checkInGame(p); err != nil {
		return err
	}
	if !g.hasPriority(p) {
		return ErrNoPriority // 605.3a
	}
	if g.permanentControlledBy(p, id) == nil {
		return ErrNoSuchPermanent
	}
	return g.checkTap(id)
}

// activateManaAbility taps the permanent player p controls, sacrifices it if the ability's cost says so (701.21a), and adds the mana to their pool (605.3b),
// as the permanent deals them the damage, if any; tapping it is an event abilities trigger on (603.2), and they then receive priority again (117.3c).
func (g *Game) activateManaAbility(p PlayerID, id ObjectID, mana Mana, ability model.ManaAbility) {
	g.setTapped(id, true)
	g.players[p].pool.Add(mana)
	g.record(model.TappedForMana{Permanent: id, Player: p})
	if ability.SacrificeSelf {
		g.sacrificeAsCost(id)
	}
	g.dealDamage([]damage{{source: id, amount: ability.Damage, player: p}})
	g.retainPriority()
}

// ManaInPool returns how much mana of the color is in the player's mana pool; 0 for an ID no player has.
func (g *Game) ManaInPool(p PlayerID, c Color) int {
	if !g.isPlayer(p) {
		return 0
	}
	return g.players[p].pool[c]
}

// manaSource is a permanent the game could tap for mana to pay a cost for its controller (601.2g), with what each way of activating its mana abilities adds.
type manaSource struct {
	id      ObjectID
	options []manaOption
}

// manaOption is one way of activating a mana ability: the ability, the color chosen for one that adds mana of a color of its controller's choice, and the mana it adds (605.3b).
type manaOption struct {
	ability int
	color   Color
	mana    Mana
}

// irreversible reports whether the mana ability has an effect the game can't take back: damage, such as Ancient Tomb's, or sacrificing its permanent, such as a Treasure's.
// The game never activates one for a cast that may turn out illegal (see [Game.manaAvailable]).
func irreversible(a model.ManaAbility) bool { return a.Damage > 0 || a.SacrificeSelf }

// manaAvailable returns the permanents player p controls that the game could tap for mana to pay a cost for them (601.2g): those that can be tapped for mana,
// with each way of activating their mana abilities. An ability that deals damage, such as Ancient Tomb's, or sacrifices its permanent, such as a Treasure's, is left out: neither can be undone,
// so the game never activates it for a cast that may turn out illegal (see [Game.activateManaAbilities]), and the player activates it themselves.
func (g *Game) manaAvailable(p PlayerID) []manaSource {
	var sources []manaSource
	for _, id := range g.permanentsControlledBy(p) {
		if !g.canTapForMana(id) {
			continue
		}
		var options []manaOption
		for i, a := range g.characteristics(id).abilities {
			if !a.Mana.Exists() || irreversible(a.Mana) {
				continue
			}
			for color := Color(0); color <= ColorColorless; color++ {
				mana, err := g.manaAdded(p, a.Mana, ManaChoice{Ability: i, Color: color})
				if err != nil {
					continue
				}
				options = append(options, manaOption{ability: i, color: color, mana: mana})
				if a.Mana.Kind == model.ManaAbilityKindFixed {
					break // it makes no choice of color
				}
			}
		}
		if len(options) > 0 {
			sources = append(sources, manaSource{id: id, options: options})
		}
	}
	return sources
}

// canTapForMana reports whether the permanent can be tapped to activate one of its mana abilities: see [Game.checkTap].
func (g *Game) canTapForMana(id ObjectID) bool { return g.checkTap(id) == nil }

// checkTap returns why the permanent can't be tapped to pay a {T} cost, if it can't: it is already tapped (107.5),
// or it is a creature its controller hasn't controlled continuously since their most recent turn began (302.6).
func (g *Game) checkTap(id ObjectID) error {
	if g.objects[id].tapped {
		return ErrTapped
	}
	if g.isSummoningSick(id) {
		return ErrSummoningSick
	}
	return nil
}

// canPayWith reports whether the mana in the pool, with one way of activating each of the sources at most, pays the cost, X already a number (118.3, 107.3a):
// whether some choice of the colors of the sources pays every mana symbol, and the generic mana with what is left.
func canPayWith(pool Mana, cost ManaCost, sources []manaSource) bool {
	need := unpaid(cost, pool)
	if need == (ManaCost{}) {
		return true
	}
	type state struct {
		source int
		need   ManaCost
	}
	failed := map[state]bool{} // what is left to pay, which the sources from that one on can't pay
	var pays func(i int, need ManaCost) bool
	pays = func(i int, need ManaCost) bool {
		if need == (ManaCost{}) {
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

// canPayPhyrexian reports whether the cost, whose Phyrexian mana symbols each get paid with mana of its color or 2 life (107.4f), can be paid by a player with that life total,
// who has already got to pay lifeDue life: the mana as [canPayWith] says, and the life if the symbols paid with it, with lifeDue, are at most their life total (119.4).
// A life total at or below 0 pays no life but 0.
func canPayPhyrexian(pool Mana, cost ManaCost, lifeDue, life int, sources []manaSource) bool {
	for color, n := range cost.Phyrexian {
		if n == 0 {
			continue
		}
		cost.Phyrexian[color]--
		withLife := cost
		cost.Symbols[color]++
		return canPayPhyrexian(pool, cost, lifeDue, life, sources) || canPayPhyrexian(pool, withLife, lifeDue+phyrexianLife, life, sources)
	}
	return (lifeDue <= 0 || life >= lifeDue) && canPayWith(pool, cost, sources)
}

// payPhyrexian has player p choose how to pay each Phyrexian mana symbol of the cost (107.4f, 601.2h), as the cost is paid, and returns the mana left to pay, which has none.
// The life of the symbols paid with it is added to *life, which holds what the cost has them pay. A player is asked only for a symbol that either way can pay:
// the way of the rest of the cost, which the game has checked can be paid ([Game.checkCost]), decides the others.
func (g *Game) payPhyrexian(p PlayerID, id ObjectID, cost ManaCost, life *int) ManaCost {
	pool, have := g.players[p].pool, g.players[p].life
	for color := ColorWhite; color <= ColorGreen; color++ {
		for ; cost.Phyrexian[color] > 0; cost.Phyrexian[color]-- {
			// The symbol is no longer undecided, whichever way it is paid: a way is offered if the rest can still be paid.
			rest := cost
			rest.Phyrexian[color]--
			withMana := rest
			withMana.Symbols[color]++
			var options []Option
			if canPayPhyrexian(pool, withMana, *life, have, nil) {
				options = append(options, Option{Kind: OptionKindMana, Color: color})
			}
			if canPayPhyrexian(pool, rest, *life+phyrexianLife, have, nil) {
				options = append(options, Option{Kind: OptionKindNumber, Number: phyrexianLife})
			}
			if len(options) == 0 {
				options = append(options, Option{Kind: OptionKindMana, Color: color}) // the cost wasn't payable: pay as the symbol says
			}
			chosen := g.choose(Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPayPhyrexian}, Options: options, Least: 1, Most: 1})
			if chosen[0].Kind == OptionKindNumber {
				*life += phyrexianLife
			} else {
				cost.Symbols[color]++
			}
		}
	}
	return cost
}

// manaWanted returns the mana the player's mana abilities are to bring to pay the cost, with the value x announced for X: a Phyrexian mana symbol is paid with 2 life as long as
// their life total allows (119.4), and with mana of its color after that (107.4f).
func (g *Game) manaWanted(p PlayerID, cost Cost, x int) ManaCost {
	mana, life := cost.Mana.WithX(x), cost.life(x)
	for color := range mana.Phyrexian {
		for ; mana.Phyrexian[color] > 0; mana.Phyrexian[color]-- {
			if g.players[p].life >= life+phyrexianLife {
				life += phyrexianLife
			} else {
				mana.Symbols[color]++
			}
		}
	}
	return mana
}

// phyrexianLife is the life that pays a Phyrexian mana symbol instead of mana (107.4f).
const phyrexianLife = 2

// unpaid returns what is left of the cost once the mana pays what it can: each mana symbol with mana of its type, then the generic mana with the rest (107.4).
func unpaid(cost ManaCost, mana Mana) ManaCost {
	rest := 0
	for color, n := range mana {
		paid := min(n, cost.Symbols[color])
		cost.Symbols[color] -= paid
		rest += n - paid
	}
	cost.Generic = max(cost.Generic-rest, 0)
	return cost
}

// helpfulMana returns the ways player p could activate a mana ability of the sources that aren't in skip, among those the game could activate for them (see [Game.manaAvailable]),
// whose mana brings the pool closer to paying the cost and leaves the rest of it payable with the other sources.
func (g *Game) helpfulMana(p PlayerID, cost ManaCost, pool Mana, skip []ObjectID) []Option {
	sources := slices.DeleteFunc(g.manaAvailable(p), func(s manaSource) bool { return slices.Contains(skip, s.id) })
	var options []Option
	for i, s := range sources {
		others := slices.Delete(slices.Clone(sources), i, i+1)
		for _, o := range s.options {
			after := withMana(pool, o.mana)
			if shortfall(cost, pool) <= shortfall(cost, after) || !canPayWith(after, cost, others) {
				continue
			}
			options = append(options, Option{Kind: OptionKindObject, Object: s.id, Number: o.ability, Color: o.color})
		}
	}
	return options
}

// withMana returns the pool with the mana added.
func withMana(pool Mana, mana Mana) Mana {
	pool.Add(mana)
	return pool
}

// shortfall returns how much mana the pool lacks to pay the cost: colored symbols it holds none of, and generic mana beyond what is left.
func shortfall(cost ManaCost, pool Mana) int {
	missing, left := 0, 0
	for color, n := range cost.Symbols {
		missing += max(n-pool[color], 0)
		left += max(pool[color]-n, 0)
	}
	return missing + max(cost.Generic-left, 0)
}
