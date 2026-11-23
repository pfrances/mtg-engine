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

// ErrCantBlock is returned when a declaration of blockers names a permanent that can't block: one that isn't an untapped creature, or that's declared twice,
// or when it blocks a creature that isn't attacking the declaring player (509.1a, 802.4a) or that a restriction keeps it from blocking, such as flying (509.1b).
var ErrCantBlock = errors.New("permanent can't block that")

// combat is the state of the combat phase (506): the declarations the game waits on and the creatures in combat.
// It's cleared as the end of combat step ends (511.3).
type combat struct {
	// declaring lists the players the game waits on to declare attackers or blockers, the next one first (508.1, 509.1, 802.4).
	// No player has priority while it isn't empty.
	declaring []PlayerID
	attacks   []Attack // the attacking creatures, in the order they were declared
	blocks    []Block  // the blocking creatures, in the order they were declared
}

// removeFromCombat removes a creature that left the battlefield from combat (506.4).
// An attacker that left can't be blocked anymore, and the creatures that blocked it deal no combat damage (510.1d), so its blocks go too.
// A blocker that left keeps its block listed, since the attacker it blocked remains blocked (509.1h); dealCombatDamage skips it.
func (c *combat) removeFromCombat(id ObjectID) {
	c.attacks = slices.DeleteFunc(c.attacks, func(a Attack) bool { return a.Attacker == id })
	c.blocks = slices.DeleteFunc(c.blocks, func(b Block) bool { return b.Attacker == id })
}

// Attack is a creature declared as an attacker, with the player it attacks (508.1b).
// In Commander, the active player may attack any opponent, so every opponent is a defending player (802.1, 802.2).
type Attack struct {
	Attacker ObjectID
	Defender PlayerID
}

// DeclareAttackers has the active player declare which creatures attack and which player each attacks, as the declare attackers step begins (508.1).
// An empty declaration attacks with nothing. The active player then receives priority (508.2).
func (g *Game) DeclareAttackers(p PlayerID, attacks []Attack) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("declaring attackers: %w", err)
	}
	if q, ok := g.DeclaringPlayer(); !ok || q != p || g.step != StepDeclareAttackers {
		return fmt.Errorf("declaring attackers: %w", ErrCantDeclareNow)
	}
	if err := g.checkAttacks(p, attacks); err != nil {
		return fmt.Errorf("declaring attackers: %w", err) // 508.1: the illegal declaration is undone
	}
	for _, a := range attacks {
		if !g.characteristics(a.Attacker).keywords.Has(KeywordVigilance) { // 702.20b
			g.permanent(a.Attacker).tapped = true // 508.1f
		}
	}
	g.combat.attacks = slices.Clone(attacks)
	g.combat.declaring = nil
	g.givePriority(g.active) // 508.2
	return nil
}

// checkAttacks returns why the declaration of attacks by player p is illegal, if it is.
func (g *Game) checkAttacks(p PlayerID, attacks []Attack) error {
	for i, a := range attacks {
		perm := g.permanentControlledBy(p, a.Attacker)
		if perm == nil {
			return fmt.Errorf("attacking with %d: %w", a.Attacker, ErrNoSuchPermanent)
		}
		if !g.canAttack(a.Attacker) {
			return fmt.Errorf("attacking with %s: %w", g.Name(a.Attacker), ErrCantAttack) // 506.3, 508.1a
		}
		if slices.ContainsFunc(attacks[:i], func(b Attack) bool { return b.Attacker == a.Attacker }) {
			return fmt.Errorf("attacking twice with %s: %w", g.Name(a.Attacker), ErrCantAttack)
		}
		if a.Defender == p || a.Defender < 0 || a.Defender >= g.playerCount() || g.players[a.Defender].lost {
			return fmt.Errorf("attacking player %d with %s: %w", a.Defender, g.Name(a.Attacker), ErrNotDefending) // 802.2, 800.4a
		}
	}
	return nil
}

// canAttack reports whether the active player's permanent is a creature able to attack: untapped (508.1a),
// and under their control continuously since their most recent turn began, which is the current turn (302.6).
// TODO(#10): haste lifts the second condition.
func (g *Game) canAttack(id ObjectID) bool {
	return g.isCreature(id) && !g.objects[id].tapped && g.players[g.active].controlledSinceTurnBegan(&g.objects[id])
}

// canDeclareAttackers reports whether the active player controls a creature able to attack, so has a declaration of attackers to choose.
func (g *Game) canDeclareAttackers() bool {
	return !g.players[g.active].lost && slices.ContainsFunc(g.permanentsControlledBy(g.active), g.canAttack)
}

// Block is a creature declared as a blocker, with the attacking creature it blocks (509.1a).
type Block struct {
	Blocker  ObjectID
	Attacker ObjectID
}

