package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// ErrCantDeclareNow is returned when a player declares attackers or blockers while the game doesn't wait on them to (508.1, 509.1).
var ErrCantDeclareNow = errors.New("player can't declare now")

// ErrCantAttack is returned when a declaration of attackers names a permanent that can't attack: one that isn't an untapped creature, or that's declared twice (508.1a).
var ErrCantAttack = errors.New("permanent can't attack")

// ErrNotDefending is returned when an attacker is declared attacking a player who isn't a defending player: the attacking player, or a player who has left the game (802.2, 800.4a).
var ErrNotDefending = errors.New("not a defending player")

// ErrCantBlock is returned when a declaration of blockers names a permanent that can't block: one that isn't an untapped creature, or that's declared twice,
// or when it blocks a creature that isn't attacking the declaring player (509.1a, 802.4a) or that a restriction in force keeps it from blocking (509.1b), such as flying (702.9b),
// or too few creatures block an attacker with a minimum, such as menace (702.111b).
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
	if g.turn.Step() != StepCombatDamage {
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
	// removedBlockers lists the blocking creatures removed from combat while they stayed on the battlefield (506.4): those that changed controllers or stopped being a creature.
	removedBlockers []ObjectID
	// removedAttacked lists the attacked planeswalkers removed from combat while they stayed on the battlefield (506.4): those that changed controllers or stopped being a planeswalker.
	// One isn't attacked again if it returns to its first controller (506.4c).
	removedAttacked []ObjectID
	// damageStep is the combat damage step under way, or the last one begun in this combat (510.4).
	damageStep DamageStep
	// struckFirst lists the creatures that assigned combat damage in the first of two combat damage steps (510.4), so that the regular one tells them apart
	// from creatures that gain or lose first strike between the two steps: one that gains it after the first still assigns combat damage in the regular one,
	// and one that loses it after assigning combat damage in the first doesn't, unless it has double strike (702.7c).
	struckFirst []ObjectID
}

// awaitsDeclaration reports whether the game waits on a player to declare attackers or blockers (508.1, 509.1).
func (c *combat) awaitsDeclaration() bool { return len(c.declaring) > 0 }

// hasAttackers reports whether a creature was declared as an attacker this combat (508.8).
func (c *combat) hasAttackers() bool { return len(c.attacks) > 0 }

// inFirstDamageStep reports whether the combat damage step under way, or the last one, is the first of two (510.4).
func (c *combat) inFirstDamageStep() bool { return c.damageStep == DamageStepFirstStrike }

// end removes everything from combat, as the end of combat step ends (511.3).
func (c *combat) end() { *c = combat{} }

// removeFromCombat removes a permanent that left the battlefield, phased out or changed controllers from combat (506.4), as the blocking creature and the attacked planeswalker it is.
// An attacker that left can't be blocked anymore, and the creatures that blocked it deal no combat damage (510.1d), so its blocks go too.
// A blocker that left keeps its block listed, since the attacker it blocked remains blocked (509.1h); dealCombatDamage skips it,
// and so it does a blocker that is still on the battlefield but was removed ([combat.removedBlockers]).
func (c *combat) removeFromCombat(id ObjectID) {
	c.removeBlocker(id)
	c.removeAttacked(id)
	c.attacks = slices.DeleteFunc(c.attacks, func(a Attack) bool { return a.Attacker == id })
	c.blocks = slices.DeleteFunc(c.blocks, func(b Block) bool { return b.Attacker == id })
}

// removeBlocker removes the permanent from combat as a blocking creature, if it is one (506.4).
func (c *combat) removeBlocker(id ObjectID) {
	if !slices.Contains(c.removedBlockers, id) && slices.ContainsFunc(c.blocks, func(b Block) bool { return b.Blocker == id }) {
		c.removedBlockers = append(c.removedBlockers, id)
	}
}

// removeAttacked removes the permanent from combat as an attacked planeswalker, if it is one (506.4).
func (c *combat) removeAttacked(id ObjectID) {
	if !slices.Contains(c.removedAttacked, id) && slices.ContainsFunc(c.attacks, func(a Attack) bool { return a.Planeswalker == id }) {
		c.removedAttacked = append(c.removedAttacked, id)
	}
}

