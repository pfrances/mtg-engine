package engine_test

// Continuous effects can change the controller of a permanent (613.1b); the owner never changes (108.3).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// stealWithCharm has player p cast Archmage's Charm for its third mode, "Gain control of target nonland permanent with mana value 1 or less".
func stealWithCharm(t *testing.T, g *engine.Game, p engine.PlayerID, target engine.ObjectID) {
	t.Helper()

	blue := engine.ColorBlue
	mustCastWith(t, g, p, "Archmage's Charm", engine.CastChoices{Modes: []int{2}, Targets: oneEach(engine.TargetObject(target))}, blue, blue, blue)
}

// TestRule613_1b_ArchmagesCharmGainsControlOfANonlandPermanentWithManaValueOneOrLess checks 613.1b, 115.1: the mode targets a nonland permanent with mana value 1 or less,
// and its resolution gives its caster control of it, which lasts (611.2a).
func TestRule613_1b_ArchmagesCharmGainsControlOfANonlandPermanentWithManaValueOneOrLess(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	engine.PutOntoBattlefield(g, 1, "Arcane Signet")
	engine.PutOntoBattlefield(g, 1, "Island")
	charm := engine.PutInHand(g, 0, "Archmage's Charm")[0]

	// With nothing on the stack, the first mode, which counters a spell, has no target.
	if modes := g.CastOptions(0, charm, engine.CastChoices{}).Modes; len(modes) != 2 || modes[1].Mode != 2 || !slices.Equal(modes[1].Targets[0].Candidates, []engine.Target{engine.TargetObject(ring)}) {
		t.Errorf("modes that can be chosen = %+v, want the third, whose only target is Sol Ring", modes)
	}
	stealWithCharm(t, g, 0, ring)
	passAll(g)

	if !controls(g, 0, ring) || controls(g, 1, ring) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Sol Ring player 0's", permanentNames(g, 0), permanentNames(g, 1))
	}
	if got, ok := g.Controller(ring); !ok || got != 0 {
		t.Errorf("Controller(Sol Ring) = %d, %v, want 0, true", got, ok)
	}
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	if !controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring still theirs on the next turn: its effect has no duration", permanentNames(g, 0))
	}
}

// TestRule613_7_ControlEffectsApplyInTimestampOrder checks 613.7: of two effects that give control of a permanent, the one that began later decides who controls it.
func TestRule613_7_ControlEffectsApplyInTimestampOrder(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := engine.PutOntoBattlefield(g, 2, "Sol Ring")
	stealWithCharm(t, g, 0, ring) // resolves second
	g.PassPriority()
	stealWithCharm(t, g, 1, ring) // resolves first
	passAll(g)
	if !controls(g, 1, ring) {
		t.Fatalf("after the first Archmage's Charm resolves, Permanents(1) = %q, want Sol Ring", permanentNames(g, 1))
	}
	passAll(g)
	if !controls(g, 0, ring) || controls(g, 1, ring) {
		t.Errorf("after the second Archmage's Charm resolves, Permanents(0) = %q, Permanents(1) = %q, want Sol Ring player 0's", permanentNames(g, 0), permanentNames(g, 1))
	}
}

// TestRule302_6_ACreatureThatChangesControllerCantAttackUntilItsNewControllersNextTurn checks 302.6, 508.1a: a creature whose control changed hasn't been under
// its new controller's control since their most recent turn began, so it can't attack that turn, and can on their next one.
func TestRule302_6_ACreatureThatChangesControllerCantAttackUntilItsNewControllersNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	stealWithCharm(t, g, 0, rats)
	passAll(g)
	mustReachDeclareAttackers(t, g)
	if p, ok := g.DeclaringPlayer(); ok {
		t.Fatalf("DeclaringPlayer() = %d, true, want none: no creature can attack, the one just gained is summoning sick", p)
	}
	mustPassUntil(t, g, 5, engine.StepPrecombatMain)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: rats, Defender: 1})
}

