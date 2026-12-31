// Package combat keeps the combat phase (506-511): the declarations the game waits on and the creatures in combat, checks what is declared and assigns combat damage.
// It reads the game from the state the mechanics share and asks for what is another's through [Asks].
package combat

import (
	"fmt"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// standing is what tells whether a player may act, or the game waits on a declaration.
type standing interface {
	CheckInGame(p model.PlayerID) error // 102.1, 104.1, 800.4
	Over() bool                         // 104.1
	Waiting() bool                      // on a choice
}

// permanents is what combat asks of the permanents.
type permanents interface {
	ControlledBy(p model.PlayerID) []model.ObjectID // in the order they entered the battlefield
	Controls(p model.PlayerID, id model.ObjectID) bool
	IsSummoningSick(id model.ObjectID) bool    // 302.6, 702.10b
	SetTapped(id model.ObjectID, tapped bool)  // as attacking taps a creature (508.1f), and a declaration that isn't paid for untaps it (734.1)
	Exert(p model.PlayerID, id model.ObjectID) // 701.43a
}

// declarationPaying is paying the cost of a declaration of attackers or blockers (508.1i-j, 509.1e-f), and forgetting what triggered and happened in a reversed
// declaration of attackers (734.1).
type declarationPaying interface {
	// PayDeclarationCost has player p pay the cost, or returns why they don't, with the mana abilities they activated for it reversed if they can be (734.1).
	PayDeclarationCost(p model.PlayerID, cost model.ManaCost) error
	WaitingTriggers() int // how many triggered abilities wait to be put on the stack
	ForgetTriggersBetween(from, to int)
	HeldEvents() int // how many events wait to be told to the game's observer
	ForgetHeldEvents(from, to int)
}

// Asks is what combat asks of the other mechanics, of the game and of the driver.
type Asks interface {
	eventbatch.Closing
	standing
	permanents
	declarationPaying
	GivePriority(p model.PlayerID)           // once declarations are made (508.2, 509.2)
	DealDamage(dealt []model.ProposedDamage) // all at once (510.2)
	Chosen(c choices.Choice) []int           // how a player divides combat damage (510.1c), and whom a creature attacks (508.4)
}

// fingerprintWriter is what combat writes its state in, for the game's fingerprint.
type fingerprintWriter interface {
	Num(n int)
	// Open and Close bracket a list.
	Open()
	Close()
	// PlayerIDs and ObjectIDs write the IDs, as a list.
	PlayerIDs(ids []model.PlayerID)
	ObjectIDs(ids []model.ObjectID)
	Recipient(r model.Recipient)
	Flag(v bool)
	// Object writes the object as it was.
	Object(o *model.Object)
}

// Combat is the state of the combat phase (506): the declarations the game waits on and the creatures in combat, which are cleared as the end of combat step ends (511.3)
// or an effect ends the combat phase (725.2d), and what was attacked this turn.
type Combat struct {
	// declaring lists the players the game waits on to declare attackers or blockers, the next one first (508.1, 509.1, 802.4).
	// No player has priority while it isn't empty.
	declaring []model.PlayerID
	attacks   []model.Attack // the attacking creatures, in the order they started attacking
	// removedAttacks lists the attack each creature removed from combat was making, in the order they were removed: its defending player stays the one of it (508.5).
	removedAttacks []removedAttack
	blocks         []model.Block // the blocking creatures, in the order they were declared
	// removedBlockers lists the blocking creatures removed from combat while they stayed on the battlefield (506.4): those that changed controllers or stopped being a creature.
	removedBlockers []model.ObjectID
	// attackingNothing lists the attacking creatures whose planeswalker was removed from combat while it stayed on the battlefield (506.4): one that changed controllers
	// or stopped being a planeswalker. They don't attack it again if it returns to its first controller (506.4c), where a creature that starts attacking it then does.
	attackingNothing []model.ObjectID
	// damageStep is the combat damage step under way, or the last one begun in this combat (510.4).
	damageStep model.DamageStep
	// attackersDeclared tells that a creature was declared as an attacker this combat, or put onto the battlefield attacking (508.8), which stays true once none of them
	// is attacking anymore.
	attackersDeclared bool
	// assignedInFirstStep lists the creatures that assigned combat damage in the first of two combat damage steps (510.4), so that the regular one tells them apart
	// from creatures that gain or lose first strike between the two steps: one that gains it after the first still assigns combat damage in the regular one,
	// and one that loses it after assigning combat damage in the first doesn't, unless it has double strike (702.7c).
	assignedInFirstStep []model.ObjectID
	// assigned is the combat damage the attacking creatures have assigned in the combat damage step under way, before any of it is dealt:
	// what the division asked for is checked against (510.1e), by the game that waits for it and by its clones.
	assigned []model.ProposedDamage
	history  history
}

// removedAttack is the attack a creature was making as it was removed from combat (506.4).
type removedAttack struct {
	model.Attack

	// asItLeft tells that leaving the battlefield is what removed it, so that it was attacking as it left, its last known information (603.10a, 608.2h).
	asItLeft bool
}

// CopyInto returns a copy of the combat that shares with it no memory changed in place, made in what into holds where it is large enough.
func (c *Combat) CopyInto(into Combat) Combat {
	return Combat{
		declaring:           refill(into.declaring, c.declaring),
		attacks:             refill(into.attacks, c.attacks),
		removedAttacks:      refill(into.removedAttacks, c.removedAttacks),
		blocks:              refill(into.blocks, c.blocks),
		removedBlockers:     refill(into.removedBlockers, c.removedBlockers),
		attackingNothing:    refill(into.attackingNothing, c.attackingNothing),
		damageStep:          c.damageStep,
		attackersDeclared:   c.attackersDeclared,
		assignedInFirstStep: refill(into.assignedInFirstStep, c.assignedInFirstStep),
		assigned:            refill(into.assigned, c.assigned),
		history:             c.history.copyInto(into.history),
	}
}

// refill returns a copy of the slice, in the one given if it is large enough.
func refill[T any](into, from []T) []T { return append(into[:0], from...) }

// Fingerprint writes all the combat has come to.
func (c *Combat) Fingerprint(w fingerprintWriter) {
	w.PlayerIDs(c.declaring)
	writeAttacks(w, c.attacks)
	if len(c.removedAttacks) > 0 { // left out while nothing was removed
		w.Open()
		for _, r := range c.removedAttacks {
			writeAttack(w, r.Attack)
			w.Flag(r.asItLeft)
		}
		w.Close()
	}
	w.Open()
	for _, b := range c.blocks {
		w.Num(int(b.Blocker))
		w.Num(int(b.Attacker))
	}
	w.Close()
	w.ObjectIDs(c.removedBlockers)
	w.ObjectIDs(c.attackingNothing)
	w.Num(int(c.damageStep))
	w.Flag(c.attackersDeclared)
	w.ObjectIDs(c.assignedInFirstStep)
	if len(c.assigned) > 0 { // only while a division of combat damage is asked for
		w.Open()
		for _, d := range c.assigned {
			w.Num(int(d.Source))
			w.Recipient(d.To)
			w.Num(d.Amount)
			w.Flag(d.Combat)
		}
		w.Close()
	}
	c.history.fingerprint(w)
}

// writeAttacks writes the attacks to the fingerprint.
func writeAttacks(w fingerprintWriter, attacks []model.Attack) {
	w.Open()
	for _, a := range attacks {
		writeAttack(w, a)
	}
	w.Close()
}

// writeAttack writes the attack to the fingerprint.
func writeAttack(w fingerprintWriter, a model.Attack) {
	w.Num(int(a.Attacker))
	w.Num(int(a.Defender))
	w.Num(int(a.Planeswalker))
}

// AwaitsDeclaration reports whether the game waits on a player to declare attackers or blockers (508.1, 509.1).
func (c *Combat) AwaitsDeclaration() bool { return len(c.declaring) > 0 }

// AttackersDeclared reports whether a creature was declared as an attacker this combat, or put onto the battlefield attacking (508.8).
func (c *Combat) AttackersDeclared() bool { return c.attackersDeclared }

// InFirstDamageStep reports whether the combat damage step under way, or the last one, is the first of two (510.4).
func (c *Combat) InFirstDamageStep() bool { return c.damageStep == model.DamageStepFirstStrike }

// PlayersAttackedThisTurn returns how many players p attacked this turn (508.6).
func (c *Combat) PlayersAttackedThisTurn(p model.PlayerID) int {
	return c.history.playersAttackedThisTurn(p)
}

// PlayersAttackedThisCombat returns how many players p has attacked in this combat phase.
func (c *Combat) PlayersAttackedThisCombat(p model.PlayerID) int {
	return c.history.playersAttackedThisCombat(p)
}

// AttackedThisTurn reports whether the creature was declared as an attacker this turn.
func (c *Combat) AttackedThisTurn(creature model.ObjectID) bool {
	return c.history.attackedThisTurn(creature)
}

// AttackersThisCombat returns the creatures player p declared as attackers in the current combat phase, each as it was then (508.6, 608.2i).
func (c *Combat) AttackersThisCombat(p model.PlayerID) []model.Object {
	return c.history.attackersThisCombat(p)
}

// NoteDamaged notes that the source dealt player p combat damage (510.2).
func (c *Combat) NoteDamaged(p model.PlayerID, source model.ObjectID) {
	c.history.noteDamaged(p, source)
}

// Damaged reports whether the source dealt player p combat damage this turn.
func (c *Combat) Damaged(p model.PlayerID, source model.ObjectID) bool {
	return c.history.wasDamaged(p, source)
}

// ForgetHistory forgets the attacks made (508.6) and the combat damage dealt (510.2), as a turn begins after that of the player ended, keeping whom that player
// attacked during it. The turns of the players lapsed would have begun in between, as they had left the game (800.4k).
func (c *Combat) ForgetHistory(ended model.PlayerID, lapsed []model.PlayerID) {
	c.history.forget(ended, lapsed)
}

// AttackedDuringLastTurn reports whether the attacker attacked the other player during their last turn (508.6).
func (c *Combat) AttackedDuringLastTurn(attacker, attacked model.PlayerID) bool {
	return c.history.attackedDuringLastTurn(attacker, attacked)
}

// End removes everything from combat, as the end of combat step ends (511.3) or an effect ends the combat phase (725.2d).
func (c *Combat) End(w *world.State) {
	c.history.endCombat()
	*c = Combat{history: c.history}
	w.Layers.Changed()
}

// Attacking reports whether the creature is attacking (508.1k), or, for one that left the battlefield, whether it was as it left (608.2h): that object is gone for good (400.7),
// so the answer is about no permanent.
func (c *Combat) Attacking(id model.ObjectID) bool {
	_, ok := c.attackNowOrAsLeft(id)
	return ok
}

// PlayerAttackedBy returns the player the creature is attacking (508.1b), in the sense of [Combat.Attacking]; ok is false if it isn't attacking, or is attacking a planeswalker.
func (c *Combat) PlayerAttackedBy(creature model.ObjectID) (p model.PlayerID, ok bool) {
	a, ok := c.attackNowOrAsLeft(creature)
	if !ok {
		return 0, false
	}
	return recipientOf(a).Player()
}

// attackNowOrAsLeft returns the attack of the creature while it is attacking, or, for one that left the battlefield, the one it was making as it left (608.2h).
func (c *Combat) attackNowOrAsLeft(creature model.ObjectID) (model.Attack, bool) {
	if i := slices.IndexFunc(c.attacks, func(a model.Attack) bool { return a.Attacker == creature }); i >= 0 {
		return c.attacks[i], true
	}
	if i := slices.IndexFunc(c.removedAttacks, func(r removedAttack) bool { return r.Attacker == creature && r.asItLeft }); i >= 0 {
		return c.removedAttacks[i].Attack, true
	}
	return model.Attack{}, false
}

// DefendingPlayer returns the defending player for the creature: that of its attack, or of the last it made if it was removed from combat (508.5);
// ok is false if it hasn't attacked this combat.
func (c *Combat) DefendingPlayer(creature model.ObjectID) (p model.PlayerID, ok bool) {
	if i := slices.IndexFunc(c.attacks, func(a model.Attack) bool { return a.Attacker == creature }); i >= 0 {
		return c.attacks[i].Defender, true
	}
	if i := slices.IndexFunc(c.removedAttacks, func(r removedAttack) bool { return r.Attacker == creature }); i >= 0 {
		return c.removedAttacks[i].Defender, true
	}
	return 0, false
}

// Attacked returns the player or planeswalker the creature is attacking (508.1b), or, for one that left the battlefield, was attacking as it left (608.2h);
// ok is false if it attacks nothing: it isn't attacking, or the planeswalker it attacked was removed from combat (506.4c).
func (c *Combat) Attacked(creature model.ObjectID) (attacked model.Recipient, ok bool) {
	a, ok := c.attackNowOrAsLeft(creature)
	if !ok || slices.Contains(c.attackingNothing, creature) {
		return model.Recipient{}, false
	}
	return recipientOf(a), true
}

// RemoveFromCombat removes from combat a permanent that didn't leave the battlefield but phased out, changed controllers or stopped being a creature (506.4),
// as the attacking creature, the blocking creature and the attacked planeswalker it is.
// An attacker that left can't be blocked anymore, and the creatures that blocked it deal no combat damage (510.1d), so its blocks go too.
// A blocker that left keeps its block listed, since the attacker it blocked remains blocked (509.1h); DealCombatDamage skips it,
// and so it does a blocker that is still on the battlefield but was removed ([Combat.removedBlockers]).
// An attacker removed is no longer attacking (508.1k), which the layers read.
func (c *Combat) RemoveFromCombat(w *world.State, id model.ObjectID) { c.remove(w, id, false) }

// RemoveAsItLeaves is [Combat.RemoveFromCombat] for a permanent that left the battlefield, which keeps whether it was attacking as it left (608.2h).
func (c *Combat) RemoveAsItLeaves(w *world.State, id model.ObjectID) { c.remove(w, id, true) }

// remove removes the permanent from combat, asItLeft as leaving the battlefield is what removes it.
func (c *Combat) remove(w *world.State, id model.ObjectID, asItLeft bool) {
	c.removeBlocker(id)
	c.removeAttacked(w, id)
	if i := slices.IndexFunc(c.attacks, func(a model.Attack) bool { return a.Attacker == id }); i >= 0 {
		w.Layers.Changed()
		c.removedAttacks = append(c.removedAttacks, removedAttack{Attack: c.attacks[i], asItLeft: asItLeft})
		c.attacks = slices.Delete(c.attacks, i, i+1)
	}
	c.blocks = slices.DeleteFunc(c.blocks, func(b model.Block) bool { return b.Attacker == id })
}

// removeBlocker removes the permanent from combat as a blocking creature, if it is one (506.4).
func (c *Combat) removeBlocker(id model.ObjectID) {
	if !slices.Contains(c.removedBlockers, id) && slices.ContainsFunc(c.blocks, func(b model.Block) bool { return b.Blocker == id }) {
		c.removedBlockers = append(c.removedBlockers, id)
	}
}

// removeAttacked removes the permanent from combat as an attacked planeswalker, if it is one (506.4).
func (c *Combat) removeAttacked(w *world.State, id model.ObjectID) {
	for _, a := range c.attacks {
		if a.Planeswalker == id && !slices.Contains(c.attackingNothing, a.Attacker) {
			w.Layers.Changed() // they read what is attacked
			c.attackingNothing = append(c.attackingNothing, a.Attacker)
		}
	}
}

// DamageStep reports which combat damage step the game is in (510.4), or DamageStepNone outside a combat damage step.
func (c *Combat) DamageStep(w *world.State) model.DamageStep {
	if w.Turn.Step() != model.StepCombatDamage {
		return model.DamageStepNone
	}
	return c.damageStep
}

// Withdraw has the game wait no longer on player p, who has left the game, to declare attackers or blockers (800.4a).
// It reports whether it waited on them alone, so that it now waits on nobody: the blocks declared by the others are then recorded ([Combat.recordBlocks]).
func (c *Combat) Withdraw(w *world.State, g eventbatch.Closing, p model.PlayerID) (lastAwaited bool) {
	i := slices.Index(c.declaring, p)
	if i < 0 {
		return false
	}
	c.declaring = slices.Delete(c.declaring, i, i+1)
	if len(c.declaring) > 0 {
		return false
	}
	c.recordBlocks(w, g) // none while it is attackers that are to be declared
	return true
}

// DeclaringPlayer reports the player the game waits on to declare, and whether it is attackers (508.1) rather than blockers (509.1), as the step says; ok is false when it waits on nobody.
func (c *Combat) DeclaringPlayer(w *world.State, g Asks) (p model.PlayerID, attackers, ok bool) {
	if g.Over() || g.Waiting() || len(c.declaring) == 0 {
		return 0, false, false
	}
	return c.declaring[0], w.Turn.Step() == model.StepDeclareAttackers, true
}

// RemoveWhatStoppedBeing removes from combat the attacking and blocking creatures that stopped being creatures, and the attacked planeswalkers that stopped being planeswalkers (506.4).
// A permanent that is both a blocking creature and an attacked planeswalker is removed only as the one it stopped being, and it stays the other (506.4d).
func (c *Combat) RemoveWhatStoppedBeing(w *world.State) {
	for _, a := range slices.Clone(c.attacks) {
		if !w.Characteristics(a.Attacker).Types.Has(model.CardTypeCreature) {
			c.RemoveFromCombat(w, a.Attacker)
		}
		if a.Planeswalker != 0 && w.Objects.Permanent(a.Planeswalker) != nil && !w.Characteristics(a.Planeswalker).Types.Has(model.CardTypePlaneswalker) {
			c.removeAttacked(w, a.Planeswalker)
		}
	}
	for _, b := range slices.Clone(c.blocks) {
		if c.blocking(w, b) && !w.Characteristics(b.Blocker).Types.Has(model.CardTypeCreature) {
			c.removeBlocker(b.Blocker)
		}
	}
}

// DeclareAttackers has the active player declare which creatures attack and which player each attacks (508.1); see engine.Game.DeclareAttackers.
func (c *Combat) DeclareAttackers(w *world.State, g Asks, p model.PlayerID, attacks []model.Attack) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("declaring attackers: %w", err)
	}
	if !c.waitsOnAttackers(w, g, p) {
		return fmt.Errorf("declaring attackers: %w", ErrCantDeclareNow)
	}
	in := rulesInForce(w)
	if err := c.checkAttacks(w, g, &in, p, attacks); err != nil {
		return fmt.Errorf("declaring attackers: %w", err) // 508.1: the illegal declaration is undone
	}
	if err := c.tapAndPay(w, g, &in, p, attacks); err != nil {
		return fmt.Errorf("declaring attackers: %w", err)
	}
	w.Batch.Begin() // the attackers are declared as one (508.1k)
	// Each creature still controlled by the active player becomes an attacking creature (508.1k): one may have been sacrificed for mana (508.1i).
	declared := slices.DeleteFunc(slices.Clone(attacks), func(a model.Attack) bool { return !g.Controls(p, a.Attacker) })
	c.attacks = append(c.attacks, declared...) // after those put onto the battlefield attacking (508.4)
	c.attackersDeclared = len(c.attacks) > 0
	c.declaring = nil
	w.Layers.Changed()
	// Each is kept as it now is, attacking (608.2i), before what triggers on its attack changes it.
	for _, a := range declared {
		c.history.declare(p, w.Object(a.Attacker), recipientOf(a))
	}
	w.Layers.Changed() // what reads who attacked (508.6) reads them
	c.exert(g, p, declared)
	for _, a := range declared {
		nth := c.history.timesAttacked(a.Attacker)
		w.Record(model.AttackerDeclared{Attacker: a.Attacker, Player: p, Attacked: recipientOf(a), Defending: a.Defender, Nth: nth}, g) // 508.1m
	}
	w.End(g)
	g.GivePriority(w.Turn.Active()) // 508.2
	return nil
}

