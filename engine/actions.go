package engine

// PROTOTYPE (explore/options): at each priority, after the game has done what it does first (117.5: state-based actions, then triggered abilities),
// the engine lists what the player can do. Nothing is cached: every option, and its cost, is computed again from the game as it is when asked.

import (
	"errors"
	"slices"

	"mtg-engine/model"
)

// ErrNoSuchWay is returned when a player casts a card in a way it can't be cast now: from the zone it is in, for the cost they name (601.2a-b).
var ErrNoSuchWay = errors.New("the card can't be cast that way")

// ActionKind is what an option has the player do.
type ActionKind int

const (
	ActionPass     ActionKind = iota // pass priority (117.3d)
	ActionPlayLand                   // play a land, a special action (116.2a, 305.1)
	ActionCast                       // cast a spell (601.2)
	ActionActivate                   // activate an activated ability that isn't a mana ability (602.2)
)

// CastWay is one way a card can be cast now: from the zone it is in, for its mana cost ("") or the alternative cost of that name (601.2a-b, 118.9),
// as itself ("") or in the form of that name (601.3e): a half of a split card or [model.FormFused], its Adventure, [model.FormPrototype], the back face of a modal double-faced card (712.8b).
type CastWay struct {
	From model.Zone
	Cost string
	As   string
}

// fromWhereItIs reports whether the way leaves the zone unsaid, as [CastChoices] may: the card is cast from the zone it is in.
func (w CastWay) fromWhereItIs() bool { return w.From == 0 }

// Proposal is how a player casts a card, as they choose it (601.2a-b): the way, the permission they cast it through (601.3),
// and the optional costs they pay, by index into the card's: Rout's {2} for flash. [Game.Actions] lists each a card may be cast with now,
// and [CastChoices] hands the one chosen back to [Game.CastSpell]; the value of X is chosen apart (601.2b).
type Proposal struct {
	// Way is the zone the card is cast from, the cost and the form. A zero From in [CastChoices] is the zone the card is in.
	Way CastWay
	// Via is the permission; the zero Permission in [CastChoices] is the only one that allows the way and the optional costs.
	Via      Permission
	Optional []int
}

// Action is one thing the player who has priority can do now.
type Action struct {
	// Proposal is, for ActionCast, how the card is cast: what to pass on in [CastChoices]. For ActionPlayLand only its Way.As is set: the face to play as the land (712.9),
	// which [Game.PlayLandAs] takes.
	Proposal

	Kind   ActionKind
	Object ObjectID // the card to play or cast, or the permanent whose ability to activate
	// X is, for ActionCast of a spell with X in its mana cost, the values of X it may be cast with (601.3a); the player chooses one as they cast it.
	X       XValues
	Ability int // for ActionActivate, the index of the ability
	// Cost is an estimate: the total cost as the game is now (601.2f), before any mode, X or target is chosen. It is what the player will pay
	// unless what they choose as they cast changes it, as the value of X does, or a reduction that depends on the targets: the cost is only
	// locked in after the targets (601.2c, 601.2f). [Game.CastCost] returns the exact cost for the choices.
	Cost Cost
	// Payable reports whether the player has the mana for it, in their pool and from the untapped permanents they could tap for mana, and the rest of the cost.
	// It is computed for Cost, so it doesn't see what the modes and targets chosen change of it: under Elderwood Scion, Heartless Act may be
	// listed unpayable with {B}, though cast at the Scion it costs {B}. It doesn't look at whether there is a legal target either,
	// nor at mana abilities with a cost of their own.
	Payable bool
}

