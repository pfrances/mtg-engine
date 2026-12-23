package engine_test

// Royal Trooper, a 2/2: "Whenever this creature blocks, it gets +2/+2 until end of turn." Loyal Sentry: "When this creature blocks a creature, destroy that creature and this creature."
// Somberwald Alpha, a 3/2: "Whenever a creature you control becomes blocked, it gets +1/+1 until end of turn." Gloom Sower: "Whenever this creature becomes blocked by a creature,
// that creature's controller loses 2 life and you gain 2 life."
// Serra Inquisitors, a 3/3: "Whenever this creature blocks or becomes blocked by one or more black creatures, this creature gets +2/+0 until end of turn." Typhoid Rats is black.

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	royalTrooper = "Royal Trooper"
	loyalSentry  = "Loyal Sentry"
	alpha        = "Somberwald Alpha"
	gloomSower   = "Gloom Sower"
	inquisitors  = "Serra Inquisitors"
)

func TestRule509_3a_AnAbilityOfACreatureThatBlocksTriggersAsItIsDeclaredAsABlocker(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears"}, []string{royalTrooper, royalTrooper})

	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d, for the one Trooper that blocks", got, want)
	}
	resolveStack(t, g)
	for i, want := range []int{4, 2} {
		if o, _ := g.Object(blockers[i]); o.Power != want {
			t.Errorf("power of Trooper %d = %d, want %d", i, o.Power, want)
		}
	}
}

func TestRule509_3b_AnAbilityOfACreatureThatBlocksACreatureIsAboutTheCreatureItBlocks(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Hill Giant", "Grizzly Bears"}, []string{loyalSentry})

	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	resolveStack(t, g)

	if got, want := permanentNames(g, 0), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
	if got := permanentNames(g, 1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want none", got)
	}
}

func TestRule800_4a_TheBlocksDeclaredTriggerAsTheLastDefendingPlayerAwaitedConcedes(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears"}, {Card: "Hill Giant"},
			{Card: royalTrooper, Owner: 1, EnteredUnder: 1}, {Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2},
		},
	})
	mustReachDeclareAttackers(t, g)
	attackers := g.Permanents(0)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: attackers[0], Defender: 1}, engine.Attack{Attacker: attackers[1], Defender: 2})
	passAll(g)
	trooper := g.Permanents(1)[0]
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: trooper, Attacker: attackers[0]})

	mustConcede(t, g, 2)

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d, for the Trooper that blocks", got, want)
	}
	resolveStack(t, g)
	if o, _ := g.Object(trooper); o.Power != 4 {
		t.Errorf("power of Royal Trooper = %d, want 4", o.Power)
	}
}

func TestRule509_3c_AnAbilityOfACreatureThatBecomesBlockedTriggersOnceHoweverManyCreaturesBlockIt(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears", "Hill Giant", alpha}, []string{"Grizzly Bears", "Grizzly Bears"})

	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blockers[0], Attacker: attackers[0]}, engine.Block{Blocker: blockers[1], Attacker: attackers[0]})

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d, for the one attacker that became blocked", got, want)
	}
	resolveStack(t, g)
	for i, want := range []int{3, 3, 3} {
		if o, _ := g.Object(attackers[i]); o.Power != want {
			t.Errorf("power of attacker %d = %d, want %d", i, o.Power, want)
		}
	}
}

func TestRule509_3d_AnAbilityOfACreatureThatBecomesBlockedByACreatureTriggersForEachBlocker(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{gloomSower}, []string{"Grizzly Bears", "Grizzly Bears"})

	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blockers[0], Attacker: attackers[0]}, engine.Block{Blocker: blockers[1], Attacker: attackers[0]})

	if got, want := len(g.Stack()), 2; got != want {
		t.Fatalf("len(Stack()) = %d, want %d, one for each blocker", got, want)
	}
	resolveStack(t, g)
	if got, want := []int{g.Life(0), g.Life(1)}, []int{24, 16}; !slices.Equal(got, want) {
		t.Errorf("life totals = %v, want %v", got, want)
	}
}

func TestRule509_3e_AnAbilityAboutOneOrMoreBlockersTriggersOnceHoweverManyThereAre(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{inquisitors}, []string{"Typhoid Rats", "Typhoid Rats"})

	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blockers[0], Attacker: attackers[0]}, engine.Block{Blocker: blockers[1], Attacker: attackers[0]})

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d", got, want)
	}
	resolveStack(t, g)
	if o, _ := g.Object(attackers[0]); o.Power != 5 {
		t.Errorf("power of Serra Inquisitors = %d, want 5", o.Power)
	}
}

func TestRule509_3e_AnAbilityOfACreatureThatBlocksOrBecomesBlockedTriggersAsItBlocks(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Typhoid Rats"}, []string{inquisitors})

	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	resolveStack(t, g)

	if o, _ := g.Object(blockers[0]); o.Power != 5 {
		t.Errorf("power of Serra Inquisitors = %d, want 5", o.Power)
	}
}

func TestRule509_3f_AnAbilityAboutABlockerWithACharacteristicDoesntTriggerForOneWithout(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{inquisitors}, []string{"Grizzly Bears"})

	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q, want none for a green blocker", names(g, got))
	}
}

// mustAttackedGame is a game in which player 0's creatures, stated first, have attacked player 1, who has creatures of their own, up to the declare blockers step.
func mustAttackedGame(t *testing.T, attackers, blockers []string) (g *engine.Game, attacking, defending []model.ObjectID) {
	t.Helper()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}}
	for _, name := range attackers {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	for _, name := range blockers {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1})
	}
	g = mustStartAt(t, engine.Config{}, s)
	mustReachDeclareAttackers(t, g)
	attacking, defending = g.Permanents(0), g.Permanents(1)
	attacks := make([]engine.Attack, len(attacking))
	for i, id := range attacking {
		attacks[i] = engine.Attack{Attacker: id, Defender: 1}
	}
	mustDeclareAttackers(t, g, attacks...)
	passAll(g)
	return g, attacking, defending
}
