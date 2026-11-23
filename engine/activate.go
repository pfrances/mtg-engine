package engine

import (
	"errors"
	"fmt"
	"slices"
)

// Cost is the activation cost of an activated ability (602.1a), everything before the colon; its zero value is no cost, the mark of an ability that isn't an activated one.
type Cost struct {
	// Mana is the mana in the cost, such as {4}; X is the value its controller announces (107.3a).
	Mana ManaCost
	// Tap reports whether the cost has the tap symbol {T}: tapping the permanent whose ability it is (107.5).
	Tap bool
	// SacrificeSelf reports whether the cost has its controller sacrifice the permanent whose ability it is: "Sacrifice [this]" (701.21a).
	SacrificeSelf bool
	// Life is the life the cost has its controller pay (119.4).
	Life int
	// RemoveCounters is the counters the cost has its controller remove from the permanent whose ability it is: "Remove N [kind] counters from [this]".
	RemoveCounters CounterCost
}

// CounterCost is a number of counters of a kind to remove as a cost; its zero value is none.
type CounterCost struct {
	Kind CounterKind
	N    int
}

// isZero reports whether the cost is the zero value, no cost.
func (c Cost) isZero() bool { return c == Cost{} }

// ErrNoActivatedAbility is returned when a player activates an ability of a permanent that isn't an activated ability it has (602.1),
// or that is a mana ability, which [Game.TapForMana] activates instead (605.3a).
var ErrNoActivatedAbility = errors.New("permanent has no such activated ability")

// ErrNotEnoughLife is returned when a player activates an ability whose cost has them pay more life than their life total (119.4).
var ErrNotEnoughLife = errors.New("not enough life to pay the cost")

// ErrNotEnoughCounters is returned when a player activates an ability whose cost removes more counters than the permanent has (118.3).
var ErrNotEnoughCounters = errors.New("not enough counters to pay the cost")

// ErrCantActivateNow is returned when a player activates an ability that reads "Activate only as a sorcery" outside a main phase of their turn
// or while the stack isn't empty (602.5d).
var ErrCantActivateNow = errors.New("can't activate this ability now")

// ActivateAbility has player p activate the activated ability of the index, among the abilities of a permanent they control (602.2), with the choices they make for it,
// its targets and the value of X (601.2b-c, 602.2b): the ability goes on the stack as an object that isn't a card (602.2a),
// they pay its cost (601.2h), and they receive priority again (117.3c).
// An illegal activation is undone (602.2, 734): the game is as it was before.
func (g *Game) ActivateAbility(p PlayerID, id ObjectID, ability int, choices CastChoices) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.label(id), err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("activating an ability of %s: %w", g.label(id), ErrNoPriority) // 602.2, 117.1b
	}
	if g.permanentControlledBy(p, id) == nil {
		return fmt.Errorf("activating an ability of %s: %w", g.label(id), ErrNoSuchPermanent)
	}
	abilities := g.characteristics(id).abilities
	if ability < 0 || ability >= len(abilities) || abilities[ability].Cost.isZero() {
		return fmt.Errorf("activating ability %d of %s: %w", ability, g.Name(id), ErrNoActivatedAbility)
	}
	a := &abilities[ability]
	if a.SorcerySpeed && !g.canActAtSorcerySpeed(p) {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrCantActivateNow) // 602.5d
	}
	if choices.X < 0 {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrIllegalX) // 107.3a, 107.1b
	}
	if err := g.checkCost(p, id, a.Cost, choices.X); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err)
	}
	if err := g.checkTargets(a.Targets, choices.Targets, p); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err) // 602.2b, 601.2c
	}
	g.activate(p, id, a, choices)
	return nil
}

// activate puts the ability of the permanent player p activates on the stack (602.2a), with the targets they chose (601.2c), and has them pay its cost (601.2h);
// they then receive priority again (117.3c).
func (g *Game) activate(p PlayerID, source ObjectID, a *Ability, choices CastChoices) {
	id := g.putAbility(source, a, p)
	g.setTargets(id, choices.Targets)
	g.objects[id].x = choices.X // 107.3a
	g.pay(p, a.Cost.Mana.withX(choices.X))
	if a.Cost.Tap {
		g.setTapped(source, true)
	}
	g.loseLife(p, a.Cost.Life) // 119.4: paying life is losing it
	if rc := a.Cost.RemoveCounters; rc.N > 0 {
		g.addCounters(source, rc.Kind, -rc.N)
	}
	if a.Cost.SacrificeSelf {
		g.sacrifice(source)
	}
	g.retainPriority()
}

// checkCost returns why player p can't pay the activation cost of an ability of the permanent, with the value x announced for X, if they can't
// (601.2h: unpayable costs can't be paid).
func (g *Game) checkCost(p PlayerID, id ObjectID, c Cost, x int) error {
	if c.Tap && g.objects[id].tapped {
		return ErrTapped // 107.5
	}
	if c.Tap && g.isSummoningSick(id) {
		return ErrSummoningSick // 302.6, 602.5a
	}
	if !g.players[p].pool.canPay(c.Mana.withX(x)) {
		return ErrNotEnoughMana // 118.3
	}
	if c.Life > 0 && g.players[p].life < c.Life {
		return ErrNotEnoughLife // 119.4
	}
	if rc := c.RemoveCounters; rc.N > 0 && g.objects[id].counters[rc.Kind] < rc.N {
		return ErrNotEnoughCounters // 118.3
	}
	return nil
}

// sacrificeEach has each of the players sacrifice n permanents they control matching the filter, relative to them (701.21a), as they choose:
// each one chooses in APNAP order (101.4), then all the permanents chosen are sacrificed at once.
// A player who controls fewer such permanents sacrifices each of them.
func (g *Game) sacrificeEach(players []PlayerID, f ObjectFilter, n int) {
	var chosen []ObjectID
	for _, p := range g.apnap(players) {
		var candidates []ObjectID
		for _, id := range g.permanentsControlledBy(p) {
			if g.matches(f, id, p) {
				candidates = append(candidates, id)
			}
		}
		chosen = append(chosen, g.chooseToSacrifice(p, candidates, n)...)
	}
	g.beginSimultaneous()
	for _, id := range chosen {
		g.sacrifice(id)
	}
	g.endSimultaneous()
}

// chooseToSacrifice returns the n permanents among the candidates player p chooses to sacrifice, or every candidate if there are no more than n.
// It keeps what [Chooser.Sacrifice] returns that is a candidate, once each, and adds the first candidates not chosen if it returns too few.
func (g *Game) chooseToSacrifice(p PlayerID, candidates []ObjectID, n int) []ObjectID {
	if len(candidates) <= n {
		return candidates
	}
	var chosen []ObjectID
	for _, id := range g.chooser.Sacrifice(g, p, slices.Clone(candidates), n) {
		if len(chosen) < n && slices.Contains(candidates, id) && !slices.Contains(chosen, id) {
			chosen = append(chosen, id)
		}
	}
	for _, id := range candidates {
		if len(chosen) < n && !slices.Contains(chosen, id) {
			chosen = append(chosen, id)
		}
	}
	return chosen
}

// sacrifice has the controller of the permanent sacrifice it, moving it from the battlefield to its owner's graveyard (701.21a); it isn't destroyed.
func (g *Game) sacrifice(id ObjectID) { g.moveObject(id, zoneGraveyard, g.owner(id)) }
