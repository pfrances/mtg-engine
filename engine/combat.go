package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/model"
)

// ErrCantDeclareNow is returned when a player declares attackers or blockers while the game doesn't wait on them to (508.1, 509.1).
var ErrCantDeclareNow = errors.New("player can't declare now")

// ErrCantAttack is returned when a declaration of attackers names a permanent that can't attack: one that isn't an untapped creature, or that's declared twice (508.1a).
var ErrCantAttack = errors.New("permanent can't attack")

// ErrNotDefending is returned when an attacker is declared attacking a player who isn't a defending player: the attacking player, or a player who has left the game (802.2, 800.4a).
var ErrNotDefending = errors.New("not a defending player")

// ErrCantBlock is returned when a declaration of blockers names a permanent that can't block: one that isn't an untapped creature, or that's declared twice,
// or when it blocks a creature that isn't attacking the declaring player (509.1a, 802.4a) or that a restriction keeps it from blocking, such as flying (509.1b),
// or alone when the creature has menace (702.111b).
var ErrCantBlock = errors.New("permanent can't block that")

// DamageStep tells the combat damage steps apart: when an attacking or blocking creature has first strike or double strike as the combat damage step begins,
// a first one is for those creatures only, and a regular one for the others follows (510.4); otherwise the only one is regular.
type DamageStep int

const (
	DamageStepNone        DamageStep = iota // not in a combat damage step
	DamageStepFirstStrike                   // the first of two, for creatures with first strike or double strike (702.7b, 702.4b)
	DamageStepRegular                       // the only one, or the second of two
)

func (d DamageStep) String() string {
	switch d {
	case DamageStepNone:
		return "None"
	case DamageStepFirstStrike:
		return "FirstStrike"
	case DamageStepRegular:
		return "Regular"
	default:
		return fmt.Sprintf("DamageStep(%d)", int(d))
	}
}

// DamageStep reports which combat damage step the game is in (510.4), or DamageStepNone outside a combat damage step.
func (g *Game) DamageStep() DamageStep {
	if g.step != StepCombatDamage {
		return DamageStepNone
	}
	return g.combat.damageStep
}

// combat is the state of the combat phase (506): the declarations the game waits on and the creatures in combat.
// It's cleared as the end of combat step ends (511.3).
type combat struct {
	// declaring lists the players the game waits on to declare attackers or blockers, the next one first (508.1, 509.1, 802.4).
	// No player has priority while it isn't empty.
	declaring []PlayerID
	attacks   []Attack // the attacking creatures, in the order they were declared
	blocks    []Block  // the blocking creatures, in the order they were declared
	// damageStep is the combat damage step under way, or the last one begun in this combat (510.4).
	damageStep DamageStep
	// struckFirst lists the creatures that assigned combat damage in the first of two combat damage steps (510.4), so that the regular one tells them apart
	// from creatures that gain or lose first strike between the two steps: one that gains it after the first still assigns combat damage in the regular one,
	// and one that loses it after assigning combat damage in the first doesn't, unless it has double strike (702.7c).
	// TODO(#38): test it once an ability can grant or remove first strike.
	struckFirst []ObjectID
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
		if !g.hasKeyword(a.Attacker, KeywordVigilance) { // 702.20b
			g.setTapped(a.Attacker, true) // 508.1f
		}
	}
	g.combat.attacks = slices.Clone(attacks)
	g.combat.declaring = nil
	if len(attacks) > 0 {
		g.record(model.AttackersDeclared{Player: p, Attack: attackedPlayers(attacks)}) // 508.1m
	}
	g.givePriority(g.active) // 508.2
	return nil
}

