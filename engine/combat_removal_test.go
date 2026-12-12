package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// becomeTreasure has the effect of Vraska, Betrayal's Sting's -2 (613.1d, 613.1f) change the permanent, as player 1's: a Treasure artifact that has lost its other types and abilities.
func becomeTreasure(g *engine.Game, id engine.ObjectID) {
	engine.Create(g, id, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{
		model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Treasure")}},
		model.LoseAll{},
	}})
}

// TestRule506_4_AnAttackerThatStopsBeingACreatureIsRemovedFromCombat checks 506.4, 508.8, 613.1d: the Grizzly Bears player 0 attacks with becomes a Treasure artifact before blockers are
// declared, so it stops being an attacking creature and the declare blockers step is skipped, as it is when nothing attacks.
func TestRule506_4_AnAttackerThatStopsBeingACreatureIsRemovedFromCombat(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1})
	becomeTreasure(g, bears)
	passAll(g)

	if got := g.Step(); got != engine.StepEndOfCombat {
		t.Errorf("Step() = %v, want the end of combat step: the declare blockers step is skipped, as nothing attacks", got)
	}
}

// TestRule506_4c_AnAttackedPlaneswalkerThatChangedControllersIsNotAttackedWhenItComesBack checks 506.4c, 510.1b: player 1 attacks the Grist, the Plague Swarm player 0 controls; player 2 gains control
// of it with Archmage's Charm, then player 0 does with another, so it is back under its first controller before combat damage, but it left combat: the Grizzly Bears deals it no damage.
func TestRule506_4c_AnAttackedPlaneswalkerThatChangedControllersIsNotAttackedWhenItComesBack(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, gristCard())
	bears, walker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), putTransformedWalker(g, 0, grist, 3)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	g.PassPriority() // player 1, who attacked, passes priority to player 2
	stealWithCharm(t, g, 2, walker)
	resolveStack(t, g)
	for p, ok := g.PriorityPlayer(); ok && p != 0; p, ok = g.PriorityPlayer() {
		g.PassPriority() // until player 0 has priority: the step ends only when all pass in a row
	}
	stealWithCharm(t, g, 0, walker)
	resolveStack(t, g)
	if !controls(g, 0, walker) {
		t.Fatalf("Permanents(0) = %q, want Grist, the Plague Swarm back under its first controller", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 3 {
		t.Errorf("loyalty counters on Grist, the Plague Swarm = %d, want 3: it left combat, so it isn't attacked when it comes back", got)
	}
}
