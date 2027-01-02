package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// becomeTreasure has the effect of Vraska, Betrayal's Sting's -2 (613.1d, 613.1f) change the permanent, as player 1's: a Treasure artifact that has lost its other types and abilities.
func becomeTreasure(g *engine.Game, id model.ObjectID) {
	engine.Create(g, id, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{
		model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Treasure")}},
		model.LoseAll{},
	}})
}

// TestRule506_4_AnAttackerThatStopsBeingACreatureIsRemovedFromCombat checks 506.4, 508.8, 613.1d: the Grizzly Bears player 0 attacks with becomes a Treasure artifact before blockers are
// declared, so it stops being an attacking creature and deals no combat damage, but it was declared as an attacker: the declare blockers and combat damage steps aren't skipped.
func TestRule506_4_AnAttackerThatStopsBeingACreatureIsRemovedFromCombat(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	becomeTreasure(g, bears)
	passAll(t, g)

	if got := g.Step(); got != model.StepDeclareBlockers {
		t.Fatalf("Step() = %v, want the declare blockers step: an attacker was declared", got)
	}
	passAll(t, g)
	if got := g.Step(); got != model.StepCombatDamage {
		t.Fatalf("Step() = %v, want the combat damage step: an attacker was declared", got)
	}
	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40: the Treasure left combat and deals no combat damage", got)
	}
}

// TestRule506_4c_AnAttackedPlaneswalkerThatChangedControllersIsNotAttackedWhenItComesBack checks 506.4c, 510.1b: player 1 attacks the Grist, the Plague Swarm player 0 controls; player 2 gains control
// of it with Archmage's Charm, then player 0 does with another, so it is back under its first controller before combat damage, but it left combat: the Grizzly Bears deals it no damage.
func TestRule506_4c_AnAttackedPlaneswalkerThatChangedControllersIsNotAttackedWhenItComesBack(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, gristCard())
	bears, walker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), putTransformedWalker(g, 0, grist, 3)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	mustPass(t, g, 1) // player 1, who attacked, passes priority to player 2
	gainControlWithCharm(t, g, 2, walker)
	resolveStack(t, g)
	for p, ok := engine.PriorityPlayer(g); ok && p != 0; p, ok = engine.PriorityPlayer(g) {
		mustPass(t, g, g.WaitsOn().Player) // until player 0 has priority: the step ends only when all pass in a row
	}
	gainControlWithCharm(t, g, 0, walker)
	resolveStack(t, g)
	if !controls(g, 0, walker) {
		t.Fatalf("Permanents(0) = %q, want Grist, the Plague Swarm back under its first controller", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 3 {
		t.Errorf("loyalty counters on Grist, the Plague Swarm = %d, want 3: it left combat, so it isn't attacked when it comes back", got)
	}
}

// becomeAgain has an effect later than [becomeTreasure]'s give the permanent the type line it has, so that it is a creature, or a planeswalker, again.
func becomeAgain(g *engine.Game, id model.ObjectID, types model.TypeLine) {
	engine.Create(g, id, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.SetTypes{Types: types}}})
}

// TestRule506_4_ABlockerThatStoppedBeingACreatureStaysOutOfCombatWhenItIsOneAgain checks 506.4, 510.1d: the Typhoid Rats blocking the Grizzly Bears stops being a creature, then is one
// again before combat damage, but it left combat: it deals no combat damage, so deathtouch doesn't destroy the Grizzly Bears.
func TestRule506_4_ABlockerThatStoppedBeingACreatureStaysOutOfCombatWhenItIsOneAgain(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: rats, Attacker: bears})
	engine.Create(g, rats, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{rats}, Mods: []model.Mod{model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact)}}}})
	becomeAgain(g, rats, model.TypeLine{Types: model.NewTypeSet(model.CardTypeCreature)})
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears alive: the blocker left combat and dealt no combat damage", permanentNames(g, 0))
	}
}

// TestRule506_4_AnAttackedPlaneswalkerThatStoppedBeingOneIsNotAttackedWhenItIsOneAgain checks 506.4, 506.4c, 510.1b: the Jace Beleren player 1 attacks stops being a planeswalker, then is one
// again before combat damage, but it left combat: the Grizzly Bears deals it no combat damage.
func TestRule506_4_AnAttackedPlaneswalkerThatStoppedBeingOneIsNotAttackedWhenItIsOneAgain(t *testing.T) {
	t.Parallel()

	g, bears, walker := attackJace(t, 5)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	engine.Create(g, walker, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact)}}}})
	becomeAgain(g, walker, model.TypeLine{Types: model.NewTypeSet(model.CardTypePlaneswalker)})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 5 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 5: it left combat, so it isn't attacked when it is a planeswalker again", got)
	}
}

// attackJaceAndBlockWithIt has player 1's two Grizzly Bears attack the Jace Beleren player 0 controls, which becomes a 3/3 creature in addition to being a planeswalker and blocks the second:
// it is both an attacked planeswalker and a blocking creature (506.4d).
func attackJaceAndBlockWithIt(t *testing.T) (g *engine.Game, blocked, walker model.ObjectID) {
	t.Helper()

	g, attacker, walker := attackJace(t, 5)
	blocked = engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 0, Planeswalker: walker}, model.Attack{Attacker: blocked, Defender: 0, Planeswalker: walker})
	engine.Create(g, walker, 0, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{
		model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)},
		model.SetPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 3})},
	}})
	passAll(t, g)
	mustDeclareBlockers(t, g, 0, model.Block{Blocker: walker, Attacker: blocked})
	return g, blocked, walker
}

// TestRule506_4d_ABlockingPlaneswalkerThatStopsBeingACreatureIsStillAttacked checks 506.4d, 510.1b: the Jace Beleren blocking one of the Grizzly Bears that attack it stops being a creature
// but is still a planeswalker, so it is still attacked: the other Grizzly Bears deals it 2 combat damage.
func TestRule506_4d_ABlockingPlaneswalkerThatStopsBeingACreatureIsStillAttacked(t *testing.T) {
	t.Parallel()

	g, _, walker := attackJaceAndBlockWithIt(t)
	becomeAgain(g, walker, model.TypeLine{Types: model.NewTypeSet(model.CardTypePlaneswalker)})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 3 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 3: it stopped being a creature but is still an attacked planeswalker", got)
	}
}

// TestRule506_4d_AnAttackedPlaneswalkerThatStopsBeingOneIsStillABlockingCreature checks 506.4d, 510.1d: the Jace Beleren blocking one of the Grizzly Bears that attack it stops being a
// planeswalker but is still a creature, so it is still a blocking creature: it deals its 3 combat damage to the Grizzly Bears it blocks.
func TestRule506_4d_AnAttackedPlaneswalkerThatStopsBeingOneIsStillABlockingCreature(t *testing.T) {
	t.Parallel()

	g, blocked, walker := attackJaceAndBlockWithIt(t)
	becomeAgain(g, walker, model.TypeLine{Types: model.NewTypeSet(model.CardTypeCreature)})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if controls(g, 1, blocked) {
		t.Errorf("Permanents(1) = %q, want the blocked Grizzly Bears dead: the blocker is still a creature in combat", permanentNames(g, 1))
	}
}
