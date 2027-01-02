package cards_test

import (
	"maps"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLoveOnTheBattlefieldRewardsAnAttackOfTwoCreatures checks "Whenever you attack with exactly two creatures, those creatures gain first strike until end of turn,
// then draw a card. Whenever either of those creatures deals combat damage to a player this combat, put a +1/+1 counter on it.".
func TestLoveOnTheBattlefieldRewardsAnAttackOfTwoCreatures(t *testing.T) {
	t.Parallel()

	g := loveGame(t, []string{"Grizzly Bears", "Hill Giant", "Glistener Elf"})

	mustAttackPlayerOneWith(t, g, "Grizzly Bears", "Hill Giant")

	var firstStrike []string
	for _, id := range g.Permanents(0) {
		if o := mustPermanent(t, g, id); o.Keywords.Has(model.KeywordFirstStrike) {
			firstStrike = append(firstStrike, o.Name)
		}
	}
	if !slices.Equal(firstStrike, []string{"Grizzly Bears", "Hill Giant"}) || len(g.Hand(0)) != 1 {
		t.Fatalf("first strike: %q, Hand(0) = %d cards, want the two attackers and one card drawn", firstStrike, len(g.Hand(0)))
	}
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	want := map[string]int{"Grizzly Bears": 1, "Hill Giant": 1, "Glistener Elf": 0}
	if got := plusOneCounters(t, g, "Grizzly Bears", "Hill Giant", "Glistener Elf"); !maps.Equal(got, want) {
		t.Errorf("+1/+1 counters = %v, want %v", got, want)
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords; got.Has(model.KeywordFirstStrike) {
		t.Errorf("Grizzly Bears has %v on the next turn, want no first strike", got)
	}
}

// TestLoveOnTheBattlefieldNeedsExactlyTwoAttackersOfYours checks "Whenever you attack with exactly two creatures": not one, three, nor an opponent's two.
func TestLoveOnTheBattlefieldNeedsExactlyTwoAttackersOfYours(t *testing.T) {
	t.Parallel()

	for _, attackers := range [][]string{{"Grizzly Bears"}, {"Grizzly Bears", "Hill Giant", "Glistener Elf"}} {
		g := loveGame(t, []string{"Grizzly Bears", "Hill Giant", "Glistener Elf"})

		mustAttackPlayerOneWith(t, g, attackers...)
		mustPassTo(t, g, 3, model.StepPostcombatMain)

		if got := mustPermanentNamed(t, g, 0, "Grizzly Bears"); got.Keywords.Has(model.KeywordFirstStrike) || got.Counters.Of(model.CounterKindPlusOnePlusOne) != 0 || len(g.Hand(0)) != 0 {
			t.Errorf("attacking with %q: first strike, counters or a card drawn, want nothing", attackers)
		}
	}

	g := loveGame(t, nil, "Grizzly Bears", "Hill Giant")
	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	attacks := make([]model.Attack, 2)
	for i, id := range g.Permanents(1) {
		attacks[i] = model.Attack{Attacker: id}
	}
	mustDeclareAttackersOf(t, g, 1, attacks...)

	if got := len(g.Stack()); got != 0 {
		t.Errorf("the stack holds %d abilities as an opponent attacks with two creatures, want none", got)
	}
}

// TestLoveOnTheBattlefieldLastsThatCombatOnly checks "this combat" (603.7b): in a later combat phase of the turn, the creatures' damage puts no counter.
func TestLoveOnTheBattlefieldLastsThatCombatOnly(t *testing.T) {
	t.Parallel()

	g := loveGame(t, []string{"Grizzly Bears", "Hill Giant", "Aggravated Assault", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain"})
	mustAttackPlayerOneWith(t, g, "Grizzly Bears", "Hill Giant")
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	mustActivateAssault(t, g)

	mustAttackPlayerOneWith(t, g, "Grizzly Bears")
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got := mustPlayer(t, g, 1).Life; got != 12 {
		t.Fatalf("player 1 is at %d life, want 12: Grizzly Bears attacked again", got)
	}
	want := map[string]int{"Grizzly Bears": 1, "Hill Giant": 1}
	if got := plusOneCounters(t, g, "Grizzly Bears", "Hill Giant"); !maps.Equal(got, want) {
		t.Errorf("+1/+1 counters = %v, want %v", got, want)
	}
}

// TestLoveOnTheBattlefieldRewardsOnlyThoseCreatures checks "either of those creatures": the tokens Rite of Ascension creates attacking deal damage for no counter.
func TestLoveOnTheBattlefieldRewardsOnlyThoseCreatures(t *testing.T) {
	t.Parallel()

	g := loveGame(t, []string{"Grizzly Bears", "Hill Giant", "Rite of Ascension"})

	mustAttackPlayerOneWith(t, g, "Grizzly Bears", "Hill Giant")
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	want := map[string]int{"Grizzly Bears": 1, "Hill Giant": 1, "Klingon Warrior Token": 0}
	if got := plusOneCounters(t, g, "Grizzly Bears", "Hill Giant", "Klingon Warrior Token"); !maps.Equal(got, want) {
		t.Errorf("+1/+1 counters = %v, want %v", got, want)
	}
}

// TestLoveOnTheBattlefieldEndsWithACombatPhaseAnEffectEnds checks "this combat" as an effect ends the combat phase (725.2d): in the next one, the creatures'
// damage puts no counter.
func TestLoveOnTheBattlefieldEndsWithACombatPhaseAnEffectEnds(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Merciful Mandate"}, permanentsNamed("Love on the Battlefield", "Grizzly Bears", "Hill Giant", "Plains", "Plains",
		"Aggravated Assault", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...)
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest")
	g := mustGameAt(t, s)
	mustAttackPlayerOneWith(t, g, "Grizzly Bears", "Hill Giant")
	mustCastAndResolve(t, g, "Merciful Mandate")
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	mustActivateAssault(t, g)

	mustAttackPlayerOneWith(t, g, "Grizzly Bears")
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if life, counters := mustPlayer(t, g, 1).Life, plusOneCounters(t, g, "Grizzly Bears")["Grizzly Bears"]; life != 18 || counters != 0 {
		t.Errorf("player 1 is at %d life and Grizzly Bears has %d +1/+1 counters, want 18 and none: its damage is of another combat", life, counters)
	}
}

// TestLoveOnTheBattlefieldCountsAnAttackerOfAPlaneswalker checks "you attack with exactly two creatures": one attacking a planeswalker is one of them.
func TestLoveOnTheBattlefieldCountsAnAttackerOfAPlaneswalker(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(theirs("Liliana, the Last Hope"), "Love on the Battlefield", "Grizzly Bears", "Hill Giant")...)
	for i := range s.Battlefield {
		if s.Battlefield[i].Card == "Liliana, the Last Hope" {
			s.Battlefield[i].Counters = model.CountersOf(model.CounterKindLoyalty, 3)
		}
	}
	g := mustGameAt(t, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)

	mustDeclareAttackers(t, g,
		model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, Defender: 1},
		model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Hill Giant").ID, Defender: 1, Planeswalker: mustPermanentNamed(t, g, 1, "Liliana, the Last Hope").ID})

	if got := len(g.Stack()); got != 1 {
		t.Errorf("the stack holds %d abilities, want that of Love on the Battlefield", got)
	}
}

// loveGame is player 0's main phase with Love on the Battlefield and the other permanents of player 0, and those of player 1.
func loveGame(t *testing.T, mine []string, opposing ...string) *engine.Game {
	t.Helper()

	s := mainPhase(nil, with(theirs(opposing...), append([]string{"Love on the Battlefield"}, mine...)...)...)
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest")
	return mustGameAt(t, s)
}

// mustAttackPlayerOneWith has player 0, in the declare attackers step, attack player 1 with their permanents of the names, and everyone pass until the stack is empty.
func mustAttackPlayerOneWith(t *testing.T, g *engine.Game, creatures ...string) {
	t.Helper()

	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	attacks := make([]model.Attack, len(creatures))
	for i, name := range creatures {
		attacks[i] = model.Attack{Attacker: mustPermanentNamed(t, g, 0, name).ID, Defender: 1}
	}
	mustDeclareAttackers(t, g, attacks...)
	mustResolveStack(t, g)
}

// plusOneCounters returns the +1/+1 counters on player 0's permanents of the names, by name.
func plusOneCounters(t *testing.T, g *engine.Game, creatures ...string) map[string]int {
	t.Helper()

	counters := map[string]int{}
	for _, name := range creatures {
		counters[name] = mustPermanentNamed(t, g, 0, name).Counters.Of(model.CounterKindPlusOnePlusOne)
	}
	return counters
}