// checkAttacks returns why the declaration of attacks by player p is illegal, if it is.
func (c *Combat) checkAttacks(w *world.State, g Asks, in *combatRules, p model.PlayerID, attacks []model.Attack) error {
	for i, a := range attacks {
		if !g.Controls(p, a.Attacker) {
			return fmt.Errorf("attacking with %d: %w", a.Attacker, rules.ErrNoSuchPermanent)
		}
		if !c.canAttack(w, g, in, a.Attacker) {
			return fmt.Errorf("attacking with %s: %w", w.Name(a.Attacker), ErrCantAttack) // 506.3, 508.1a, 508.1c
		}
		if slices.ContainsFunc(attacks[:i], func(b model.Attack) bool { return b.Attacker == a.Attacker }) {
			return fmt.Errorf("attacking twice with %s: %w", w.Name(a.Attacker), ErrCantAttack)
		}
		if a.Defender == p || !w.InGame(a.Defender) {
			return fmt.Errorf("attacking player %d with %s: %w", a.Defender, w.Name(a.Attacker), ErrNotDefending) // 802.2, 800.4a
		}
		if a.Planeswalker != 0 && !c.isPlaneswalkerOf(w, g, a.Defender, a.Planeswalker) {
			return fmt.Errorf("attacking %d with %s: %w", a.Planeswalker, w.Name(a.Attacker), ErrNotDefending) // 506.3, 508.1b
		}
		if !in.mayAttackPlayer(w.Object(a.Attacker), a) {
			return fmt.Errorf("attacking player %d with %s: %w", a.Defender, w.Name(a.Attacker), ErrCantAttack) // 508.1c
		}
		if a.Exert && !in.mayExert(w, a.Attacker) {
			return fmt.Errorf("exerting %s: %w", w.Name(a.Attacker), ErrCantExert) // 701.43d
		}
	}
	return c.checkRequirements(w, g, in, p, attacks)
}