// TestRule302_6_APermanentThatIsntACreatureTapsForManaAtOnceUnderItsNewController checks 302.6, 605.3b: the rule is about creatures, so Sol Ring taps for mana as soon as
// its new controller has it, and its mana goes to their pool.
func TestRule302_6_APermanentThatIsntACreatureTapsForManaAtOnceUnderItsNewController(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	stealWithCharm(t, g, 0, ring)
	passAll(g)

	mustTapForMana(t, g, 0, ring)
	if got := g.ManaInPool(0, engine.ColorColorless); got != 2 {
		t.Errorf("colorless mana in player 0's pool = %d, want 2", got)
	}
	if got := g.ManaInPool(1, engine.ColorColorless); got != 0 {
		t.Errorf("colorless mana in player 1's pool = %d, want 0", got)
	}
}

// TestRule400_3_AStolenPermanentGoesToItsOwnersGraveyard checks 108.3, 400.3: control doesn't change who owns a permanent, so a creature destroyed under its thief's
// control goes to its owner's graveyard.
func TestRule400_3_AStolenPermanentGoesToItsOwnersGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	stealWithCharm(t, g, 0, rats)
	passAll(g)
	if !controls(g, 0, rats) {
		t.Fatalf("Permanents(0) = %q, want Typhoid Rats stolen", permanentNames(g, 0))
	}
	mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(engine.TargetObject(rats))}, engine.ColorBlack, engine.ColorBlack)
	passAll(g)

	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Typhoid Rats"}) {
		t.Errorf("Graveyard(1) = %q, want Typhoid Rats, its owner's", got)
	}
	if got := names(g, g.Graveyard(0)); slices.Contains(got, "Typhoid Rats") {
		t.Errorf("Graveyard(0) = %q, want no Typhoid Rats", got)
	}
}

// TestRule506_4_AnAttackerThatChangesControllerIsRemovedFromCombat checks 506.4: a permanent that changes controllers is removed from combat, so the attacking
// creature a player gains control of deals no combat damage.
func TestRule506_4_AnAttackerThatChangesControllerIsRemovedFromCombat(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rats := engine.PutOntoBattlefield(g, 0, "Typhoid Rats")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: rats, Defender: 1})
	g.PassPriority()
	stealWithCharm(t, g, 1, rats)
	passAll(g)
	if !controls(g, 1, rats) {
		t.Fatalf("Permanents(1) = %q, want Typhoid Rats stolen", permanentNames(g, 1))
	}
	mustPassUntil(t, g, 1, engine.StepEndOfCombat)

	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40: Typhoid Rats left combat and dealt no combat damage", got)
	}
}

// TestRule506_4_ABlockerThatChangesControllerIsRemovedFromCombat checks 506.4, 509.1h: a blocking creature that changes controllers is removed from combat, so it
// deals no combat damage, and the creature it blocked remains blocked and deals none either.
func TestRule506_4_ABlockerThatChangesControllerIsRemovedFromCombat(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: rats, Attacker: bears})
	stealWithCharm(t, g, 0, rats)
	passAll(g)
	if !controls(g, 0, rats) {
		t.Fatalf("Permanents(0) = %q, want Typhoid Rats stolen", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 1, engine.StepEndOfCombat)

	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears alive: Typhoid Rats left combat, so its deathtouch damage was never dealt", permanentNames(g, 0))
	}
	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40: Grizzly Bears stays blocked", got)
	}
}

// TestRule800_4a_ControlEffectsGivingControlToAPlayerWhoLeftEnd checks 800.4a: when a player leaves the game, the continuous effects that give them control of
// objects end, so the Sol Ring they stole goes back to its owner instead of being exiled with the permanents they control.
func TestRule800_4a_ControlEffectsGivingControlToAPlayerWhoLeftEnd(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	stealWithCharm(t, g, 0, ring)
	passAll(g)
	if !controls(g, 0, ring) {
		t.Fatalf("Permanents(0) = %q, want Sol Ring stolen", permanentNames(g, 0))
	}
	engine.SetLife(g, 0, 0)
	g.PassPriority() // player 0 loses as state-based actions are checked

	if !g.HasLost(0) {
		t.Fatalf("HasLost(0) at 0 life = false, want true")
	}
	if !controls(g, 1, ring) {
		t.Errorf("Permanents(1) = %q, want Sol Ring back with its owner", permanentNames(g, 1))
	}
}