// removeWhatStoppedBeing removes from combat the attacking and blocking creatures that stopped being creatures, and the attacked planeswalkers that stopped being planeswalkers (506.4).
// A permanent that is both a blocking creature and an attacked planeswalker is removed only as the one it stopped being, and it stays the other (506.4d).
func (g *Game) removeWhatStoppedBeing() {
	for _, a := range slices.Clone(g.combat.attacks) {
		if !g.isCreature(a.Attacker) {
			g.combat.removeFromCombat(a.Attacker)
		}
		if a.Planeswalker != 0 && g.objects.permanent(a.Planeswalker) != nil && !g.characteristics(a.Planeswalker).types.Has(CardTypePlaneswalker) {
			g.combat.removeAttacked(a.Planeswalker)
		}
	}
	for _, b := range slices.Clone(g.combat.blocks) {
		if g.blocking(b) && !g.isCreature(b.Blocker) {
			g.combat.removeBlocker(b.Blocker)
		}
	}
}

// Attack is a creature declared as an attacker, with the player or planeswalker it attacks (508.1b).
// In Commander, the active player may attack any opponent, so every opponent is a defending player (802.1, 802.2).
type Attack struct {
	Attacker ObjectID
	// Defender is the defending player (508.5): the player it attacks, or the controller of the planeswalker it attacks.
	Defender PlayerID
	// Planeswalker is the planeswalker it attacks, one Defender controls; 0 if it attacks the player (506.3). No object has ID 0.
	Planeswalker ObjectID
}

// DeclareAttackers has the active player declare which creatures attack and which player each attacks, as the declare attackers step begins (508.1).
// An empty declaration attacks with nothing. The active player then receives priority (508.2).
func (g *Game) DeclareAttackers(p PlayerID, attacks []Attack) error {
	attacks = slices.Clone(attacks)
	return g.act(func(g *Game) error { return g.declareAttackers(p, attacks) })
}

func (g *Game) declareAttackers(p PlayerID, attacks []Attack) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("declaring attackers: %w", err)
	}
	if q, ok := g.DeclaringPlayer(); !ok || q != p || g.turn.Step() != StepDeclareAttackers {
		return fmt.Errorf("declaring attackers: %w", ErrCantDeclareNow)
	}
	if err := g.checkAttacks(p, attacks); err != nil {
		return fmt.Errorf("declaring attackers: %w", err) // 508.1: the illegal declaration is undone
	}
	g.beginSimultaneous() // the attackers are tapped and declared as one, so that what triggers on it sees them tapped
	for _, a := range attacks {
		if !g.hasKeyword(a.Attacker, KeywordVigilance) { // 702.20b
			g.setTapped(a.Attacker, true) // 508.1f
		}
	}
	g.combat.attacks = slices.Clone(attacks)
	g.combat.declaring = nil
	for _, a := range attacks {
		g.record(model.AttackerDeclared{Attacker: a.Attacker, Player: p, Attacked: a.recipient(), Defending: a.Defender}) // 508.1m
	}
	g.endSimultaneous()
	g.turn.GivePriority((*turnPort)(g), g.turn.Active()) // 508.2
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
		if a.Defender == p || !g.players.InGame(a.Defender) {
			return fmt.Errorf("attacking player %d with %s: %w", a.Defender, g.Name(a.Attacker), ErrNotDefending) // 802.2, 800.4a
		}
		if a.Planeswalker != 0 && !g.isPlaneswalkerOf(a.Defender, a.Planeswalker) {
			return fmt.Errorf("attacking %d with %s: %w", a.Planeswalker, g.Name(a.Attacker), ErrNotDefending) // 506.3, 508.1b
		}
	}
	return nil
}

// recipient returns what the attack is on: the planeswalker if it attacks one, the player otherwise (508.1b).
func (a Attack) recipient() model.Recipient {
	if a.Planeswalker != 0 {
		return model.RecipientObject(a.Planeswalker)
	}
	return model.RecipientPlayer(a.Defender)
}

// isPlaneswalkerOf reports whether the object is a planeswalker on the battlefield that player p controls.
func (g *Game) isPlaneswalkerOf(p PlayerID, id ObjectID) bool {
	return g.permanentControlledBy(p, id) != nil && g.characteristics(id).types.Has(CardTypePlaneswalker)
}

// attacked returns what the attack is on, as an option to assign combat damage to (510.1b, 702.19b): the player, or the planeswalker while it is still on the battlefield under its controller's
// control, still a planeswalker. ok is false for an attack whose planeswalker has left combat: the creature keeps attacking but it isn't attacking anything (506.4, 506.4c).
func (g *Game) attacked(a Attack) (to Option, ok bool) {
	switch {
	case a.Planeswalker == 0:
		return Option{Kind: OptionKindPlayer, Player: a.Defender}, true
	case g.isPlaneswalkerOf(a.Defender, a.Planeswalker) && !slices.Contains(g.combat.removedAttacked, a.Planeswalker):
		return Option{Kind: OptionKindObject, Object: a.Planeswalker}, true
	}
	return Option{}, false
}