// setTapped taps the attackers of the attacks, at once, or untaps them: those with vigilance stay as they are (508.1f, 702.20b).
func (c *Combat) setTapped(w *world.State, g Asks, attacks []model.Attack, tapped bool) {
	w.Batch.Begin()
	for _, a := range attacks {
		if !w.HasKeyword(a.Attacker, model.KeywordVigilance) {
			g.SetTapped(a.Attacker, tapped)
		}
	}
	w.End(g)
}

// isPlaneswalkerOf reports whether the object is a planeswalker on the battlefield that player p controls.
func (c *Combat) isPlaneswalkerOf(w *world.State, g Asks, p model.PlayerID, id model.ObjectID) bool {
	return g.Controls(p, id) && w.Characteristics(id).Types.Has(model.CardTypePlaneswalker)
}

// attacked returns what the attack is on, as an option to assign combat damage to (510.1b, 702.19b): the player, or the planeswalker while it is still on the battlefield under its controller's
// control, still a planeswalker. ok is false for an attack whose planeswalker has left combat: the creature keeps attacking but it isn't attacking anything (506.4, 506.4c).
func (c *Combat) attacked(w *world.State, g Asks, a model.Attack) (to choices.Option, ok bool) {
	switch {
	case a.Planeswalker == 0:
		return choices.Option{Kind: choices.OptionKindPlayer, Player: a.Defender}, true
	case c.isPlaneswalkerOf(w, g, a.Defender, a.Planeswalker) && !slices.Contains(c.attackingNothing, a.Attacker):
		return choices.Option{Kind: choices.OptionKindObject, Object: a.Planeswalker}, true
	}
	return choices.Option{}, false
}

