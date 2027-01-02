package engine_test

// Melira, Sylvok Outcast: "You can't get poison counters. Creatures you control can't have -1/-1 counters put on them. Creatures your opponents control lose infect." (122.1, 122.6)

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const melira = "Melira, Sylvok Outcast"

// permanentOf is a permanent of the named card that a test puts onto the battlefield under the player's control.
type permanentOf struct {
	player model.PlayerID
	name   string
}

// TestRule122_1_MeliraKeepsItsControllerFromGettingPoisonCounters checks 122.1, 101.2, 702.164c and Melira's ruling of 2011-06-01: Pestilent Syphoner's toxic gives player 1,
// who controls Melira, no poison counter, even with player 0's Vorinclex, whose replacement effect has nothing to double (614.1a); the three poison counters player 1 had stay,
// and they still lose the life of its combat damage (120.3a). Without Melira, they get one, or two under Vorinclex.
func TestRule122_1_MeliraKeepsItsControllerFromGettingPoisonCounters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		permanents []permanentOf
		want       int
	}{
		{name: "Melira", permanents: []permanentOf{{1, melira}}, want: 3},
		{name: "Melira_under_Vorinclex", permanents: []permanentOf{{1, melira}, {0, vorinclex}}, want: 3},
		{name: "no_Melira", want: 4},
		{name: "no_Melira_under_Vorinclex", permanents: []permanentOf{{0, vorinclex}}, want: 5},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.GivePoisonCounters(g, 1, 3)
			for _, p := range tc.permanents {
				engine.PutOntoBattlefield(g, p.player, p.name)
			}
			syphoner := engine.PutOntoBattlefield(g, 0, "Pestilent Syphoner")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: syphoner, Defender: 1})
			mustPassUntil(t, g, 1, model.StepEndOfCombat)

			if got := g.PoisonCounters(1); got != tc.want {
				t.Errorf("PoisonCounters(1) = %d, want %d", got, tc.want)
			}
			if got, want := g.Life(1), 40-g.Power(syphoner); got != want {
				t.Errorf("Life(1) = %d, want %d", got, want)
			}
		})
	}
}

// TestRule122_6_MeliraKeepsMinusOneCountersOffTheCreaturesItsControllerControls checks 122.6, 101.2: Contagion Engine's enters ability, which targets player 1, puts no -1/-1 counter
// on Hill Giant when player 1 controls Melira, even with player 0's Vorinclex, and the -1/-1 counter Hill Giant had stays; when another player controls Melira, Hill Giant gets one.
func TestRule122_6_MeliraKeepsMinusOneCountersOffTheCreaturesItsControllerControls(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		permanents []permanentOf
		want       int
	}{
		{name: "Melira_of_the_targeted_player", permanents: []permanentOf{{1, melira}}, want: 1},
		{name: "Melira_of_the_targeted_player_under_Vorinclex", permanents: []permanentOf{{1, melira}, {0, vorinclex}}, want: 1},
		{name: "Melira_of_another_player", permanents: []permanentOf{{2, melira}}, want: 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
			engine.PutCounters(g, giant, model.CounterKindMinusOneMinusOne, 1)
			for _, p := range tc.permanents {
				engine.PutOntoBattlefield(g, p.player, p.name)
			}
			mustContagionEngineWeakensPlayer1(t, g)

			if got := g.Counters(giant, model.CounterKindMinusOneMinusOne); got != tc.want {
				t.Errorf("Counters(Hill Giant, -1/-1) = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestRule613_1f_MeliraMakesTheCreaturesItsControllersOpponentsControlLoseInfect checks 613.1f, 702.90b: Glistener Elf of player 0 loses infect while player 1 controls Melira,
// so its combat damage to player 1 makes them lose 1 life rather than give them a poison counter; player 1's own Glistener Elf keeps infect.
func TestRule613_1f_MeliraMakesTheCreaturesItsControllersOpponentsControlLoseInfect(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, melira)
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")
	own := engine.PutOntoBattlefield(g, 1, "Glistener Elf")
	if engine.HasKeyword(g, elf, model.KeywordInfect) || !engine.HasKeyword(g, own, model.KeywordInfect) {
		t.Fatalf("HasKeyword(infect) = %t for player 0's Glistener Elf and %t for player 1's, want false and true",
			engine.HasKeyword(g, elf, model.KeywordInfect), engine.HasKeyword(g, own, model.KeywordInfect))
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: elf, Defender: 1})
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.PoisonCounters(1); got != 0 {
		t.Errorf("PoisonCounters(1) = %d, want 0", got)
	}
	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
}

// TestRule122_1_MeliraKeepsItsControllerFromGettingOnlyPoisonCounters checks 122.1: under Melira, Sylvok Outcast, whose controller can't get poison counters, they still get counters
// of another kind (slime, which has no rule of its own).
func TestRule122_1_MeliraKeepsItsControllerFromGettingOnlyPoisonCounters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, melira)
	engine.GetCounters(g, 1, model.CounterKindPoison, 1)
	engine.GetCounters(g, 1, model.CounterKindSlime, 2)

	player, _ := g.Player(1)
	if got := player.Counters.Of(model.CounterKindPoison); got != 0 {
		t.Errorf("Player(1).Counters.Of(poison) = %d, want 0", got)
	}
	if got := player.Counters.Of(model.CounterKindSlime); got != 2 {
		t.Errorf("Player(1).Counters.Of(slime) = %d, want 2", got)
	}
}