// damageTo returns the combat damage the source would deal the option, a player or a permanent.
func damageTo(source ObjectID, amount int, to Option) model.ProposedDamage {
	return model.ProposedDamage{Source: source, Amount: amount, To: choosing.RecipientOf(to), Combat: true}
}

// CanAttack reports whether the active player can declare the permanent as an attacker: a creature they control that [Game.DeclareAttackers] accepts,
// untapped (508.1a) and not summoning sick (302.6, 702.10b). A creature they gained control of this turn is summoning sick unless it has haste.
func (g *Game) CanAttack(id ObjectID) bool {
	return g.permanentControlledBy(g.turn.Active(), id) != nil && g.canAttack(id)
}

// canAttack reports whether the active player's permanent is a creature able to attack: untapped (508.1a), and not summoning sick (302.6, 702.10b).
func (g *Game) canAttack(id ObjectID) bool {
	return g.isCreature(id) && !g.objects.byID[id].tapped && !g.isSummoningSick(id)
}

// canDeclareAttackers reports whether the active player controls a creature able to attack, so has a declaration of attackers to choose.
func (g *Game) canDeclareAttackers() bool {
	return g.players.InGame(g.turn.Active()) && slices.ContainsFunc(g.permanentsControlledBy(g.turn.Active()), g.canAttack)
}

// beginAttackDeclaration has the game wait on the active player to declare attackers, if they have any to declare (508.1).
func (g *Game) beginAttackDeclaration() {
	if g.canDeclareAttackers() {
		g.combat.declaring = []PlayerID{g.turn.Active()}
	}
}

// Block is a creature declared as a blocker, with the attacking creature it blocks (509.1a).
type Block struct {
	Blocker  ObjectID
	Attacker ObjectID
}

// BlockOptions returns the blocks player p may declare while the game waits on them to declare blockers (509.1), none at another time: each an untapped creature they control
// on a creature attacking them or a planeswalker they control that the rules in force let it block (509.1a-b), in the order of the attacks, then of the permanents as they entered the battlefield.
// Each is legal alone; a declaration of several must still block with each creature once and give each attacker as many blockers as it needs (509.1a, 702.111b).
func (g *Game) BlockOptions(p PlayerID) []Block {
	if !g.waitsOnBlockers(p) {
		return nil
	}
	in := g.combatRulesInForce()
	var blocks []Block
	for _, a := range g.combat.attacks {
		for _, id := range g.permanentsControlledBy(p) {
			if b := (Block{Blocker: id, Attacker: a.Attacker}); g.blockError(&in, p, b) == nil {
				blocks = append(blocks, b)
			}
		}
	}
	return blocks
}

// DeclareBlockers has a defending player declare which creatures block and which attacker each blocks, as the declare blockers step begins (509.1).
// Each attacked player declares in turn, in APNAP order (802.4); see [Game.DeclaringPlayer]. An empty declaration blocks with nothing.
// Once the last of them has declared, the active player receives priority (509.2).
func (g *Game) DeclareBlockers(p PlayerID, blocks []Block) error {
	blocks = slices.Clone(blocks)
	return g.act(func(g *Game) error { return g.declareBlockers(p, blocks) })
}

func (g *Game) declareBlockers(p PlayerID, blocks []Block) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("declaring blockers: %w", err)
	}
	if !g.waitsOnBlockers(p) {
		return fmt.Errorf("declaring blockers: %w", ErrCantDeclareNow)
	}
	if err := g.checkBlocks(p, blocks); err != nil {
		return fmt.Errorf("declaring blockers: %w", err) // 509.1: the illegal declaration is undone
	}
	g.combat.blocks = append(g.combat.blocks, blocks...)
	g.combat.declaring = g.combat.declaring[1:]
	if len(g.combat.declaring) == 0 {
		g.turn.GivePriority((*turnPort)(g), g.turn.Active()) // 509.2
	}
	return nil
}

// waitsOnBlockers reports whether the game waits on player p to declare blockers (509.1).
func (g *Game) waitsOnBlockers(p PlayerID) bool {
	q, ok := g.DeclaringPlayer()
	return ok && q == p && g.turn.Step() == StepDeclareBlockers
}