// CanDeclareAsAttacker reports whether the active player can declare the permanent as an attacker; see engine.Game.CanAttack.
func (c *Combat) CanDeclareAsAttacker(w *world.State, g Asks, id model.ObjectID) bool {
	if !g.Controls(w.Turn.Active(), id) {
		return false // without collecting the rules in force, for the permanent that needs none read
	}
	in := rulesInForce(w)
	return c.canAttack(w, g, &in, id)
}

// canAttack reports whether the active player's permanent is a creature able to attack: untapped (508.1a), not summoning sick (302.6, 702.10b)
// no restriction in force keeps it from attacking, or from attacking every player (508.1c), and it isn't attacking already (508.4).
func (c *Combat) canAttack(w *world.State, g Asks, in *combatRules, id model.ObjectID) bool {
	return w.Characteristics(id).Types.Has(model.CardTypeCreature) && !c.Attacking(id) && !w.Objects.Object(id).Tapped() && !g.IsSummoningSick(id) && in.mayAttack(w.Object(id)) && c.mayAttackSomeone(w, g, in, id)
}

// mayAttackSomeone reports whether the restrictions about the player attacked leave the creature one of the active player's attacks (508.1c).
func (c *Combat) mayAttackSomeone(w *world.State, g Asks, in *combatRules, id model.ObjectID) bool {
	if len(in.restrictions) == 0 {
		return true // without listing the players and planeswalkers it could attack
	}
	creature := w.Object(id)
	return slices.ContainsFunc(c.attackTargets(w, g, creature.Controller), func(t model.Attack) bool { return in.mayAttackPlayer(creature, t) })
}

