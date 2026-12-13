package engine

import (
	"fmt"
	"slices"

	"mtg-engine/engine/internal/rules"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// Combat is the combat phase (506-511): it keeps the declarations the game waits on and the creatures in combat, checks what is declared and assigns combat damage.
// It asks the game for each thing that is another's, through the interfaces below.

// combatCharacteristics is what combat asks of the objects' characteristics (613).
type combatCharacteristics interface {
	// Object returns the object as a card sees it, which the rules in force match.
	Object(id ObjectID) model.Object
	Types(id ObjectID) TypeSet
	IsCreature(id ObjectID) bool // 302
	HasKeyword(id ObjectID, k Keyword) bool
	Power(id ObjectID) int
	Toughness(id ObjectID) int
	Controller(id ObjectID) PlayerID
	Name(id ObjectID) string
}

// combatPermanents is what combat asks of the permanents.
type combatPermanents interface {
	ControlledBy(p PlayerID) []ObjectID // in the order they entered the battlefield
	Controls(p PlayerID, id ObjectID) bool
	OnBattlefield(id ObjectID) bool
	Tapped(id ObjectID) bool
	Damage(id ObjectID) int         // the damage marked on it (120.6)
	SummoningSick(id ObjectID) bool // 302.6, 702.10b
}

// combatBoard is the permanents and what they are, which most of what combat does reads.
type combatBoard interface {
	combatCharacteristics
	combatPermanents
}

// combatTurn is what combat asks of the turn under way.
type combatTurn interface {
	Active() PlayerID
	Step() Step
}

// combatPriority is what combat has the turn do once declarations are made (508.2, 509.2).
type combatPriority interface {
	GivePriority(p PlayerID)
}

// combatSeats is what combat asks of the players' places at the table (802.2, 802.4).
type combatSeats interface {
	Count() PlayerID
	InGame(p PlayerID) bool
}

// combatStatus is what keeps the game from waiting on a declaration: the game being over (104.1), or a choice it waits for.
type combatStatus interface {
	Over() bool
	Waiting() bool
}

// combatActing is what keeps a player from acting.
type combatActing interface {
	CheckInGame(p PlayerID) error // 102.1, 104.1, 800.4
}

// combatTapping is how attacking taps a creature (508.1f).
type combatTapping interface {
	Tap(id ObjectID)
}

// combatEvents is how combat records what happens, and what happens at once (603.2).
type combatEvents interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	BeginSimultaneous()
	EndSimultaneous()
	Record(e model.Event)
}

// combatDamaging is how combat damage is dealt, all at once (510.2).
type combatDamaging interface {
	DealDamage(dealt []model.ProposedDamage)
}

// combatChoices is how a player divides combat damage (510.1c).
type combatChoices interface {
	Chosen(c Choice) []int
}

// combatRuling is what combat asks of the rules in force (613.11).
type combatRuling interface {
	RulesEffectsInto(dst []rules.Effect) []rules.Effect
	CantBeBlockedRules(effects []rules.Effect) []rules.Rule[model.CantBeBlocked]
	CantBlockRules(effects []rules.Effect) []rules.Rule[model.CantBlock]
	MinimumBlockerRules(effects []rules.Effect) []rules.Rule[model.MinimumBlockers]
}

// combatWriter is what combat writes its state in, for the game's fingerprint.
type combatWriter interface {
	Num(n int)
	// Open and Close bracket a list.
	Open()
	Close()
}