// checkBlocks returns why the declaration of blocks by player p is illegal, if it is.
func (g *Game) checkBlocks(p PlayerID, blocks []Block) error {
	in := g.combatRulesInForce()
	for i, b := range blocks {
		if err := g.blockError(&in, p, b); err != nil {
			return err
		}
		if slices.ContainsFunc(blocks[:i], func(o Block) bool { return o.Blocker == b.Blocker }) {
			return fmt.Errorf("blocking twice with %s: %w", g.Name(b.Blocker), ErrCantBlock) // 509.1a: one creature for it to block
		}
	}
	for i, b := range blocks {
		if slices.ContainsFunc(blocks[:i], func(o Block) bool { return o.Attacker == b.Attacker }) {
			continue // counted with the first creature that blocks it
		}
		n := 0
		for _, o := range blocks {
			if o.Attacker == b.Attacker {
				n++
			}
		}
		if n < in.minimumBlockers(g.objectOf(b.Attacker)) {
			return fmt.Errorf("blocking %s with too few creatures: %w", g.Name(b.Attacker), ErrCantBlock) // 509.1b, 702.111b
		}
	}
	return nil
}

// blockError returns why player p may not have the creature of the block block the attacking creature of it, whatever else they block with, if they may not:
// the blocker is an untapped creature they control (506.3, 509.1a), the attacker attacks them (802.4a), and the rules in force let the one block the other (509.1b).
func (g *Game) blockError(in *combatRules, p PlayerID, b Block) error {
	if g.permanentControlledBy(p, b.Blocker) == nil {
		return fmt.Errorf("blocking with %d: %w", b.Blocker, ErrNoSuchPermanent)
	}
	if !g.isUntappedCreature(b.Blocker) {
		return fmt.Errorf("blocking with %s: %w", g.Name(b.Blocker), ErrCantBlock) // 506.3, 509.1a
	}
	if !slices.ContainsFunc(g.combat.attacks, func(a Attack) bool { return a.Attacker == b.Attacker && a.Defender == p }) {
		return fmt.Errorf("blocking %d with %s: %w", b.Attacker, g.Name(b.Blocker), ErrCantBlock) // 802.4a
	}
	if !in.mayBlock(g.objectOf(b.Blocker), g.objectOf(b.Attacker)) {
		return fmt.Errorf("blocking %s with %s: %w", g.Name(b.Attacker), g.Name(b.Blocker), ErrCantBlock) // 509.1b
	}
	return nil
}

// beginBlockDeclaration has the game wait on each player who has blockers to declare, one after the other (509.1, 802.4).
func (g *Game) beginBlockDeclaration() { g.combat.declaring = g.blockingPlayers() }

// blockingPlayers returns the players attacked this combat who can block one of the creatures attacking them, so have a declaration of blockers to choose,
// in APNAP order (101.4, 802.4). The rules of combat in force are collected once for all of them.
func (g *Game) blockingPlayers() []PlayerID {
	var players []PlayerID
	in := g.combatRulesInForce()
	for i := PlayerID(1); i < g.players.Count(); i++ {
		p := (g.turn.Active() + i) % g.players.Count()
		if g.players.InGame(p) && g.canDeclareBlockers(&in, p) {
			players = append(players, p)
		}
	}
	return players
}

// canDeclareBlockers reports whether player p controls enough creatures able to block a creature attacking them to block it legally (509.1a, 509.1b).
// Each attacking creature and each creature that could block is read once.
func (g *Game) canDeclareBlockers(in *combatRules, p PlayerID) bool {
	permanents := g.permanentsControlledBy(p)
	blockers := make([]model.Object, 0, len(permanents))
	for _, id := range permanents {
		if g.isUntappedCreature(id) {
			blockers = append(blockers, g.objectOf(id))
		}
	}
	for _, a := range g.combat.attacks {
		if a.Defender != p {
			continue
		}
		attacker := g.objectOf(a.Attacker)
		n := 0
		for _, blocker := range blockers {
			if in.mayBlock(blocker, attacker) {
				n++
			}
		}
		if n >= in.minimumBlockers(attacker) {
			return true
		}
	}
	return false
}

// isUntappedCreature reports whether the permanent is a creature that is untapped, as the creatures of the defending player that block are (509.1a).
func (g *Game) isUntappedCreature(id ObjectID) bool {
	return g.isCreature(id) && !g.objects.byID[id].tapped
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
	var dealt []model.ProposedDamage
	for _, a := range g.combat.attacks { // 506.4: an attacker that left the battlefield is no longer listed (removeFromCombat)
		if !g.assignsCombatDamage(a.Attacker) {
			continue
		}
		if !slices.ContainsFunc(g.combat.blocks, func(b Block) bool { return b.Attacker == a.Attacker }) {
			if to, ok := g.attacked(a); ok {
				dealt = append(dealt, damageTo(a.Attacker, g.characteristics(a.Attacker).power, to)) // 510.1b: no damage if it isn't attacking anything
			}
			continue
		}
		dealt = append(dealt, g.assignToBlockers(a)...)
	}
	for _, b := range g.combat.blocks {
		if !g.blocking(b) || !g.assignsCombatDamage(b.Blocker) {
			continue // 506.4, 510.1d: a blocker that left the battlefield assigns no damage
		}
		dealt = append(dealt, model.ProposedDamage{Source: b.Blocker, Amount: g.characteristics(b.Blocker).power, To: model.RecipientObject(b.Attacker), Combat: true}) // 510.1d: it blocks exactly one creature
	}
	if g.combat.damageStep == DamageStepFirstStrike {
		g.combat.struckFirst = slices.DeleteFunc(g.creaturesInCombat(), func(id ObjectID) bool { return !g.assignsCombatDamage(id) })
	}
	g.dealDamage(dealt)
}