// DeclareBlockers has a defending player declare which creatures block and which attacker each blocks, as the declare blockers step begins (509.1).
// Each attacked player declares in turn, in APNAP order (802.4); see [Game.DeclaringPlayer]. An empty declaration blocks with nothing.
// Once the last of them has declared, the active player receives priority (509.2).
func (g *Game) DeclareBlockers(p PlayerID, blocks []Block) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("declaring blockers: %w", err)
	}
	if q, ok := g.DeclaringPlayer(); !ok || q != p || g.step != StepDeclareBlockers {
		return fmt.Errorf("declaring blockers: %w", ErrCantDeclareNow)
	}
	if err := g.checkBlocks(p, blocks); err != nil {
		return fmt.Errorf("declaring blockers: %w", err) // 509.1: the illegal declaration is undone
	}
	g.combat.blocks = append(g.combat.blocks, blocks...)
	g.combat.declaring = g.combat.declaring[1:]
	if len(g.combat.declaring) == 0 {
		g.givePriority(g.active) // 509.2
	}
	return nil
}

// checkBlocks returns why the declaration of blocks by player p is illegal, if it is.
func (g *Game) checkBlocks(p PlayerID, blocks []Block) error {
	for i, b := range blocks {
		perm := g.permanentControlledBy(p, b.Blocker)
		if perm == nil {
			return fmt.Errorf("blocking with %d: %w", b.Blocker, ErrNoSuchPermanent)
		}
		if !g.canBlock(b.Blocker) {
			return fmt.Errorf("blocking with %s: %w", g.Name(b.Blocker), ErrCantBlock) // 506.3, 509.1a
		}
		if slices.ContainsFunc(blocks[:i], func(o Block) bool { return o.Blocker == b.Blocker }) {
			return fmt.Errorf("blocking twice with %s: %w", g.Name(b.Blocker), ErrCantBlock) // 509.1a: one creature for it to block
		}
		if !slices.Contains(g.combat.attacks, Attack{Attacker: b.Attacker, Defender: p}) {
			return fmt.Errorf("blocking %d with %s: %w", b.Attacker, g.Name(b.Blocker), ErrCantBlock) // 802.4a
		}
		if !g.canBlockAttacker(b.Blocker, b.Attacker) {
			return fmt.Errorf("blocking %s with %s: %w", g.Name(b.Attacker), g.Name(b.Blocker), ErrCantBlock) // 509.1b
		}
	}
	return nil
}

// blockingPlayers returns the players attacked this combat who control a creature able to block, so have a declaration of blockers to choose, in APNAP order (101.4, 802.4).
func (g *Game) blockingPlayers() []PlayerID {
	var players []PlayerID
	for i := PlayerID(1); i < g.playerCount(); i++ {
		p := (g.active + i) % g.playerCount()
		attacked := slices.ContainsFunc(g.combat.attacks, func(a Attack) bool { return a.Defender == p })
		if attacked && !g.players[p].lost && slices.ContainsFunc(g.permanentsControlledBy(p), g.canBlock) {
			players = append(players, p)
		}
	}
	return players
}

// canBlockAttacker reports whether the restrictions on blocking let the creature block the attacker (509.1b):
// a creature with flying can be blocked only by creatures with flying or reach (702.9b, 702.17b).
func (g *Game) canBlockAttacker(blocker, attacker ObjectID) bool {
	return !g.characteristics(attacker).keywords.Has(KeywordFlying) || g.characteristics(blocker).keywords.Has(KeywordFlying) || g.characteristics(blocker).keywords.Has(KeywordReach)
}

// canBlock reports whether the permanent is a creature able to block: an untapped one (509.1a).
func (g *Game) canBlock(id ObjectID) bool { return g.isCreature(id) && !g.objects[id].tapped }

// dealCombatDamage has each attacking and blocking creature assign its combat damage (510.1), then deals it all at once (510.2).
func (g *Game) dealCombatDamage() {
	var dealt []damage
	for _, a := range g.combat.attacks { // 506.4: an attacker that left the battlefield is no longer listed (removeFromCombat)
		if !slices.ContainsFunc(g.combat.blocks, func(b Block) bool { return b.Attacker == a.Attacker }) {
			dealt = append(dealt, damage{source: a.Attacker, amount: g.characteristics(a.Attacker).power, player: a.Defender, combat: true}) // 510.1b
			continue
		}
		dealt = append(dealt, g.assignToBlockers(a)...)
	}
	for _, b := range g.combat.blocks {
		if g.permanent(b.Blocker) == nil {
			continue // 506.4, 510.1d: a blocker that left the battlefield assigns no damage
		}
		dealt = append(dealt, damage{source: b.Blocker, amount: g.characteristics(b.Blocker).power, permanent: b.Attacker, combat: true}) // 510.1d: it blocks exactly one creature
	}
	g.dealDamage(dealt)
}

// assignToBlockers divides the combat damage of the blocked attack among the creatures still blocking it, as the attacking player chooses (510.1c).
func (g *Game) assignToBlockers(a Attack) []damage {
	var blockers []ObjectID
	for _, b := range g.combat.blocks {
		if b.Attacker == a.Attacker && g.permanent(b.Blocker) != nil {
			blockers = append(blockers, b.Blocker)
		}
	}
	if len(blockers) == 0 {
		return nil // 510.1c: no damage at all if no creature is blocking it anymore
	}
	assigned := g.chooser.CombatDamage(g, a.Attacker, blockers, g.characteristics(a.Attacker).power)
	dealt := make([]damage, 0, len(blockers))
	for i, id := range blockers {
		dealt = append(dealt, damage{source: a.Attacker, amount: assigned[i], permanent: id, combat: true})
	}
	return dealt
}
