package engine

import (
	"errors"
	"fmt"
	"slices"
)

// ErrCantDeclareNow is returned when a player declares attackers or blockers while the game doesn't wait on them to (508.1, 509.1).
var ErrCantDeclareNow = errors.New("player can't declare now")

// ErrCantAttack is returned when a declaration of attackers names a permanent that can't attack: one that isn't an untapped creature, or that's declared twice (508.1a).
var ErrCantAttack = errors.New("permanent can't attack")

// ErrNotDefending is returned when an attacker is declared attacking a player who isn't a defending player: the attacking player, or a player who has left the game (802.2, 800.4a).
var ErrNotDefending = errors.New("not a defending player")

// Attack is a creature declared as an attacker, with the player it attacks (508.1b).
// In Commander, the active player may attack any opponent, so every opponent is a defending player (802.1, 802.2).
type Attack struct {
	Attacker ObjectID
	Defender int
}

// DeclareAttackers has the active player declare which creatures attack and which player each attacks, as the declare attackers step begins (508.1).
// An empty declaration attacks with nothing. The active player then receives priority (508.2).
func (g *Game) DeclareAttackers(p int, attacks []Attack) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("declare attackers: %w", err)
	}
	if q, ok := g.DeclaringPlayer(); !ok || q != p || g.step != StepDeclareAttackers {
		return fmt.Errorf("declare attackers: %w", ErrCantDeclareNow)
	}
	if err := g.checkAttacks(p, attacks); err != nil {
		return fmt.Errorf("declare attackers: %w", err) // 508.1: the illegal declaration is undone
	}
	pl := &g.players[p]
	for _, a := range attacks {
		pl.permanent(a.Attacker).Tapped = true // 508.1f
	}
	g.attacks = slices.Clone(attacks)
	g.declaring = nil
	g.giveActivePlayerPriority() // 508.2
	return nil
}

// checkAttacks returns why the declaration of attacks by player p is illegal, if it is.
func (g *Game) checkAttacks(p int, attacks []Attack) error {
	pl := &g.players[p]
	for i, a := range attacks {
		perm := pl.permanent(a.Attacker)
		if perm == nil {
			return fmt.Errorf("attack with %d: %w", a.Attacker, ErrNoSuchPermanent)
		}
		if !g.canAttack(*perm) {
			return fmt.Errorf("attack with %s: %w", perm.Name, ErrCantAttack) // 506.3, 508.1a
		}
		if slices.ContainsFunc(attacks[:i], func(b Attack) bool { return b.Attacker == a.Attacker }) {
			return fmt.Errorf("attack twice with %s: %w", perm.Name, ErrCantAttack)
		}
		if a.Defender == p || a.Defender < 0 || a.Defender >= len(g.players) || g.players[a.Defender].lost {
			return fmt.Errorf("attack player %d with %s: %w", a.Defender, perm.Name, ErrNotDefending) // 802.2, 800.4a
		}
	}
	return nil
}

// canAttack reports whether the active player's permanent is a creature able to attack: untapped (508.1a),
// and under their control continuously since their most recent turn began, which is the current turn (302.6).
func (g *Game) canAttack(perm Permanent) bool {
	c, _ := cardNamed(perm.Name)
	return c.cardType == cardTypeCreature && !perm.Tapped && perm.enteredTurn < g.turn
}

// canDeclareAttackers reports whether the active player controls a creature able to attack, so has a declaration of attackers to choose.
func (g *Game) canDeclareAttackers() bool {
	pl := &g.players[g.active]
	return !pl.lost && slices.ContainsFunc(pl.battlefield, g.canAttack)
}
