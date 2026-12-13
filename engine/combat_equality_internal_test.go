package engine

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

// TestCombatDoesAsTheGameDid checks that each method of combat does what the code of the game it replaces does, on each state of the corpus (#277).
// It goes with the old code.
func TestCombatDoesAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustCorpus(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			for _, call := range combatCalls(s.game) {
				if diff := mustCompare(t, s, call.oldCode, call.newCode); diff != "" {
					t.Errorf("%s: the old and the new code differ on %s (-old +new):\n%s", s.name, call.name, diff)
				}
			}
		})
	}
}

// combatCall is one thing combat does, as the old code and as the new one do it.
type combatCall struct {
	name             string
	oldCode, newCode func(g *Game) any
}

// combatCalls are the calls compared on a state: all that combat tells of it, what it does as each step of the phase begins and as the game settles,
// and each declaration, legal or not, a player could try.
func combatCalls(g *Game) []combatCall {
	calls := []combatCall{
		{name: "what combat tells", oldCode: oldCombatReads, newCode: newCombatReads},
		{
			name: "what a choice waited for has it tell",
			oldCode: func(g *Game) any {
				g.waiting = &Choice{}
				defer func() { g.waiting = nil }()
				p, ok := g.DeclaringPlayer()
				return []any{p, ok, g.BlockOptions(p)}
			},
			newCode: func(g *Game) any {
				g.waiting = &Choice{}
				defer func() { g.waiting = nil }()
				p, ok := g.combat.declaringPlayer((*combatPort)(g))
				return []any{p, ok, g.combat.blockOptions((*combatPort)(g), p)}
			},
		},
		{
			name: "the declare attackers step beginning",
			oldCode: func(g *Game) any {
				return awaited(g, g.beginAttackDeclaration)
			},
			newCode: func(g *Game) any {
				return awaited(g, func() { g.combat.beginAttackDeclaration((*combatPort)(g)) })
			},
		},
		{
			name: "the declare blockers step beginning",
			oldCode: func(g *Game) any {
				return awaited(g, g.beginBlockDeclaration)
			},
			newCode: func(g *Game) any {
				return awaited(g, func() { g.combat.beginBlockDeclaration((*combatPort)(g)) })
			},
		},
		{
			name:    "a combat damage step beginning",
			oldCode: func(g *Game) any { g.beginDamageStep(); return nil },
			newCode: func(g *Game) any { g.combat.beginDamageStep((*combatPort)(g)); return nil },
		},
		{
			name:    "combat damage",
			oldCode: func(g *Game) any { g.dealCombatDamage(); return nil },
			newCode: func(g *Game) any { g.combat.dealCombatDamage((*combatPort)(g)); return nil },
		},
		{
			name: "both combat damage steps",
			oldCode: func(g *Game) any {
				for range 2 {
					g.beginDamageStep()
					g.dealCombatDamage()
				}
				return nil
			},
			newCode: func(g *Game) any {
				for range 2 {
					g.combat.beginDamageStep((*combatPort)(g))
					g.combat.dealCombatDamage((*combatPort)(g))
				}
				return nil
			},
		},
		{
			name:    "what stopped being a creature or a planeswalker leaving combat",
			oldCode: func(g *Game) any { g.removeWhatStoppedBeing(); return nil },
			newCode: func(g *Game) any { g.combat.removeWhatStoppedBeing((*combatPort)(g)); return nil },
		},
	}
	declared, refused := attackDeclarations(g)
	calls = append(calls, combatCall{
		name: "the attacks refused",
		oldCode: func(g *Game) any {
			var errs []string
			for _, d := range refused {
				errs = append(errs, combatError(g.declareAttackers(d.player, d.attacks)))
			}
			return errs
		},
		newCode: func(g *Game) any {
			var errs []string
			for _, d := range refused {
				errs = append(errs, combatError(g.combat.declareAttackers((*combatPort)(g), d.player, slices.Clone(d.attacks))))
			}
			return errs
		},
	})
	for _, d := range declared {
		calls = append(calls, combatCall{
			name: fmt.Sprintf("player %d attacking with %+v", d.player, d.attacks),
			oldCode: func(g *Game) any {
				return combatError(g.declareAttackers(d.player, slices.Clone(d.attacks)))
			},
			newCode: func(g *Game) any {
				return combatError(g.combat.declareAttackers((*combatPort)(g), d.player, slices.Clone(d.attacks)))
			},
		})
	}
	blocked, unblocked := blockDeclarations(g)
	calls = append(calls, combatCall{
		name: "the blocks refused",
		oldCode: func(g *Game) any {
			var errs []string
			for _, d := range unblocked {
				errs = append(errs, combatError(g.declareBlockers(d.player, d.blocks)))
			}
			return errs
		},
		newCode: func(g *Game) any {
			var errs []string
			for _, d := range unblocked {
				errs = append(errs, combatError(g.combat.declareBlockers((*combatPort)(g), d.player, d.blocks)))
			}
			return errs
		},
	})
	for _, d := range blocked {
		calls = append(calls, combatCall{
			name:    fmt.Sprintf("player %d blocking with %+v", d.player, d.blocks),
			oldCode: func(g *Game) any { return combatError(g.declareBlockers(d.player, d.blocks)) },
			newCode: func(g *Game) any { return combatError(g.combat.declareBlockers((*combatPort)(g), d.player, d.blocks)) },
		})
	}
	return calls
}