// canDeclareAttackers reports whether the active player controls a creature able to attack, so has a declaration of attackers to choose.
func (c *Combat) canDeclareAttackers(w *world.State, g Asks) bool {
	if !w.InGame(w.Turn.Active()) {
		return false
	}
	in := rulesInForce(w)
	return slices.ContainsFunc(g.ControlledBy(w.Turn.Active()), func(id model.ObjectID) bool { return c.canAttack(w, g, &in, id) })
}

// BeginAttackDeclaration has the game wait on the active player to declare attackers, if they have any to declare (508.1).
func (c *Combat) BeginAttackDeclaration(w *world.State, g Asks) {
	if c.canDeclareAttackers(w, g) {
		c.declaring = []model.PlayerID{w.Turn.Active()}
	}
}

// BlockOptions returns the blocks player p may declare while the game waits on them to declare blockers (509.1); see engine.Game.BlockOptions.
func (c *Combat) BlockOptions(w *world.State, g Asks, p model.PlayerID) []model.Block {
	if !c.waitsOnBlockers(w, g, p) {
		return nil
	}
	in := rulesInForce(w)
	var blocks []model.Block
	for _, a := range c.attacks {
		first := len(blocks)
		for _, id := range g.ControlledBy(p) {
			if b := (model.Block{Blocker: id, Attacker: a.Attacker}); c.blockError(w, g, &in, p, b) == nil {
				blocks = append(blocks, b)
			}
		}
		if n := len(blocks) - first; n > 0 && !in.canBeBlockedByUpTo(w.Object(a.Attacker), n) {
			blocks = blocks[:first] // no legal declaration holds one of them (509.1b, 702.111b)
		}
	}
	return blocks
}

// MinimumBlockers returns the fewest creatures that can block the attacking creature, if any does; see engine.Game.MinimumBlockers.
func (c *Combat) MinimumBlockers(w *world.State, attacker model.ObjectID) int {
	in := rulesInForce(w)
	return in.minimumBlockers(w.Object(attacker))
}

// MaximumBlockers returns the most creatures that can block the attacking creature; see engine.Game.MaximumBlockers.
func (c *Combat) MaximumBlockers(w *world.State, attacker model.ObjectID) int {
	in := rulesInForce(w)
	return in.maximumBlockers(w.Object(attacker))
}