// Actions returns what player p can do now, if they have priority: pass, play a land, cast the cards they can from any zone, in any of the ways they can,
// and activate the abilities of their permanents. A card that can be cast in several ways is listed once for each.
// Options it can't pay for are listed too, with Payable false, so that a player sees what is out of reach.
func (g *Game) Actions(p PlayerID) []Action {
	if !g.hasPriority(p) {
		return nil
	}
	actions := []Action{{Kind: ActionPass, Payable: true}}
	if g.canActAtSorcerySpeed(p) && g.players[p].landsPlayed == 0 {
		for _, id := range g.castable(p) { // a land is played from where it may be cast from, when a rule lets them (116.2a)
			for _, face := range g.landFaces(newCastCtx(p, id)) {
				actions = append(actions, Action{Kind: ActionPlayLand, Object: id, Way: CastWay{As: face}, Payable: true})
			}
		}
	}
	for _, id := range g.castable(p) {
		cc := newCastCtx(p, id)
		cands, _ := g.canBegin(cc)
		for _, cand := range cands {
			cand.x = cand.xs.Min() // the cheapest value of X, whose cost the offer shows
			cost := g.totalCost(cc, cand)
			actions = append(actions, Action{
				Kind: ActionCast, Object: id, Proposal: cand.Proposal, X: cand.xs, Cost: cost, Payable: g.canAfford(p, id, payable(cost, cand), cand.xs.Min()),
			})
		}
	}
	for _, id := range g.permanentsControlledBy(p) {
		for i, a := range g.characteristics(id).abilities {
			if !a.Activated || a.Mana.Exists() || (a.SorcerySpeed && !g.canActAtSorcerySpeed(p)) {
				continue
			}
			actions = append(actions, Action{Kind: ActionActivate, Object: id, Ability: i, Cost: a.Cost, Payable: g.canAfford(p, id, a.Cost, 0)})
		}
	}
	return actions
}

// castable returns the cards player p might cast from where they are, which [Game.canBegin] then narrows: their hand, their graveyard, the top of their library,
// their command zone, and every card in exile, as an effect may let them cast another player's (Hostage Taker).
func (g *Game) castable(p PlayerID) []ObjectID {
	pl := &g.players[p]
	ids := slices.Concat(pl.hand, pl.graveyard, pl.commandZone, g.exile)
	if n := len(pl.library); n > 0 {
		ids = append(ids, pl.library[n-1])
	}
	return ids
}

// canAfford reports whether player p could pay the cost of the object, with X at x: the mana from their pool and from tapping the untapped permanents they control
// that have a mana ability, each for one mana of a color it could produce (a greedy match, which a prototype can live with), and the rest of the cost.
func (g *Game) canAfford(p PlayerID, id ObjectID, c Cost, x int) bool {
	if c.Tap && (g.objects[id].tapped || g.isSummoningSick(id)) {
		return false
	}
	if c.TapUntapped != nil && len(g.tapCandidates(p, id, c)) == 0 {
		return false
	}
	if life := c.life(x); life > 0 && g.players[p].life < life {
		return false
	}
	if rc := c.RemoveCounters; rc.N > 0 && g.objects[id].counters[rc.Kind] < rc.N {
		return false
	}
	need := c.Mana
	need.Generic += need.X * x
	pool := g.players[p].pool
	for color, n := range need.Symbols { // the pool pays the colored symbols first, then the generic
		paid := min(n, pool[color])
		need.Symbols[color] -= paid
		pool[color] -= paid
	}
	for _, n := range pool {
		need.Generic -= n
	}
	for _, src := range g.permanentsControlledBy(p) {
		if src == id && c.Tap {
			continue
		}
		hasMana := slices.ContainsFunc(g.characteristics(src).abilities, func(a Ability) bool { return a.Mana.Exists() })
		if !hasMana || g.objects[src].tapped || g.isSummoningSick(src) {
			continue
		}
		colors := g.colorsCouldProduce(src)
		paid := false
		for color, n := range need.Symbols {
			if n > 0 && colors.has(Color(color)) {
				need.Symbols[color]--
				paid = true
				break
			}
		}
		if !paid {
			need.Generic--
		}
		need.Generic -= g.extraManaOf(src) // a source of {C}{C} pays {2}
	}
	for _, n := range need.Symbols {
		if n > 0 {
			return false
		}
	}
	return need.Generic <= 0
}

// extraManaOf returns how many more mana than one the permanent adds with its mana ability that adds the most, as Sol Ring's {C}{C} does.
func (g *Game) extraManaOf(id ObjectID) int {
	most := 1
	for _, a := range g.characteristics(id).abilities {
		if a.Mana.Kind != model.ManaAbilityKindFixed {
			continue
		}
		total := 0
		for _, n := range a.Mana.Mana {
			total += n
		}
		most = max(most, total)
	}
	return most - 1
}