// awaited returns whom the game waits on once the step has begun, then has it wait on whom it did, as it plays on from a step that needn't be that one.
func awaited(g *Game, begin func()) []PlayerID {
	before := g.combat.declaring
	defer func() { g.combat.declaring = before }()
	begin()
	return g.combat.declaring
}

// combatError returns what an error of a declaration says and which of the errors a caller tells apart it is.
func combatError(err error) string {
	if err == nil {
		return "none"
	}
	sentinels := []error{ErrCantDeclareNow, ErrCantAttack, ErrNotDefending, ErrCantBlock, ErrNoSuchPermanent, ErrUnknownPlayer, ErrGameOver, ErrLeftGame}
	return fmt.Sprintf("%v (%d)", err, slices.IndexFunc(sentinels, func(s error) bool { return errors.Is(err, s) }))
}

type attackDeclaration struct {
	player  PlayerID
	attacks []Attack
}

// attackDeclarations returns the declarations of attackers to compare on a state: those the game accepts, each compared alone, and those it doesn't.
func attackDeclarations(g *Game) (accepted, refused []attackDeclaration) {
	active := g.turn.Active()
	var tries []attackDeclaration
	for p := PlayerID(-1); p <= g.players.Count(); p++ {
		tries = append(tries, attackDeclaration{player: p})
	}
	// What each creature that can attack would attack: every player, and every permanent as a planeswalker, of each player.
	var targets []Attack
	for p := range g.players.Count() {
		targets = append(targets, Attack{Defender: p})
		for _, id := range g.objects.battlefield {
			targets = append(targets, Attack{Defender: p, Planeswalker: id})
		}
	}
	targets = append(targets, Attack{Defender: -1}, Attack{Defender: g.players.Count()})
	var able []Attack
	for _, id := range append(slices.Clone(g.objects.battlefield), 0) {
		for _, to := range targets {
			to.Attacker = id
			tries = append(tries, attackDeclaration{player: active, attacks: []Attack{to}})
		}
		if g.CanAttack(id) {
			attack := Attack{Attacker: id, Defender: g.players.NextInGame(active)}
			able = append(able, attack)
			tries = append(tries, attackDeclaration{player: active, attacks: []Attack{attack, attack}})
		}
	}
	tries = append(tries, attackDeclaration{player: active, attacks: able})
	for _, d := range tries {
		switch {
		case refuses(g, func(c *Game) error { return c.declareAttackers(d.player, slices.Clone(d.attacks)) }):
			refused = append(refused, d)
		case len(d.attacks) != 1 || d.attacks[0].Planeswalker != 0 || d.attacks[0].Defender == g.players.NextInGame(active):
			accepted = append(accepted, d)
		}
	}
	return accepted, refused
}

// refuses reports whether the declaration is refused, made on a clone of the game that is then dropped.
func refuses(g *Game, declare func(*Game) error) bool {
	clone := g.Clone()
	clone.SetUnreplayable(true)
	return declare(clone) != nil
}

type blockDeclaration struct {
	player PlayerID
	blocks []Block
}

// blockDeclarations returns the declarations of blockers to compare on a state: those the game accepts, each compared alone, and those it doesn't.
func blockDeclarations(g *Game) (accepted, refused []blockDeclaration) {
	var tries []blockDeclaration
	for p := PlayerID(-1); p <= g.players.Count(); p++ {
		tries = append(tries, blockDeclaration{player: p})
	}
	if p, ok := g.DeclaringPlayer(); ok {
		var pairs []Block
		for _, blocker := range append(slices.Clone(g.objects.battlefield), 0) {
			for _, a := range g.combat.attacks {
				pairs = append(pairs, Block{Blocker: blocker, Attacker: a.Attacker})
			}
		}
		for i, b := range pairs {
			tries = append(tries, blockDeclaration{player: p, blocks: []Block{b}})
			for _, other := range pairs[i:] {
				tries = append(tries, blockDeclaration{player: p, blocks: []Block{b, other}})
			}
		}
	}
	for _, d := range tries {
		if refuses(g, func(c *Game) error { return c.declareBlockers(d.player, d.blocks) }) {
			refused = append(refused, d)
		} else {
			accepted = append(accepted, d)
		}
	}
	return accepted, refused
}