// TestRule614_17b_ACostThatPutsCountersCantBePaidWhenNoneCanBePut checks 614.17b, 601.2h and Solemnity's ruling of 2017-07-14: Devoted Druid's "Put a -1/-1 counter on this creature: Untap
// this creature" can't be activated under Melira, Sylvok Outcast of its controller, which has no -1/-1 counter put on it: the game is as it was.
func TestRule614_17b_ACostThatPutsCountersCantBePaidWhenNoneCanBePut(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, melira)
	druid := engine.PutOntoBattlefield(g, 0, "Devoted Druid")
	mustTapForMana(t, g, 0, druid)

	if err := g.ActivateAbility(0, druid, devotedDruidUntaps, engine.CastChoices{}); !errors.Is(err, engine.ErrCantPutCounters) {
		t.Fatalf("ActivateAbility(0, Devoted Druid) under Melira error = %v, want %v", err, engine.ErrCantPutCounters)
	}
	if tapped, _ := g.IsTapped(druid); !tapped {
		t.Error("IsTapped(Devoted Druid) = false after a refused activation, want it still tapped")
	}
	if got := g.Counters(druid, model.CounterKindMinusOneMinusOne); got != 0 {
		t.Errorf("Counters(Devoted Druid, -1/-1) = %d after a refused activation, want 0", got)
	}
}

// TestRule606_4_DevotedDruidUntapsItselfByPuttingACounterOnItself checks 606.4: Devoted Druid's ability untaps it, and puts a -1/-1 counter on it as its cost,
// without Melira, Sylvok Outcast or under that of an opponent, whose creatures it doesn't keep counters off.
func TestRule606_4_DevotedDruidUntapsItselfByPuttingACounterOnItself(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		permanents []permanentOf
	}{
		{name: "without_Melira"},
		{name: "under_Melira_of_an_opponent", permanents: []permanentOf{{1, melira}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			for _, p := range tc.permanents {
				engine.PutOntoBattlefield(g, p.player, p.name)
			}
			druid := engine.PutOntoBattlefield(g, 0, "Devoted Druid")
			mustTapForMana(t, g, 0, druid)

			if err := g.ActivateAbility(0, druid, devotedDruidUntaps, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility(0, Devoted Druid) returned unexpected error: %v", err)
			}
			passAll(t, g) // the ability resolves
			if tapped, _ := g.IsTapped(druid); tapped {
				t.Error("IsTapped(Devoted Druid) = true after its ability resolved, want it untapped")
			}
			if got := g.Counters(druid, model.CounterKindMinusOneMinusOne); got != 1 {
				t.Errorf("Counters(Devoted Druid, -1/-1) = %d, want 1", got)
			}
		})
	}
}

// devotedDruidUntaps is the index of Devoted Druid's second ability, after its mana ability.
const devotedDruidUntaps = 1