// attackedPlayers returns the players attacked, each once, in the order they are first attacked.
func attackedPlayers(attacks []Attack) []PlayerID {
	var players []PlayerID
	for _, a := range attacks {
		if !slices.Contains(players, a.Defender) {
			players = append(players, a.Defender)
		}
	}
	return players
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

// canAttack reports whether the active player's permanent is a creature able to attack: untapped (508.1a), and not summoning sick (302.6, 702.10b).
func (g *Game) canAttack(id ObjectID) bool {
	return g.isCreature(id) && !g.objects[id].tapped && !g.isSummoningSick(id)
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
	for _, b := range blocks {
		n := 0
		for _, o := range blocks {
			if o.Attacker == b.Attacker {
				n++
			}
		}
		if n < g.minBlockers(b.Attacker) {
			return fmt.Errorf("blocking %s with too few creatures: %w", g.Name(b.Attacker), ErrCantBlock) // 702.111b
		}
	}
	return nil
}

// blockingPlayers returns the players attacked this combat who can block one of the creatures attacking them, so have a declaration of blockers to choose,
// in APNAP order (101.4, 802.4).
func (g *Game) blockingPlayers() []PlayerID {
	var players []PlayerID
	for i := PlayerID(1); i < g.playerCount(); i++ {
		p := (g.active + i) % g.playerCount()
		if !g.players[p].lost && g.canDeclareBlockers(p) {
			players = append(players, p)
		}
	}
	return players
}

// canDeclareBlockers reports whether player p controls enough creatures able to block a creature attacking them to block it legally (509.1a, 509.1b, 702.111b).
func (g *Game) canDeclareBlockers(p PlayerID) bool {
	for _, a := range g.combat.attacks {
		if a.Defender != p {
			continue
		}
		n := 0
		for _, id := range g.permanentsControlledBy(p) {
			if g.canBlock(id) && g.canBlockAttacker(id, a.Attacker) {
				n++
			}
		}
		if n >= g.minBlockers(a.Attacker) {
			return true
		}
	}
	return false
}

// minBlockers returns the fewest creatures that can block the attacker: two for a creature with menace (702.111b), one otherwise.
func (g *Game) minBlockers(attacker ObjectID) int {
	if g.hasKeyword(attacker, KeywordMenace) {
		return 2
	}
	return 1
}

// canBlockAttacker reports whether the restrictions on blocking let the creature block the attacker (509.1b):
// a creature that can't be blocked can't be, and a creature with flying can be blocked only by creatures with flying or reach (702.9b, 702.17b).
func (g *Game) canBlockAttacker(blocker, attacker ObjectID) bool {
	if g.characteristics(attacker).restrictions.Has(RestrictionCantBeBlocked) {
		return false
	}
	return !g.hasKeyword(attacker, KeywordFlying) || g.hasKeyword(blocker, KeywordFlying) || g.hasKeyword(blocker, KeywordReach)
}

// canBlock reports whether the permanent is a creature able to block: an untapped one (509.1a) without a static ability saying it can't block (509.1b).
func (g *Game) canBlock(id ObjectID) bool {
	return g.isCreature(id) && !g.objects[id].tapped && !g.characteristics(id).restrictions.Has(RestrictionCantBlock)
}

// beginDamageStep sets which combat damage step begins (510.4): the regular one after a first one, a first one if an attacking or blocking creature
// has first strike or double strike, and the regular one otherwise.
func (g *Game) beginDamageStep() {
	c := &g.combat
	switch {
	case c.damageStep == DamageStepFirstStrike:
		c.damageStep = DamageStepRegular
	case slices.ContainsFunc(g.creaturesInCombat(), g.strikesFirst):
		c.damageStep = DamageStepFirstStrike
	default:
		c.damageStep = DamageStepRegular
	}
}

// dealCombatDamage has each attacking and blocking creature that assigns combat damage in this combat damage step assign it (510.1), then deals it all at once (510.2).
// Only those with first strike or double strike do in a first combat damage step; those that didn't, along with those with double strike, do in the regular one
// (510.4, 702.7b, 702.4b).
func (g *Game) dealCombatDamage() {
	var dealt []damage
	for _, a := range g.combat.attacks { // 506.4: an attacker that left the battlefield is no longer listed (removeFromCombat)
		if !g.assignsCombatDamage(a.Attacker) {
			continue
		}
		if !slices.ContainsFunc(g.combat.blocks, func(b Block) bool { return b.Attacker == a.Attacker }) {
			dealt = append(dealt, damage{source: a.Attacker, amount: g.characteristics(a.Attacker).power, player: a.Defender, combat: true}) // 510.1b
			continue
		}
		dealt = append(dealt, g.assignToBlockers(a)...)
	}
	for _, b := range g.combat.blocks {
		if g.permanent(b.Blocker) == nil || !g.assignsCombatDamage(b.Blocker) {
			continue // 506.4, 510.1d: a blocker that left the battlefield assigns no damage
		}
		dealt = append(dealt, damage{source: b.Blocker, amount: g.characteristics(b.Blocker).power, permanent: b.Attacker, combat: true}) // 510.1d: it blocks exactly one creature
	}
	if g.combat.damageStep == DamageStepFirstStrike {
		g.combat.struckFirst = slices.DeleteFunc(g.creaturesInCombat(), func(id ObjectID) bool { return !g.assignsCombatDamage(id) })
	}
	g.dealDamage(dealt)
}

// assignsCombatDamage reports whether the creature in combat assigns combat damage in the current combat damage step (510.4):
// in a first one, only creatures with first strike or double strike do; in the regular one, those that didn't in a first one, and those with double strike.
func (g *Game) assignsCombatDamage(id ObjectID) bool {
	switch g.combat.damageStep {
	case DamageStepFirstStrike:
		return g.strikesFirst(id) // 702.7b, 702.4b
	case DamageStepRegular:
		return !slices.Contains(g.combat.struckFirst, id) || g.hasKeyword(id, KeywordDoubleStrike) // 702.4b
	case DamageStepNone: // no creature assigns combat damage outside a combat damage step
		return false
	}
	return false
}

// strikesFirst reports whether the creature has first strike or double strike, so assigns combat damage in the first of two combat damage steps (510.4).
func (g *Game) strikesFirst(id ObjectID) bool {
	return g.hasKeyword(id, KeywordFirstStrike) || g.hasKeyword(id, KeywordDoubleStrike)
}

// creaturesInCombat returns the attacking creatures, then the blocking creatures still on the battlefield, in the order they were declared (506.4).
func (g *Game) creaturesInCombat() []ObjectID {
	var ids []ObjectID
	for _, a := range g.combat.attacks {
		ids = append(ids, a.Attacker)
	}
	for _, b := range g.combat.blocks {
		if g.permanent(b.Blocker) != nil {
			ids = append(ids, b.Blocker)
		}
	}
	return ids
}

// chooseCombatDamage returns how the attacker divides its combat damage of the amount among the blockers and the player it attacks, as [Chooser.CombatDamage] chooses (510.1c).
// It takes DefaultChooser's assignment instead if the chooser doesn't return an amount for each blocker, and assigns none to the player for an attacker without trample (702.19b).
// TODO(#9): check the rest of the assignment: the total, and lethal damage to each blocker before any to the next or to the player.
func (g *Game) chooseCombatDamage(attacker ObjectID, blockers []ObjectID, amount int) (toBlockers []int, toPlayer int) {
	toBlockers, toPlayer = g.chooser.CombatDamage(g, attacker, slices.Clone(blockers), amount)
	if len(toBlockers) != len(blockers) {
		toBlockers, toPlayer = DefaultChooser{}.CombatDamage(g, attacker, blockers, amount)
	}
	if !g.hasKeyword(attacker, KeywordTrample) {
		toPlayer = 0
	}
	return toBlockers, toPlayer
}

// assignToBlockers divides the combat damage of the blocked attack among the creatures still blocking it, as the attacking player chooses (510.1c),
// and, for an attacker with trample, the player it attacks (702.19b), who is assigned all of it once no creature is blocking it anymore (702.19e).
func (g *Game) assignToBlockers(a Attack) []damage {
	var blockers []ObjectID
	for _, b := range g.combat.blocks {
		if b.Attacker == a.Attacker && g.permanent(b.Blocker) != nil {
			blockers = append(blockers, b.Blocker)
		}
	}
	power := g.characteristics(a.Attacker).power
	switch {
	case len(blockers) == 0 && g.hasKeyword(a.Attacker, KeywordTrample):
		return []damage{{source: a.Attacker, amount: power, player: a.Defender, combat: true}} // 702.19e
	case len(blockers) == 0:
		return nil // 510.1c: no damage at all if no creature is blocking it anymore
	}
	assigned, toPlayer := g.chooseCombatDamage(a.Attacker, blockers, power)
	dealt := make([]damage, 0, len(blockers)+1)
	for i, id := range blockers {
		dealt = append(dealt, damage{source: a.Attacker, amount: assigned[i], permanent: id, combat: true})
	}
	return append(dealt, damage{source: a.Attacker, amount: toPlayer, player: a.Defender, combat: true}) // 702.19b
}