// blocking reports whether the block's creature is still a blocker in combat: on the battlefield and not removed from it (506.4).
func (g *Game) blocking(b Block) bool {
	return g.objects.permanent(b.Blocker) != nil && !slices.Contains(g.combat.removedBlockers, b.Blocker)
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
		if g.blocking(b) {
			ids = append(ids, b.Blocker)
		}
	}
	return ids
}

// assignToBlockers divides the combat damage of the blocked attack among the creatures still blocking it, as the attacking player chooses (510.1c),
// and, for an attacker with trample, the player it attacks, once each blocker is assigned lethal damage (702.19b, [Game.legalDivision]);
// the player is assigned all of it once no creature is blocking it anymore (702.19e).
func (g *Game) assignToBlockers(a Attack) []model.ProposedDamage {
	var blockers []ObjectID
	for _, b := range g.combat.blocks {
		if b.Attacker == a.Attacker && g.blocking(b) {
			blockers = append(blockers, b.Blocker)
		}
	}
	power := g.characteristics(a.Attacker).power
	switch {
	case len(blockers) == 0 && g.hasKeyword(a.Attacker, KeywordTrample):
		if to, ok := g.attacked(a); ok {
			return []model.ProposedDamage{damageTo(a.Attacker, power, to)} // 702.19e
		}
		return nil
	case len(blockers) == 0:
		return nil // 510.1c: no damage at all if no creature is blocking it anymore
	}
	c := Choice{
		Player: g.controller(a.Attacker), Object: a.Attacker, Purpose: model.Purpose{Action: model.ActionAssignDamage},
		Options: choosing.ObjectOptions(blockers), Least: max(power, 0), Most: max(power, 0), MoreThanOnce: true,
	}
	if to, ok := g.attacked(a); ok && g.hasKeyword(a.Attacker, KeywordTrample) {
		c.Options = append(c.Options, to) // 702.19b
	}
	dealt := make([]model.ProposedDamage, len(c.Options))
	for i, o := range c.Options {
		dealt[i] = damageTo(a.Attacker, 0, o)
	}
	for _, i := range g.chosen(c) {
		dealt[i].Amount++
	}
	return dealt
}

// lethalDamage returns the damage that is lethal to the creature for a source assigning combat damage to it: what its toughness leaves after the damage marked on it (120.6),
// and 1 from a source with deathtouch if any is left (702.2c, 702.19c). The damage other creatures assign to it in the same combat damage step counts too (702.19b),
// but a blocker blocks one creature (509.1a), so none does. Abilities that would change the damage dealt aren't taken into account (702.19b).
func (g *Game) lethalDamage(source, id ObjectID) int {
	lethal := max(g.characteristics(id).toughness-g.objects.byID[id].damage, 0)
	if lethal > 0 && g.hasKeyword(source, KeywordDeathtouch) {
		return 1
	}
	return lethal
}

// legalDivision reports whether the options of the indexes, the damage an attacker assigns (510.1c), are a division the rules allow:
// damage is assigned to the player or planeswalker it attacks, for an attacker with trample, only if each blocker is assigned lethal damage (702.19b).
func (g *Game) legalDivision(c *Choice, chosen []int) bool {
	i := slices.IndexFunc(g.combat.attacks, func(a Attack) bool { return a.Attacker == c.Object })
	if i < 0 {
		return true
	}
	to, ok := g.attacked(g.combat.attacks[i])
	player := slices.Index(c.Options, to)
	if !ok || player < 0 || !slices.Contains(chosen, player) {
		return true
	}
	assigned := make([]int, len(c.Options))
	for _, i := range chosen {
		assigned[i]++
	}
	for i, o := range c.Options {
		if i != player && assigned[i] < g.lethalDamage(c.Object, o.Object) {
			return false
		}
	}
	return true
}