// combatBlocking is what checking the blocks a player may declare asks.
type combatBlocking interface {
	combatBoard
	combatRuling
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

// copyInto returns a copy of the combat that shares with it no memory changed in place, made in what into holds where it is large enough.
func (c *combat) copyInto(into combat) combat {
	return combat{
		declaring:       refill(into.declaring, c.declaring),
		attacks:         refill(into.attacks, c.attacks),
		blocks:          refill(into.blocks, c.blocks),
		removedBlockers: refill(into.removedBlockers, c.removedBlockers),
		removedAttacked: refill(into.removedAttacked, c.removedAttacked),
		damageStep:      c.damageStep,
		struckFirst:     refill(into.struckFirst, c.struckFirst),
	}
}

// fingerprint writes all the combat has come to.
func (c *combat) fingerprint(w combatWriter) {
	writeList(w, c.declaring)
	w.Open()
	for _, a := range c.attacks {
		w.Num(int(a.Attacker))
		w.Num(int(a.Defender))
		w.Num(int(a.Planeswalker))
	}
	w.Close()
	w.Open()
	for _, b := range c.blocks {
		w.Num(int(b.Blocker))
		w.Num(int(b.Attacker))
	}
	w.Close()
	writeList(w, c.removedBlockers)
	writeList(w, c.removedAttacked)
	w.Num(int(c.damageStep))
	writeList(w, c.struckFirst)
}

// writeList writes the numbers, as a list.
func writeList[T ~int](w combatWriter, s []T) {
	w.Open()
	for _, n := range s {
		w.Num(int(n))
	}
	w.Close()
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

// currentDamageStep reports which combat damage step the game is in (510.4), or DamageStepNone outside a combat damage step.
func (c *combat) currentDamageStep(g combatTurn) DamageStep {
	if g.Step() != StepCombatDamage {
		return DamageStepNone
	}
	return c.damageStep
}

// declaringPlayer reports the player the game waits on to declare attackers (508.1) or blockers (509.1), depending on the step; ok is false when it waits on nobody.
func (c *combat) declaringPlayer(g combatStatus) (p PlayerID, ok bool) {
	if g.Over() || g.Waiting() || len(c.declaring) == 0 {
		return 0, false
	}
	return c.declaring[0], true
}

// removeWhatStoppedBeing removes from combat the attacking and blocking creatures that stopped being creatures, and the attacked planeswalkers that stopped being planeswalkers (506.4).
// A permanent that is both a blocking creature and an attacked planeswalker is removed only as the one it stopped being, and it stays the other (506.4d).
func (c *combat) removeWhatStoppedBeing(g combatBoard) {
	for _, a := range slices.Clone(c.attacks) {
		if !g.IsCreature(a.Attacker) {
			c.removeFromCombat(a.Attacker)
		}
		if a.Planeswalker != 0 && g.OnBattlefield(a.Planeswalker) && !g.Types(a.Planeswalker).Has(CardTypePlaneswalker) {
			c.removeAttacked(a.Planeswalker)
		}
	}
	for _, b := range slices.Clone(c.blocks) {
		if c.blocking(g, b) && !g.IsCreature(b.Blocker) {
			c.removeBlocker(b.Blocker)
		}
	}
}

// declareAttackers has the active player declare which creatures attack and which player each attacks (508.1); see [Game.DeclareAttackers].
func (c *combat) declareAttackers(g interface {
	combatBoard
	combatTurn
	combatPriority
	combatSeats
	combatStatus
	combatActing
	combatTapping
	combatEvents
}, p PlayerID, attacks []Attack) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("declaring attackers: %w", err)
	}
	if q, ok := c.declaringPlayer(g); !ok || q != p || g.Step() != StepDeclareAttackers {
		return fmt.Errorf("declaring attackers: %w", ErrCantDeclareNow)
	}
	if err := c.checkAttacks(g, p, attacks); err != nil {
		return fmt.Errorf("declaring attackers: %w", err) // 508.1: the illegal declaration is undone
	}
	g.BeginSimultaneous() // the attackers are tapped and declared as one, so that what triggers on it sees them tapped
	for _, a := range attacks {
		if !g.HasKeyword(a.Attacker, KeywordVigilance) { // 702.20b
			g.Tap(a.Attacker) // 508.1f
		}
	}
	c.attacks = slices.Clone(attacks)
	c.declaring = nil
	for _, a := range attacks {
		g.Record(model.AttackerDeclared{Attacker: a.Attacker, Player: p, Attacked: a.recipient(), Defending: a.Defender}) // 508.1m
	}
	g.EndSimultaneous()
	g.GivePriority(g.Active()) // 508.2
	return nil
}