// oldCombatReads returns all the game tells of combat without changing it.
func oldCombatReads(g *Game) any {
	read := []any{g.DamageStep()}
	p, ok := g.DeclaringPlayer()
	read = append(read, p, ok, g.canDeclareAttackers(), g.blockingPlayers(), g.creaturesInCombat())
	ids := append(slices.Clone(g.objects.battlefield), 0)
	for _, id := range ids {
		read = append(read, g.CanAttack(id), g.canAttack(id), g.assignsCombatDamage(id), g.strikesFirst(id), g.isUntappedCreature(id))
		for p := range g.players.Count() {
			read = append(read, g.isPlaneswalkerOf(p, id))
		}
		for _, source := range ids {
			if id != 0 && source != 0 {
				read = append(read, g.lethalDamage(source, id))
			}
		}
	}
	in := g.combatRulesInForce()
	for _, attacker := range g.objects.battlefield {
		read = append(read, in.minimumBlockers(g.objectOf(attacker)))
		for _, blocker := range g.objects.battlefield {
			read = append(read, in.mayBlock(g.objectOf(blocker), g.objectOf(attacker)))
		}
	}
	for p := PlayerID(-1); p <= g.players.Count(); p++ {
		read = append(read, g.waitsOnBlockers(p), g.BlockOptions(p))
		if g.players.IsPlayer(p) {
			read = append(read, g.canDeclareBlockers(&in, p))
		}
	}
	for _, b := range g.combat.blocks {
		read = append(read, g.blocking(b))
	}
	for _, a := range g.combat.attacks {
		to, ok := g.attacked(a)
		read = append(read, to, ok)
		for _, c := range divisions(g, a) {
			read = append(read, g.legalDivision(&c.choice, c.chosen))
		}
	}
	return read
}

// newCombatReads returns what [oldCombatReads] does, as combat tells it.
func newCombatReads(g *Game) any {
	c, port := &g.combat, (*combatPort)(g)
	read := []any{c.currentDamageStep(port)}
	p, ok := c.declaringPlayer(port)
	read = append(read, p, ok, c.canDeclareAttackers(port), c.blockingPlayers(port), c.creaturesInCombat(port))
	ids := append(slices.Clone(g.objects.battlefield), 0)
	for _, id := range ids {
		read = append(read, c.canDeclareAsAttacker(port, id), c.canAttack(port, id), c.assignsCombatDamage(port, id), c.strikesFirst(port, id), c.isUntappedCreature(port, id))
		for p := range g.players.Count() {
			read = append(read, c.isPlaneswalkerOf(port, p, id))
		}
		for _, source := range ids {
			if id != 0 && source != 0 {
				read = append(read, c.lethalDamage(port, source, id))
			}
		}
	}
	in := c.rulesInForce(port)
	for _, attacker := range g.objects.battlefield {
		read = append(read, in.minimumBlockers(g.objectOf(attacker)))
		for _, blocker := range g.objects.battlefield {
			read = append(read, in.mayBlock(g.objectOf(blocker), g.objectOf(attacker)))
		}
	}
	for p := PlayerID(-1); p <= g.players.Count(); p++ {
		read = append(read, c.waitsOnBlockers(port, p), c.blockOptions(port, p))
		if g.players.IsPlayer(p) {
			read = append(read, c.canDeclareBlockers(port, &in, p))
		}
	}
	for _, b := range c.blocks {
		read = append(read, c.blocking(port, b))
	}
	for _, a := range c.attacks {
		to, ok := c.attacked(port, a)
		read = append(read, to, ok)
		for _, d := range divisions(g, a) {
			read = append(read, c.legalDivision(port, &d.choice, d.chosen))
		}
	}
	return read
}

type division struct {
	choice Choice
	chosen []int
}

// divisions returns ways to divide four damage of the attack among the creatures blocking it and what it attacks, legal or not (510.1c).
func divisions(g *Game, a Attack) []division {
	var options []Option
	for _, b := range g.combat.blocks {
		if b.Attacker == a.Attacker && g.objects.permanent(b.Blocker) != nil {
			options = append(options, Option{Kind: OptionKindObject, Object: b.Blocker})
		}
	}
	if to, ok := g.attacked(a); ok {
		options = append(options, to)
	}
	if len(options) == 0 {
		return nil
	}
	choice := Choice{Object: a.Attacker, Options: options}
	ways := [][]int{nil}
	for range 4 {
		var longer [][]int
		for _, way := range ways {
			from := 0
			if len(way) > 0 {
				from = way[len(way)-1]
			}
			for i := from; i < len(options); i++ {
				longer = append(longer, append(slices.Clone(way), i))
			}
		}
		ways = longer
	}
	d := []division{{choice: Choice{Options: options}, chosen: []int{0}}} // no attacker's
	for _, way := range ways {
		d = append(d, division{choice: choice, chosen: way})
	}
	return d
}
