package engine_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// commanderStart returns a start at player 0's precombat main phase of the third turn, between players of 40 life with a library each, whose commanders are Atraxa
// for player 0 and Jin-Gitaxias for player 1, which the start lists nowhere.
func commanderStart() engine.Start {
	return engine.Start{Turn: 3, Active: 0, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
		{Life: 40, Library: engine.NewLibrary("Island"), Commanders: []engine.Commander{{Card: atraxa}}},
		{Life: 40, Library: engine.NewLibrary("Island"), Commanders: []engine.Commander{{Card: "Jin-Gitaxias, Core Augur"}}},
	}}
}

// TestRule903_6_AStartsCommanderListedNowhereIsInTheCommandZone checks that a commander a start lists in no zone is in its owner's command zone (903.6),
// as the game's last objects, by player in turn order.
func TestRule903_6_AStartsCommanderListedNowhereIsInTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Format: model.FormatCommander}, commanderStart())

	if got := g.CommandZone(0); !cmp.Equal(got, []model.ObjectID{3}) {
		t.Errorf("CommandZone(0) = %v, want [3]", got)
	}
	if got := g.CommandZone(1); !cmp.Equal(got, []model.ObjectID{4}) {
		t.Errorf("CommandZone(1) = %v, want [4]", got)
	}
	if o, _ := g.Object(3); !o.Commander || o.Name != atraxa {
		t.Errorf("Object(3) = %q, commander %t, want the commander Atraxa", o.Name, o.Commander)
	}
}

// TestRule903_8_AStartsCommanderTax checks that a commander a start says was cast from the command zone twice costs {4} more (903.8).
func TestRule903_8_AStartsCommanderTax(t *testing.T) {
	t.Parallel()

	start := commanderStart()
	start.Players[0].Commanders[0].Casts = 2
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander}, start)

	cost, err := g.CastCost(0, g.CommandZone(0)[0], engine.CastChoices{})
	if err != nil {
		t.Fatalf("CastCost(Atraxa) returned unexpected error: %v", err)
	}
	if got := cost.Cost.Mana.Generic; got != 4 {
		t.Errorf("CastCost(Atraxa) generic = %d, want 4", got)
	}
}

// TestRule903_3_AStartsCommanderIsTheCardWhereverItIs checks that a commander a start lists in a zone is that card (903.3), not one more in the command zone.
func TestRule903_3_AStartsCommanderIsTheCardWhereverItIs(t *testing.T) {
	t.Parallel()

	start := commanderStart()
	start.Battlefield = []engine.Permanent{{Card: atraxa, Owner: 0, EnteredUnder: 0}}
	start.Players[1].Hand = []string{"Jin-Gitaxias, Core Augur"}
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander}, start)

	if o, _ := g.Object(1); !o.Commander {
		t.Errorf("Object(Atraxa on the battlefield).Commander = false, want true")
	}
	if o, _ := g.Object(g.Hand(1)[0]); !o.Commander {
		t.Errorf("Object(Jin-Gitaxias in hand).Commander = false, want true")
	}
	if got := len(g.CommandZone(0)) + len(g.CommandZone(1)); got != 0 {
		t.Errorf("cards in the command zones = %d, want 0", got)
	}
}

// TestRule903_9a_AStartsCommanderInTheGraveyardStaysThere checks that a commander a start lists in a graveyard is one its owner chose to leave there (903.9a):
// the state-based action doesn't offer to put it into the command zone, from the graveyard or from exile.
func TestRule903_9a_AStartsCommanderInTheGraveyardStaysThere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		place func(*engine.PlayerStart)
	}{
		{name: "graveyard", place: func(p *engine.PlayerStart) { p.Graveyard = []string{atraxa} }},
		{name: "exile", place: func(p *engine.PlayerStart) { p.Exile = []string{atraxa} }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start := commanderStart()
			tc.place(&start.Players[0])
			chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action == model.ActionReturnToCommandZone {
					return []int{0}
				}
				return nil
			}}
			g := mustStartAt(t, engine.Config{Format: model.FormatCommander, Chooser: chooser}, start)

			if got := g.CommandZone(0); len(got) != 0 {
				t.Errorf("CommandZone(0) = %v, want none: Atraxa was left where it is, and isn't offered again", names(g, got))
			}
		})
	}
}