// recordBlocks records the blockers declared in this combat, once the last defending player has declared theirs, or the last one waited on has left the game:
// their declarations are one event (101.4, 802.4), which what triggers on blockers being declared sees whole (509.1i).
// The event has the attacking creatures left unblocked too (509.1h), and happens as the step begins if no player has a block to declare (509.3g).
// TODO(#166): only declarations are recorded, where an effect or a creature put onto the battlefield blocking makes the attacker a blocked creature too (509.3c-d).
func (c *Combat) recordBlocks(w *world.State, g eventbatch.Closing) {
	w.Batch.Begin()
	for _, b := range c.blocks {
		a := c.attackOf(b.Attacker)
		w.Record(model.BlockerDeclared{Blocker: b.Blocker, Attacker: b.Attacker, Attacked: recipientOf(a), Defending: a.Defender}, g)
	}
	for _, a := range c.attacks {
		if !c.blocked(a) {
			w.Record(model.BecameUnblocked{Attacker: a.Attacker, Defending: a.Defender}, g)
		}
	}
	w.End(g)
}

// attackOf returns the attack of the attacking creature, or the zero Attack for a creature that isn't attacking.
func (c *Combat) attackOf(attacker model.ObjectID) model.Attack {
	i := slices.IndexFunc(c.attacks, func(a model.Attack) bool { return a.Attacker == attacker })
	if i < 0 {
		return model.Attack{}
	}
	return c.attacks[i]
}

// DeclareBlockers has a defending player declare which creatures block and which attacker each blocks (509.1); see engine.Game.DeclareBlockers.
func (c *Combat) DeclareBlockers(w *world.State, g Asks, p model.PlayerID, blocks []model.Block) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("declaring blockers: %w", err)
	}
	if !c.waitsOnBlockers(w, g, p) {
		return fmt.Errorf("declaring blockers: %w", ErrCantDeclareNow)
	}
	in := rulesInForce(w)
	if err := c.checkBlocks(w, g, &in, p, blocks); err != nil {
		return fmt.Errorf("declaring blockers: %w", err) // 509.1: the illegal declaration is undone
	}
	if err := c.payBlocks(w, g, &in, p, blocks); err != nil {
		return fmt.Errorf("declaring blockers: %w", err)
	}
	// Each creature still controlled by the defending player becomes a blocking creature (509.1g): one may have been sacrificed for mana (509.1e).
	for _, b := range blocks {
		if g.Controls(p, b.Blocker) {
			c.blocks = append(c.blocks, b)
		}
	}
	c.declaring = c.declaring[1:]
	if len(c.declaring) == 0 {
		c.recordBlocks(w, g)
		g.GivePriority(w.Turn.Active()) // 509.2, 509.2a
	}
	return nil
}

// waitsOnAttackers reports whether the game waits on player p to declare attackers (508.1).
func (c *Combat) waitsOnAttackers(w *world.State, g Asks, p model.PlayerID) bool {
	q, attackers, ok := c.DeclaringPlayer(w, g)
	return ok && q == p && attackers
}

// waitsOnBlockers reports whether the game waits on player p to declare blockers (509.1).
func (c *Combat) waitsOnBlockers(w *world.State, g Asks, p model.PlayerID) bool {
	q, attackers, ok := c.DeclaringPlayer(w, g)
	return ok && q == p && !attackers
}

// checkBlocks returns why the declaration of blocks by player p is illegal, if it is.
func (c *Combat) checkBlocks(w *world.State, g Asks, in *combatRules, p model.PlayerID, blocks []model.Block) error {
	for i, b := range blocks {
		if err := c.blockError(w, g, in, p, b); err != nil {
			return err
		}
		if slices.ContainsFunc(blocks[:i], func(o model.Block) bool { return o.Blocker == b.Blocker }) {
			return fmt.Errorf("blocking twice with %s: %w", w.Name(b.Blocker), ErrCantBlock) // 509.1a: one creature for it to block
		}
	}
	for i, b := range blocks {
		if slices.ContainsFunc(blocks[:i], func(o model.Block) bool { return o.Attacker == b.Attacker }) {
			continue // counted with the first creature that blocks it
		}
		n := 0
		for _, o := range blocks {
			if o.Attacker == b.Attacker {
				n++
			}
		}
		attacker := w.Object(b.Attacker)
		if n < in.minimumBlockers(attacker) {
			return fmt.Errorf("blocking %s with too few creatures: %w", w.Name(b.Attacker), ErrCantBlock) // 509.1b, 702.111b
		}
		if n > in.maximumBlockers(attacker) {
			return fmt.Errorf("blocking %s with too many creatures: %w", w.Name(b.Attacker), ErrCantBlock) // 509.1b
		}
	}
	return nil
}

// blockError returns why player p may not have the creature of the block block the attacking creature of it, whatever else they block with, if they may not:
// the blocker is an untapped creature they control (506.3, 509.1a), the attacker attacks them (802.4a), and the rules in force let the one block the other (509.1b).
func (c *Combat) blockError(w *world.State, g Asks, in *combatRules, p model.PlayerID, b model.Block) error {
	if !g.Controls(p, b.Blocker) {
		return fmt.Errorf("blocking with %d: %w", b.Blocker, rules.ErrNoSuchPermanent)
	}
	if !isUntappedCreature(w, b.Blocker) {
		return fmt.Errorf("blocking with %s: %w", w.Name(b.Blocker), ErrCantBlock) // 506.3, 509.1a
	}
	if !slices.ContainsFunc(c.attacks, func(a model.Attack) bool { return a.Attacker == b.Attacker && a.Defender == p }) {
		return fmt.Errorf("blocking %d with %s: %w", b.Attacker, w.Name(b.Blocker), ErrCantBlock) // 802.4a
	}
	if !in.mayBlock(w.Object(b.Blocker), w.Object(b.Attacker)) {
		return fmt.Errorf("blocking %s with %s: %w", w.Name(b.Attacker), w.Name(b.Blocker), ErrCantBlock) // 509.1b
	}
	return nil
}