// checkAttacks returns why the declaration of attacks by player p is illegal, if it is.
func (c *combat) checkAttacks(g interface {
	combatBoard
	combatSeats
}, p PlayerID, attacks []Attack) error {
	for i, a := range attacks {
		if !g.Controls(p, a.Attacker) {
			return fmt.Errorf("attacking with %d: %w", a.Attacker, ErrNoSuchPermanent)
		}
		if !c.canAttack(g, a.Attacker) {
			return fmt.Errorf("attacking with %s: %w", g.Name(a.Attacker), ErrCantAttack) // 506.3, 508.1a
		}
		if slices.ContainsFunc(attacks[:i], func(b Attack) bool { return b.Attacker == a.Attacker }) {
			return fmt.Errorf("attacking twice with %s: %w", g.Name(a.Attacker), ErrCantAttack)
		}
		if a.Defender == p || !g.InGame(a.Defender) {
			return fmt.Errorf("attacking player %d with %s: %w", a.Defender, g.Name(a.Attacker), ErrNotDefending) // 802.2, 800.4a
		}
		if a.Planeswalker != 0 && !c.isPlaneswalkerOf(g, a.Defender, a.Planeswalker) {
			return fmt.Errorf("attacking %d with %s: %w", a.Planeswalker, g.Name(a.Attacker), ErrNotDefending) // 506.3, 508.1b
		}
	}
	return nil
}

// isPlaneswalkerOf reports whether the object is a planeswalker on the battlefield that player p controls.
func (c *combat) isPlaneswalkerOf(g combatBoard, p PlayerID, id ObjectID) bool {
	return g.Controls(p, id) && g.Types(id).Has(CardTypePlaneswalker)
}

// attacked returns what the attack is on, as an option to assign combat damage to (510.1b, 702.19b): the player, or the planeswalker while it is still on the battlefield under its controller's
// control, still a planeswalker. ok is false for an attack whose planeswalker has left combat: the creature keeps attacking but it isn't attacking anything (506.4, 506.4c).
func (c *combat) attacked(g combatBoard, a Attack) (to Option, ok bool) {
	switch {
	case a.Planeswalker == 0:
		return Option{Kind: OptionKindPlayer, Player: a.Defender}, true
	case c.isPlaneswalkerOf(g, a.Defender, a.Planeswalker) && !slices.Contains(c.removedAttacked, a.Planeswalker):
		return Option{Kind: OptionKindObject, Object: a.Planeswalker}, true
	}
	return Option{}, false
}

// canDeclareAsAttacker reports whether the active player can declare the permanent as an attacker; see [Game.CanAttack].
func (c *combat) canDeclareAsAttacker(g interface {
	combatBoard
	combatTurn
}, id ObjectID) bool {
	return g.Controls(g.Active(), id) && c.canAttack(g, id)
}

// canAttack reports whether the active player's permanent is a creature able to attack: untapped (508.1a), and not summoning sick (302.6, 702.10b).
func (c *combat) canAttack(g combatBoard, id ObjectID) bool {
	return g.IsCreature(id) && !g.Tapped(id) && !g.SummoningSick(id)
}

// canDeclareAttackers reports whether the active player controls a creature able to attack, so has a declaration of attackers to choose.
func (c *combat) canDeclareAttackers(g interface {
	combatBoard
	combatTurn
	combatSeats
}) bool {
	return g.InGame(g.Active()) && slices.ContainsFunc(g.ControlledBy(g.Active()), func(id ObjectID) bool { return c.canAttack(g, id) })
}

// beginAttackDeclaration has the game wait on the active player to declare attackers, if they have any to declare (508.1).
func (c *combat) beginAttackDeclaration(g interface {
	combatBoard
	combatTurn
	combatSeats
}) {
	if c.canDeclareAttackers(g) {
		c.declaring = []PlayerID{g.Active()}
	}
}

// blockOptions returns the blocks player p may declare while the game waits on them to declare blockers (509.1); see [Game.BlockOptions].
func (c *combat) blockOptions(g interface {
	combatBlocking
	combatTurn
	combatStatus
}, p PlayerID) []Block {
	if !c.waitsOnBlockers(g, p) {
		return nil
	}
	in := c.rulesInForce(g)
	var blocks []Block
	for _, a := range c.attacks {
		for _, id := range g.ControlledBy(p) {
			if b := (Block{Blocker: id, Attacker: a.Attacker}); c.blockError(g, &in, p, b) == nil {
				blocks = append(blocks, b)
			}
		}
	}
	return blocks
}

