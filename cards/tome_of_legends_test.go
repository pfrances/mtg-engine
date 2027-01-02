package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// tomeStart is player 0's main phase in a game of Commander, Tobias Andrion being their commander, with the permanents.
func tomeStart(permanents ...engine.Permanent) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 40, Library: engine.NewLibrary("Island"), Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
			{Life: 40, Library: engine.NewLibrary("Island"), Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
		},
		Battlefield: permanents,
	}
}

// TestTomeOfLegendsGetsAPageCounterAsItEntersAndAsYourCommanderEnters checks "This artifact enters with a page counter on it." and "Whenever your commander
// enters or attacks, put a page counter on this artifact.".
func TestTomeOfLegendsGetsAPageCounterAsItEntersAndAsYourCommanderEnters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		card  string
		pages int
	}{
		{name: "your_commander", card: "Tobias Andrion", pages: 2},
		{name: "another_creature", card: "Grizzly Bears", pages: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := tomeStart(append(permanentsNamed("Plains", "Island", "Forest", "Plains", "Island"), permanentsNamed("Forest", "Forest")...)...)
			s.Players[0].Hand = []string{"Tome of Legends", tc.card}
			g := mustGameOfFormatAt(t, model.FormatCommander, leavingCommandersWhereTheyGo{}, s)

			mustCastFromHandAndResolve(t, g)
			mustCastFromHandAndResolve(t, g)

			if got := mustPermanentNamed(t, g, 0, "Tome of Legends").Counters.Of(model.CounterKindPage); got != tc.pages {
				t.Errorf("page counters = %d, want %d", got, tc.pages)
			}
		})
	}
}

// TestTomeOfLegendsGetsAPageCounterAsYourCommanderAttacks checks "your commander ... attacks": the one you own, whoever attacks with it (903.3).
func TestTomeOfLegendsGetsAPageCounterAsYourCommanderAttacks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		attacker engine.Permanent
		player   model.PlayerID
		pages    int
	}{
		{name: "yours", attacker: engine.Permanent{Card: "Tobias Andrion"}, pages: 1},
		{name: "yours_under_an_opponents_control", attacker: engine.Permanent{Card: "Tobias Andrion", EnteredUnder: 1}, player: 1, pages: 1},
		{name: "an_opponents", attacker: engine.Permanent{Card: "Tobias Andrion", Owner: 1, EnteredUnder: 1}, player: 1},
		{name: "another_creature", attacker: engine.Permanent{Card: "Grizzly Bears"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := tomeStart(engine.Permanent{Card: "Tome of Legends"}, tc.attacker)
			s.Active, s.Step = tc.player, model.StepDeclareAttackers
			g := mustGameOfFormatAt(t, model.FormatCommander, leavingCommandersWhereTheyGo{}, s)

			mustDeclareAttackersOf(t, g, tc.player, model.Attack{Attacker: g.Permanents(tc.player)[len(g.Permanents(tc.player))-1], Defender: 1 - tc.player})
			passRound(t, g)
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, 0, "Tome of Legends").Counters.Of(model.CounterKindPage); got != tc.pages {
				t.Errorf("page counters = %d, want %d", got, tc.pages)
			}
		})
	}
}

// TestTomeOfLegendsDrawsByRemovingAPageCounter checks "{1}, {T}, Remove a page counter from this artifact: Draw a card.".
func TestTomeOfLegendsDrawsByRemovingAPageCounter(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, engine.Permanent{Card: "Tome of Legends", Counters: model.CountersOf(model.CounterKindPage, 1)}, engine.Permanent{Card: "Island"}))

	mustActivateAndResolve(t, g, "Tome of Legends", 3)

	if got := mustPermanentNamed(t, g, 0, "Tome of Legends").Counters.Of(model.CounterKindPage); got != 0 || handSize(g) != 1 {
		t.Errorf("page counters = %d and hand = %d, want 0 and 1", got, handSize(g))
	}
}

// TestTomeOfLegendsCantDrawTapped checks the {T} of the cost.
func TestTomeOfLegendsCantDrawTapped(t *testing.T) {
	t.Parallel()

	tome := engine.Permanent{Card: "Tome of Legends", Counters: model.CountersOf(model.CounterKindPage, 1), Tapped: true}
	g := mustGameAt(t, mainPhase(nil, tome, engine.Permanent{Card: "Island"}))

	assertCantActivate(t, g, "Tome of Legends", 3, engine.CastChoices{})
}

// TestTomeOfLegendsCantDrawWithoutAPageCounter checks that the counter is part of the cost.
func TestTomeOfLegendsCantDrawWithoutAPageCounter(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Tome of Legends", "Island")...))

	assertCantActivate(t, g, "Tome of Legends", 3, engine.CastChoices{})
}