// BeginBlockDeclaration has the game wait on each player who has blockers to declare, one after the other (509.1, 802.4).
// With none, the blocks are recorded at once ([Combat.recordBlocks], 509.3g).
func (c *Combat) BeginBlockDeclaration(w *world.State, g Asks) {
	c.declaring = c.blockingPlayers(w, g)
	if len(c.declaring) == 0 {
		c.recordBlocks(w, g)
	}
}

// blockingPlayers returns the players attacked this combat who can block one of the creatures attacking them, so have a declaration of blockers to choose,
// in APNAP order (101.4, 802.4). The rules of combat in force are collected once for all of them.
func (c *Combat) blockingPlayers(w *world.State, g Asks) []model.PlayerID {
	var players []model.PlayerID
	in := rulesInForce(w)
	for i := model.PlayerID(1); i < w.Count(); i++ {
		p := (w.Turn.Active() + i) % w.Count()
		if w.InGame(p) && c.canDeclareBlockers(w, g, &in, p) {
			players = append(players, p)
		}
	}
	return players
}

// canDeclareBlockers reports whether player p controls enough creatures able to block a creature attacking them to block it legally (509.1a, 509.1b).
// Each attacking creature and each creature that could block is read once.
func (c *Combat) canDeclareBlockers(w *world.State, g Asks, in *combatRules, p model.PlayerID) bool {
	permanents := g.ControlledBy(p)
	blockers := make([]model.Object, 0, len(permanents))
	for _, id := range permanents {
		if isUntappedCreature(w, id) {
			blockers = append(blockers, w.Object(id))
		}
	}
	for _, a := range c.attacks {
		if a.Defender != p {
			continue
		}
		attacker := w.Object(a.Attacker)
		n := 0
		for _, blocker := range blockers {
			if in.mayBlock(blocker, attacker) {
				n++
			}
		}
		if in.canBeBlockedByUpTo(attacker, n) {
			return true
		}
	}
	return false
}

// isUntappedCreature reports whether the permanent is a creature that is untapped, as the creatures of the defending player that block are (509.1a).
func isUntappedCreature(w *world.State, id model.ObjectID) bool {
	return w.Characteristics(id).Types.Has(model.CardTypeCreature) && !w.Objects.Object(id).Tapped()
}

// BeginDamageStep sets which combat damage step begins (510.4): the regular one after a first one, a first one if an attacking or blocking creature
// has first strike or double strike, and the regular one otherwise.
func (c *Combat) BeginDamageStep(w *world.State) {
	switch {
	case c.damageStep == model.DamageStepFirstStrike:
		c.damageStep = model.DamageStepRegular
	case slices.ContainsFunc(c.creaturesInCombat(w), func(id model.ObjectID) bool { return strikesFirst(w, id) }):
		c.damageStep = model.DamageStepFirstStrike
	default:
		c.damageStep = model.DamageStepRegular
	}
}

// DealCombatDamage has each attacking and blocking creature that assigns combat damage in this combat damage step assign it (510.1), then deals it all at once (510.2).
// Only those with first strike or double strike do in a first combat damage step; those that didn't, along with those with double strike, do in the regular one
// (510.4, 702.7b, 702.4b).
func (c *Combat) DealCombatDamage(w *world.State, g Asks) {
	// 506.4: an attacker that left the battlefield is no longer listed (RemoveAsItLeaves)
	pending := c.assigning(w)
	for len(pending) > 0 {
		next := max(slices.IndexFunc(pending, func(a model.Attack) bool { return !c.waitsForAnother(w, a, pending) }), 0)
		a := pending[next]
		pending = slices.Delete(pending, next, next+1)
		if c.blocked(a) {
			c.assigned = append(c.assigned, c.assignToBlockers(w, g, a, pending)...)
		} else if to, ok := c.attacked(w, g, a); ok {
			c.assigned = append(c.assigned, damageTo(a.Attacker, w.Characteristics(a.Attacker).Power, to)) // 510.1b: no damage if it isn't attacking anything
		}
	}
	dealt := c.assigned
	c.assigned = nil
	for _, b := range c.blocks {
		if !c.blocking(w, b) || !c.assignsCombatDamage(w, b.Blocker) {
			continue // 506.4, 510.1d: a blocker that left the battlefield assigns no damage
		}
		dealt = append(dealt, model.ProposedDamage{Source: b.Blocker, Amount: w.Characteristics(b.Blocker).Power, To: model.RecipientObject(b.Attacker), Combat: true}) // 510.1d: it blocks exactly one creature
	}
	if c.damageStep == model.DamageStepFirstStrike {
		c.assignedInFirstStep = slices.DeleteFunc(c.creaturesInCombat(w), func(id model.ObjectID) bool { return !c.assignsCombatDamage(w, id) })
	}
	g.DealDamage(dealt)
}

// assigning returns the attacks whose creature assigns combat damage in the combat damage step under way, in the order they were declared.
func (c *Combat) assigning(w *world.State) []model.Attack {
	return slices.DeleteFunc(slices.Clone(c.attacks), func(a model.Attack) bool { return !c.assignsCombatDamage(w, a.Attacker) })
}