// TestRule903_3_AStartsCommanderIsACardItsOwnerOwns checks that a player's commander is a card they own, not a token (903.3, 111.1): a token copy of Atraxa that player 0
// controls and player 1's Atraxa in hand aren't player 0's commander, which is in their command zone.
func TestRule903_3_AStartsCommanderIsACardItsOwnerOwns(t *testing.T) {
	t.Parallel()

	start := commanderStart()
	start.Battlefield = []engine.Permanent{{Card: atraxa, Owner: 0, EnteredUnder: 0, Token: true}}
	start.Players[1].Hand = []string{atraxa}
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander}, start)

	if got := len(g.CommandZone(0)); got != 1 {
		t.Errorf("len(CommandZone(0)) = %d, want 1", got)
	}
	if o, _ := g.Object(1); o.Commander {
		t.Errorf("Object(token Atraxa).Commander = true, want false")
	}
	if o, _ := g.Object(g.Hand(1)[0]); o.Commander {
		t.Errorf("Object(player 1's Atraxa).Commander = true, want false")
	}
}

// TestRule903_10a_AStartsCommanderDamage checks that the combat damage a start says a commander has dealt a player counts (903.10a): 21 makes them lose in a Commander game
// (704.6c), and not in a Brawl game (903.12h).
func TestRule903_10a_AStartsCommanderDamage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		format model.Format
		lost   bool
	}{
		{name: "commander", format: model.FormatCommander, lost: true},
		{name: "brawl", format: model.FormatBrawl, lost: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start := commanderStart()
			start.Players[0].Commanders[0].CombatDamage = map[model.PlayerID]int{1: 21}
			g := mustStartAt(t, engine.Config{Format: tc.format}, start)

			if got := g.CommanderDamage(1, g.Commanders(0)[0]); got != 21 {
				t.Errorf("CommanderDamage(1, Atraxa) = %d, want 21", got)
			}
			if got := g.HasLost(1); got != tc.lost {
				t.Errorf("HasLost(1) = %t, want %t", got, tc.lost)
			}
		})
	}
}

// TestNewGameAtComesToTheSameGameFromNoCommanderDamage checks that a start saying a commander dealt a player 0 combat damage comes to the game
// of a start that says nothing (903.10a, #248): the same fingerprint.
func TestNewGameAtComesToTheSameGameFromNoCommanderDamage(t *testing.T) {
	t.Parallel()

	start := commanderStart()
	start.Players[0].Commanders[0].CombatDamage = map[model.PlayerID]int{1: 0}

	a, b := mustStartAt(t, engine.Config{Format: model.FormatCommander}, start), mustStartAt(t, engine.Config{Format: model.FormatCommander}, commanderStart())

	if a.Fingerprint() != b.Fingerprint() {
		t.Errorf("Fingerprint() of a start with 0 commander damage =\n%v\nwant that of one with none\n%v", a.Fingerprint(), b.Fingerprint())
	}
}

// TestNewGameAtRefusesACommanderThatCantBe checks that NewGameAt refuses a commander whose fields break their docs (#248).
func TestNewGameAtRefusesACommanderThatCantBe(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*engine.Start)
	}{
		{name: "listed_twice", mutate: func(s *engine.Start) { s.Players[0].Hand, s.Players[0].Graveyard = []string{atraxa}, []string{atraxa} }},
		{name: "negative_casts", mutate: func(s *engine.Start) { s.Players[0].Commanders[0].Casts = -1 }},
		{name: "damage_to_no_player", mutate: func(s *engine.Start) { s.Players[0].Commanders[0].CombatDamage = map[model.PlayerID]int{2: 1} }},
		{name: "negative_damage", mutate: func(s *engine.Start) { s.Players[0].Commanders[0].CombatDamage = map[model.PlayerID]int{1: -1} }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start := commanderStart()
			tc.mutate(&start)
			if _, err := engine.NewGameAt(engine.Config{Format: model.FormatCommander, Catalog: mustCatalog(t)}, start); err == nil {
				t.Errorf("NewGameAt(%+v) error = nil, want a refusal", start)
			}
		})
	}
}

// TestNewGameAtChecksTheCommanders checks that NewGameAt refuses what [engine.CheckCommanders] refuses of a player's commanders, with its sentinel (#248).
func TestNewGameAtChecksTheCommanders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		format  model.Format
		mutate  func(*engine.Start)
		wantErr error
	}{
		{name: "commanders_in_a_game_without", format: model.FormatNoCommander, mutate: func(*engine.Start) {}, wantErr: engine.ErrCommandersNotAllowed},
		{name: "no_commander", format: model.FormatCommander, mutate: func(s *engine.Start) { s.Players[1].Commanders = nil }, wantErr: engine.ErrWrongCommanderCount},
		{name: "unknown_commander", format: model.FormatCommander, mutate: func(s *engine.Start) { s.Players[1].Commanders[0].Card = "Nonesuch" }, wantErr: engine.ErrUnknownCard},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start := commanderStart()
			tc.mutate(&start)
			if _, err := engine.NewGameAt(engine.Config{Format: tc.format, Catalog: mustCatalog(t)}, start); !errors.Is(err, tc.wantErr) {
				t.Errorf("NewGameAt(%+v) error = %v, want %v", start, err, tc.wantErr)
			}
		})
	}
}
