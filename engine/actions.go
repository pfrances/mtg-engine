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

// CastWay is one way a card can be cast now: from the zone it is in, for its mana cost ("") or the alternative cost of that name (601.2a-b, 118.9).
type CastWay struct {
	From model.Zone
	Cost string
}

// Action is one thing the player who has priority can do now.
type Action struct {
	Kind    ActionKind
	Object  ObjectID // the card to play or cast, or the permanent whose ability to activate
	Way     CastWay  // for ActionCast
	Ability int      // for ActionActivate, the index of the ability
	// Cost is the total cost as the game is now (601.2f). It is what the player will pay unless what they choose as they cast changes it,
	// as the value of X does, or a reduction that depends on the targets: the cost is only locked in after the targets (601.2c, 601.2f).
	Cost Cost
	// Payable reports whether the player has the mana for it, in their pool and from the untapped permanents they could tap for mana, and the rest of the cost.
	// It doesn't look at whether there is a legal target, nor at mana abilities with a cost of their own.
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
	for _, id := range g.players[p].hand {
		if g.characteristics(id).types.Has(CardTypeLand) && g.canActAtSorcerySpeed(p) && g.players[p].landsPlayed == 0 {
			actions = append(actions, Action{Kind: ActionPlayLand, Object: id, Payable: true})
		}
	}
	for _, id := range g.castable(p) {
		for _, way := range g.castWays(p, id) {
			cost, err := g.totalCost(p, id, way, 0)
			if err != nil {
				continue // a land, or not now
			}
			actions = append(actions, Action{Kind: ActionCast, Object: id, Way: way, Cost: cost, Payable: g.canAfford(p, id, cost)})
		}
	}
	for _, id := range g.permanentsControlledBy(p) {
		for i, a := range g.characteristics(id).abilities {
			if !a.Activated || a.Mana.exists() || (a.SorcerySpeed && !g.canActAtSorcerySpeed(p)) {
				continue
			}
			actions = append(actions, Action{Kind: ActionActivate, Object: id, Ability: i, Cost: a.Cost, Payable: g.canAfford(p, id, a.Cost)})
		}
	}
	return actions
}

// castable returns the cards player p might cast from where they are: their hand, their graveyard, and exile, which [Game.castWays] then narrows.
func (g *Game) castable(p PlayerID) []ObjectID {
	var ids []ObjectID
	ids = append(ids, g.players[p].hand...)
	ids = append(ids, g.players[p].graveyard...)
	for _, id := range g.exile {
		if g.owner(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}

// castWays returns the ways player p can cast the card from the zone it is in (601.2a-b). The costs are its mana cost and its alternative costs (118.9);
// the zones a cost may be used from are the hand (601.2a: the default), those its own abilities permit, and those an effect of the game permits.
func (g *Game) castWays(p PlayerID, id ObjectID) []CastWay {
	o := &g.objects[id]
	def := g.cards[o.card].def
	costs := []string{""}
	for _, alt := range def.AlternativeCosts {
		costs = append(costs, alt.Name)
	}
	var ways []CastWay
	for _, cost := range costs {
		way := CastWay{From: o.zone, Cost: cost}
		if g.permits(p, id, way) {
			ways = append(ways, way)
		}
	}
	return ways
}

// permits reports whether player p may cast the card in that way, from the three sources: the rules, the card's abilities, and the effects of the game.
func (g *Game) permits(p PlayerID, id ObjectID, way CastWay) bool {
	o := &g.objects[id]
	if way.From != o.zone {
		return false
	}
	if way.From == zoneHand { // 601.2a: any cost may be used from the hand
		return g.inZone(id, zoneHand, p)
	}
	if g.owner(id) != p {
		return false
	}
	for _, perm := range g.cards[o.card].def.CastPermissions { // "You may cast this card from your graveyard using its warp ability."
		if perm.From == way.From && perm.Using == way.Cost {
			return true
		}
	}
	// The one effect that permits casting so far: warp's, a warped card from exile for its mana cost on a later turn (702.185a-b).
	// More of them ("you may cast that card this turn") would be a list of such permissions the game holds, each for an object, a way and a duration.
	return way.From == zoneExile && way.Cost == "" && o.warped && o.enteredTurn < g.turn
}

// totalCost returns the total cost for player p to cast the card in that way (601.2f), or why they can't cast it now: it's a land, or it isn't the right time.
// It starts from the mana cost or the alternative cost, has the card's Cast change it, adds the additional cost and the additional generic mana (a commander's tax),
// then what the continuous effects of the game add or take, and floors it at {0} once everything is counted.
func (g *Game) totalCost(p PlayerID, id ObjectID, way CastWay, additional int) (Cost, error) {
	c := g.characteristics(id)
	if c.types.Has(CardTypeLand) {
		return Cost{}, ErrCantCastLand
	}
	if !c.types.Has(CardTypeInstant) && !c.keywords.Has(model.KeywordFlash) && !g.canActAtSorcerySpeed(p) {
		return Cost{}, ErrCantCastNow // 117.1a, 304.1, 702.8a
	}
	def := g.cards[g.objects[id].card].def
	base := model.Cost{Mana: c.cost}
	if way.Cost != "" {
		i := slices.IndexFunc(def.AlternativeCosts, func(a model.AlternativeCost) bool { return a.Name == way.Cost })
		if i < 0 {
			return Cost{}, ErrNoSuchWay
		}
		base = def.AlternativeCosts[i].Cost // 118.9: it stands where the mana cost does
	}
	v := g.view(id, p)
	if def.Cast != nil {
		base = def.Cast(v, base) // 118.9d: what the card does to its cost applies to an alternative cost too
	}
	base.Mana = base.Mana.Plus(def.AdditionalCost.Mana)
	base.Mana.Generic += additional
	base = g.costEffects(v, base)
	base = base.Total()         // 601.2f: never below {0}
	total := def.AdditionalCost // with its X life, if it has one, which the cost's life adds to
	total.Mana = base.Mana
	if base.Life > 0 {
		total.Life = Fixed(total.Life.n + base.Life)
	}
	return total, nil
}

// costEffects adds what the static abilities of the permanents on the battlefield add to the cost of the spell the view is from (611.3, 601.2f): Thalia's {1} more.
func (g *Game) costEffects(v *view, c model.Cost) model.Cost {
	spell := v.Object(v.source)
	for _, id := range g.battlefield {
		for _, e := range g.cards[g.objects[id].card].def.SpellCosts {
			if e.Spells(g.view(id, g.controller(id)), spell) {
				c = c.More(model.Generic(e.Generic))
			}
		}
	}
	return c
}

// canAfford reports whether player p could pay the cost of the object, with X at 0: the mana from their pool and from tapping the untapped permanents they control
// that have a mana ability, each for one mana of a color it could produce (a greedy match, which a prototype can live with), and the rest of the cost.
func (g *Game) canAfford(p PlayerID, id ObjectID, c Cost) bool {
	if c.Tap && (g.objects[id].tapped || g.isSummoningSick(id)) {
		return false
	}
	if life := c.life(0); life > 0 && g.players[p].life < life {
		return false
	}
	if rc := c.RemoveCounters; rc.N > 0 && g.objects[id].counters[rc.Kind] < rc.N {
		return false
	}
	need := c.Mana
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
		hasMana := slices.ContainsFunc(g.characteristics(src).abilities, func(a Ability) bool { return a.Mana.exists() })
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
	}
	for _, n := range need.Symbols {
		if n > 0 {
			return false
		}
	}
	return need.Generic <= 0
}