// waitsForAnother reports whether the damage of one of the pending attacks is to be assigned before that of this one, as it can count toward the lethal damage of a creature
// that blocks this one (702.19b): the pending one can be assigned to the planeswalker it attacks, which blocks this one. An attack whose planeswalker blocks it waits for itself,
// so is made once no other is left to make first; none waits for it, as that planeswalker blocks no other.
// Attacks that wait for each other in a loop are made in the order declared, each counting on what those after it can still assign ([Combat.mostToAttacked]).
func (c *Combat) waitsForAnother(w *world.State, a model.Attack, pending []model.Attack) bool {
	blockers := c.Blockers(w, a.Attacker)
	return slices.ContainsFunc(pending, func(other model.Attack) bool {
		return slices.Contains(blockers, other.Planeswalker) && c.canDamageAttacked(w, other)
	})
}

// canDamageAttacked reports whether the attacker can assign combat damage to what it attacks: unblocked (510.1b), or with trample (702.19b, 702.19d).
func (c *Combat) canDamageAttacked(w *world.State, a model.Attack) bool {
	return w.HasKeyword(a.Attacker, model.KeywordTrample) || !c.blocked(a)
}

// blocked reports whether the attacker is blocked, which it stays though the creatures that block it leave combat (509.1h).
func (c *Combat) blocked(a model.Attack) bool {
	return slices.ContainsFunc(c.blocks, func(b model.Block) bool { return b.Attacker == a.Attacker })
}

// blocking reports whether the block's creature is still a blocker in combat: on the battlefield and not removed from it (506.4).
func (c *Combat) blocking(w *world.State, b model.Block) bool {
	return w.Objects.Permanent(b.Blocker) != nil && !slices.Contains(c.removedBlockers, b.Blocker)
}

// Blockers returns the creatures still blocking the attacker, in the order they were declared (506.4).
func (c *Combat) Blockers(w *world.State, attacker model.ObjectID) []model.ObjectID {
	var blockers []model.ObjectID
	for _, b := range c.blocks {
		if b.Attacker == attacker && c.blocking(w, b) {
			blockers = append(blockers, b.Blocker)
		}
	}
	return blockers
}

// assignsCombatDamage reports whether the creature in combat assigns combat damage in the current combat damage step (510.4):
// in a first one, only creatures with first strike or double strike do; in the regular one, those that didn't in a first one, and those with double strike.
func (c *Combat) assignsCombatDamage(w *world.State, id model.ObjectID) bool {
	switch c.damageStep {
	case model.DamageStepFirstStrike:
		return strikesFirst(w, id) // 702.7b, 702.4b
	case model.DamageStepRegular:
		return !slices.Contains(c.assignedInFirstStep, id) || w.HasKeyword(id, model.KeywordDoubleStrike) // 702.4b
	case model.DamageStepNone: // no creature assigns combat damage outside a combat damage step
		return false
	}
	return false
}

// strikesFirst reports whether the creature has first strike or double strike, so assigns combat damage in the first of two combat damage steps (510.4).
func strikesFirst(w *world.State, id model.ObjectID) bool {
	return w.HasKeyword(id, model.KeywordFirstStrike) || w.HasKeyword(id, model.KeywordDoubleStrike)
}

// creaturesInCombat returns the attacking creatures, then the blocking creatures still on the battlefield, in the order they were declared (506.4).
func (c *Combat) creaturesInCombat(w *world.State) []model.ObjectID {
	var ids []model.ObjectID
	for _, a := range c.attacks {
		ids = append(ids, a.Attacker)
	}
	for _, b := range c.blocks {
		if c.blocking(w, b) {
			ids = append(ids, b.Blocker)
		}
	}
	return ids
}

// assignToBlockers divides the combat damage of the blocked attack among the creatures still blocking it, as the attacking player chooses (510.1c),
// and, for an attacker with trample, the player or planeswalker it attacks, once each blocker is assigned lethal damage (702.19b, [Combat.LegalDivision]);
// what it attacks is assigned all of it once no creature is blocking it anymore (702.19d). pending are the attacks whose damage is still to be assigned;
// the number of each blocker's option is the damage lethal to it ([lethalDamage]), less what those can assign to it at most ([Combat.mostToAttacked]).
func (c *Combat) assignToBlockers(w *world.State, g Asks, a model.Attack, pending []model.Attack) []model.ProposedDamage {
	blockers := c.Blockers(w, a.Attacker)
	power := w.Characteristics(a.Attacker).Power
	switch {
	case len(blockers) == 0 && w.HasKeyword(a.Attacker, model.KeywordTrample):
		if to, ok := c.attacked(w, g, a); ok {
			return []model.ProposedDamage{damageTo(a.Attacker, power, to)} // 702.19d
		}
		return nil
	case len(blockers) == 0:
		return nil // 510.1c: no damage at all if no creature is blocking it anymore
	}
	choice := choices.Choice{
		Player: w.Controller(a.Attacker), Object: a.Attacker, Purpose: model.Purpose{Action: model.ActionAssignDamage},
		Options: choosing.ObjectOptions(blockers), Least: max(power, 0), Most: max(power, 0), MoreThanOnce: true,
	}
	// a is among them: what it can assign to what it attacks counts for the others, which bounds what they can assign for it in turn
	expected := slices.Concat(c.assigned, c.mostToAttacked(w, g, c.assigned, append(slices.Clip(pending), a)))
	for i, id := range blockers {
		choice.Options[i].Number = lethalDamage(w, a.Attacker, id, expected)
	}
	if to, ok := c.attacked(w, g, a); ok && w.HasKeyword(a.Attacker, model.KeywordTrample) && !slices.Contains(blockers, to.Object) {
		choice.Options = append(choice.Options, to) // 702.19b; a planeswalker that blocks its attacker is there already, and may be assigned any of it as a blocker, even less than is lethal to each (510.1c)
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