// declareBlockers has a defending player declare which creatures block and which attacker each blocks (509.1); see [Game.DeclareBlockers].
func (c *combat) declareBlockers(g interface {
	combatBlocking
	combatTurn
	combatPriority
	combatStatus
	combatActing
}, p PlayerID, blocks []Block) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("declaring blockers: %w", err)
	}
	if !c.waitsOnBlockers(g, p) {
		return fmt.Errorf("declaring blockers: %w", ErrCantDeclareNow)
	}
	if err := c.checkBlocks(g, p, blocks); err != nil {
		return fmt.Errorf("declaring blockers: %w", err) // 509.1: the illegal declaration is undone
	}
	c.blocks = append(c.blocks, blocks...)
	c.declaring = c.declaring[1:]
	if len(c.declaring) == 0 {
		g.GivePriority(g.Active()) // 509.2
	}
	return nil
}

// waitsOnBlockers reports whether the game waits on player p to declare blockers (509.1).
func (c *combat) waitsOnBlockers(g interface {
	combatTurn
	combatStatus
}, p PlayerID) bool {
	q, ok := c.declaringPlayer(g)
	return ok && q == p && g.Step() == StepDeclareBlockers
}

// checkBlocks returns why the declaration of blocks by player p is illegal, if it is.
func (c *combat) checkBlocks(g combatBlocking, p PlayerID, blocks []Block) error {
	in := c.rulesInForce(g)
	for i, b := range blocks {
		if err := c.blockError(g, &in, p, b); err != nil {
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
		if n < in.minimumBlockers(g.Object(b.Attacker)) {
			return fmt.Errorf("blocking %s with too few creatures: %w", g.Name(b.Attacker), ErrCantBlock) // 509.1b, 702.111b
		}
	}
	return nil
}

// rulesInForce returns the rules of combat in force, which nothing changes while the declaration they are collected for is checked: no player receives priority in between.
func (c *combat) rulesInForce(g combatRuling) combatRules {
	// The list grows in the heap: a buffer of this method, passed through the interface, would be moved there whole, on a board with no rule in force too.
	effects := g.RulesEffectsInto(nil)
	return combatRules{
		cantBeBlocked: g.CantBeBlockedRules(effects),
		cantBlock:     g.CantBlockRules(effects),
		minimums:      g.MinimumBlockerRules(effects),
	}
}

// blockError returns why player p may not have the creature of the block block the attacking creature of it, whatever else they block with, if they may not:
// the blocker is an untapped creature they control (506.3, 509.1a), the attacker attacks them (802.4a), and the rules in force let the one block the other (509.1b).
func (c *combat) blockError(g combatBoard, in *combatRules, p PlayerID, b Block) error {
	if !g.Controls(p, b.Blocker) {
		return fmt.Errorf("blocking with %d: %w", b.Blocker, ErrNoSuchPermanent)
	}
	if !c.isUntappedCreature(g, b.Blocker) {
		return fmt.Errorf("blocking with %s: %w", g.Name(b.Blocker), ErrCantBlock) // 506.3, 509.1a
	}
	if !slices.ContainsFunc(c.attacks, func(a Attack) bool { return a.Attacker == b.Attacker && a.Defender == p }) {
		return fmt.Errorf("blocking %d with %s: %w", b.Attacker, g.Name(b.Blocker), ErrCantBlock) // 802.4a
	}
	if !in.mayBlock(g.Object(b.Blocker), g.Object(b.Attacker)) {
		return fmt.Errorf("blocking %s with %s: %w", g.Name(b.Attacker), g.Name(b.Blocker), ErrCantBlock) // 509.1b
	}
	return nil
}

// beginBlockDeclaration has the game wait on each player who has blockers to declare, one after the other (509.1, 802.4).
func (c *combat) beginBlockDeclaration(g interface {
	combatBlocking
	combatTurn
	combatSeats
}) {
	c.declaring = c.blockingPlayers(g)
}

// blockingPlayers returns the players attacked this combat who can block one of the creatures attacking them, so have a declaration of blockers to choose,
// in APNAP order (101.4, 802.4). The rules of combat in force are collected once for all of them.
func (c *combat) blockingPlayers(g interface {
	combatBlocking
	combatTurn
	combatSeats
}) []PlayerID {
	var players []PlayerID
	in := c.rulesInForce(g)
	for i := PlayerID(1); i < g.Count(); i++ {
		p := (g.Active() + i) % g.Count()
		if g.InGame(p) && c.canDeclareBlockers(g, &in, p) {
			players = append(players, p)
		}
	}
	return players
}

// canDeclareBlockers reports whether player p controls enough creatures able to block a creature attacking them to block it legally (509.1a, 509.1b).
// Each attacking creature and each creature that could block is read once.
func (c *combat) canDeclareBlockers(g combatBoard, in *combatRules, p PlayerID) bool {
	permanents := g.ControlledBy(p)
	blockers := make([]model.Object, 0, len(permanents))
	for _, id := range permanents {
		if c.isUntappedCreature(g, id) {
			blockers = append(blockers, g.Object(id))
		}
	}
	for _, a := range c.attacks {
		if a.Defender != p {
			continue
		}
		attacker := g.Object(a.Attacker)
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
func (c *combat) isUntappedCreature(g combatBoard, id ObjectID) bool {
	return g.IsCreature(id) && !g.Tapped(id)
}

// beginDamageStep sets which combat damage step begins (510.4): the regular one after a first one, a first one if an attacking or blocking creature
// has first strike or double strike, and the regular one otherwise.
func (c *combat) beginDamageStep(g combatBoard) {
	switch {
	case c.damageStep == DamageStepFirstStrike:
		c.damageStep = DamageStepRegular
	case slices.ContainsFunc(c.creaturesInCombat(g), func(id ObjectID) bool { return c.strikesFirst(g, id) }):
		c.damageStep = DamageStepFirstStrike
	default:
		c.damageStep = DamageStepRegular
	}
}

// dealCombatDamage has each attacking and blocking creature that assigns combat damage in this combat damage step assign it (510.1), then deals it all at once (510.2).
// Only those with first strike or double strike do in a first combat damage step; those that didn't, along with those with double strike, do in the regular one
// (510.4, 702.7b, 702.4b).
func (c *combat) dealCombatDamage(g interface {
	combatBoard
	combatChoices
	combatDamaging
}) {
	var dealt []model.ProposedDamage
	for _, a := range c.attacks { // 506.4: an attacker that left the battlefield is no longer listed (removeFromCombat)
		if !c.assignsCombatDamage(g, a.Attacker) {
			continue
		}
		if !slices.ContainsFunc(c.blocks, func(b Block) bool { return b.Attacker == a.Attacker }) {
			if to, ok := c.attacked(g, a); ok {
				dealt = append(dealt, damageTo(a.Attacker, g.Power(a.Attacker), to)) // 510.1b: no damage if it isn't attacking anything
			}
			continue
		}
		dealt = append(dealt, c.assignToBlockers(g, a)...)
	}
	for _, b := range c.blocks {
		if !c.blocking(g, b) || !c.assignsCombatDamage(g, b.Blocker) {
			continue // 506.4, 510.1d: a blocker that left the battlefield assigns no damage
		}
		dealt = append(dealt, model.ProposedDamage{Source: b.Blocker, Amount: g.Power(b.Blocker), To: model.RecipientObject(b.Attacker), Combat: true}) // 510.1d: it blocks exactly one creature
	}
	if c.damageStep == DamageStepFirstStrike {
		c.struckFirst = slices.DeleteFunc(c.creaturesInCombat(g), func(id ObjectID) bool { return !c.assignsCombatDamage(g, id) })
	}
	g.DealDamage(dealt)
}

// blocking reports whether the block's creature is still a blocker in combat: on the battlefield and not removed from it (506.4).
func (c *combat) blocking(g combatPermanents, b Block) bool {
	return g.OnBattlefield(b.Blocker) && !slices.Contains(c.removedBlockers, b.Blocker)
}

// assignsCombatDamage reports whether the creature in combat assigns combat damage in the current combat damage step (510.4):
// in a first one, only creatures with first strike or double strike do; in the regular one, those that didn't in a first one, and those with double strike.
func (c *combat) assignsCombatDamage(g combatCharacteristics, id ObjectID) bool {
	switch c.damageStep {
	case DamageStepFirstStrike:
		return c.strikesFirst(g, id) // 702.7b, 702.4b
	case DamageStepRegular:
		return !slices.Contains(c.struckFirst, id) || g.HasKeyword(id, KeywordDoubleStrike) // 702.4b
	case DamageStepNone: // no creature assigns combat damage outside a combat damage step
		return false
	}
	return false
}

// strikesFirst reports whether the creature has first strike or double strike, so assigns combat damage in the first of two combat damage steps (510.4).
func (c *combat) strikesFirst(g combatCharacteristics, id ObjectID) bool {
	return g.HasKeyword(id, KeywordFirstStrike) || g.HasKeyword(id, KeywordDoubleStrike)
}

// creaturesInCombat returns the attacking creatures, then the blocking creatures still on the battlefield, in the order they were declared (506.4).
func (c *combat) creaturesInCombat(g combatPermanents) []ObjectID {
	var ids []ObjectID
	for _, a := range c.attacks {
		ids = append(ids, a.Attacker)
	}
	for _, b := range c.blocks {
		if c.blocking(g, b) {
			ids = append(ids, b.Blocker)
		}
	}
	return ids
}

// assignToBlockers divides the combat damage of the blocked attack among the creatures still blocking it, as the attacking player chooses (510.1c),
// and, for an attacker with trample, the player it attacks, once each blocker is assigned lethal damage (702.19b, [combat.legalDivision]);
// the player is assigned all of it once no creature is blocking it anymore (702.19d).
func (c *combat) assignToBlockers(g interface {
	combatBoard
	combatChoices
}, a Attack) []model.ProposedDamage {
	var blockers []ObjectID
	for _, b := range c.blocks {
		if b.Attacker == a.Attacker && c.blocking(g, b) {
			blockers = append(blockers, b.Blocker)
		}
	}
	power := g.Power(a.Attacker)
	switch {
	case len(blockers) == 0 && g.HasKeyword(a.Attacker, KeywordTrample):
		if to, ok := c.attacked(g, a); ok {
			return []model.ProposedDamage{damageTo(a.Attacker, power, to)} // 702.19d
		}
		return nil
	case len(blockers) == 0:
		return nil // 510.1c: no damage at all if no creature is blocking it anymore
	}
	choice := Choice{
		Player: g.Controller(a.Attacker), Object: a.Attacker, Purpose: model.Purpose{Action: model.ActionAssignDamage},
		Options: choosing.ObjectOptions(blockers), Least: max(power, 0), Most: max(power, 0), MoreThanOnce: true,
	}
	if to, ok := c.attacked(g, a); ok && g.HasKeyword(a.Attacker, KeywordTrample) {
		choice.Options = append(choice.Options, to) // 702.19b
	}
	dealt := make([]model.ProposedDamage, len(choice.Options))
	for i, o := range choice.Options {
		dealt[i] = damageTo(a.Attacker, 0, o)
	}
	for _, i := range g.Chosen(choice) {
		dealt[i].Amount++
	}
	return dealt
}

// lethalDamage returns the damage that is lethal to the creature for a source assigning combat damage to it: what its toughness leaves after the damage marked on it (120.6),
// and 1 from a source with deathtouch if any is left (702.2c, 702.19b). The damage other creatures assign to it in the same combat damage step counts too (702.19b),
// but a blocker blocks one creature (509.1a), so none does. Abilities that would change the damage dealt aren't taken into account (702.19b).
func (c *combat) lethalDamage(g combatBoard, source, id ObjectID) int {
	lethal := max(g.Toughness(id)-g.Damage(id), 0)
	if lethal > 0 && g.HasKeyword(source, KeywordDeathtouch) {
		return 1
	}
	return lethal
}

// legalDivision reports whether the options of the indexes, the damage an attacker assigns (510.1c), are a division the rules allow:
// damage is assigned to the player or planeswalker it attacks, for an attacker with trample, only if each blocker is assigned lethal damage (702.19b).
func (c *combat) legalDivision(g combatBoard, choice *Choice, chosen []int) bool {
	i := slices.IndexFunc(c.attacks, func(a Attack) bool { return a.Attacker == choice.Object })
	if i < 0 {
		return true
	}
	to, ok := c.attacked(g, c.attacks[i])
	player := slices.Index(choice.Options, to)
	if !ok || player < 0 || !slices.Contains(chosen, player) {
		return true
	}
	assigned := make([]int, len(choice.Options))
	for _, i := range chosen {
		assigned[i]++
	}
	for i, o := range choice.Options {
		if i != player && assigned[i] < c.lethalDamage(g, choice.Object, o.Object) {
			return false
		}
	}
	return true
}
