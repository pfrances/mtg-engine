package engine_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestRule504_1_AStartAtTheDrawStepDrawsTheTopCard(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{Turn: 2, Active: 0, Step: model.StepDraw, Players: []engine.PlayerStart{
		{Life: 20, Library: engine.NewLibrary("Island", "Forest")},
		{Life: 20},
	}})

	if got := names(g, g.Hand(0)); !cmp.Equal(got, []string{"Forest"}) {
		t.Errorf("Hand(0) = %v, want [Forest]: the active player draws the top card of their library as the draw step begins", got)
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 || g.Step() != model.StepDraw {
		t.Errorf("PriorityPlayer() = %d, %t in step %v, want 0 in the draw step", p, ok, g.Step())
	}
}

// TestRule103_8a_AStartAtTheDrawStepOfTurnOne checks that the draw step of a start at turn 1 is skipped as the starting player's first is in a two-player game,
// and only then (103.8a, 103.8c).
func TestRule103_8a_AStartAtTheDrawStepOfTurnOne(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		players int
		turn    int
		want    int
	}{
		{name: "two_players_turn_1", players: 2, turn: 1, want: 0},
		{name: "two_players_turn_2", players: 2, turn: 2, want: 1},
		{name: "three_players_turn_1", players: 3, turn: 1, want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			players := make([]engine.PlayerStart, tc.players)
			for p := range players {
				players[p] = engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island")}
			}
			g := mustStartAt(t, engine.Config{}, engine.Start{Turn: tc.turn, Active: 0, Step: model.StepDraw, Players: players})

			if got := len(g.Hand(0)); got != tc.want {
				t.Errorf("len(Hand(0)) of a %d-player start at the draw step of turn %d = %d, want %d", tc.players, tc.turn, got, tc.want)
			}
		})
	}
}

// TestRule704_3_AStartsStateBasedActionsComeBeforeItsStep checks that a player a state-based action makes lose loses before the start's step begins (704.3),
// and that the game then ends without it (104.2a): the active player draws nothing.
func TestRule704_3_AStartsStateBasedActionsComeBeforeItsStep(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		loser engine.PlayerStart
	}{
		{name: "life_0_704_5a", loser: engine.PlayerStart{Life: 0}},
		{name: "life_below_0_704_5a", loser: engine.PlayerStart{Life: -3}},
		{name: "ten_poison_counters_704_5c", loser: engine.PlayerStart{Life: 20, Counters: model.CountersOf(model.CounterKindPoison, 10)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, engine.Start{Turn: 2, Active: 0, Step: model.StepDraw, Players: []engine.PlayerStart{
				{Life: 20, Library: engine.NewLibrary("Island")},
				tc.loser,
			}})

			if !g.HasLost(1) {
				t.Errorf("HasLost(1) = false, want true")
			}
			if w, ok := g.Winner(); !ok || w != 0 {
				t.Errorf("Winner() = %d, %t, want 0, true", w, ok)
			}
			if got := len(g.Hand(0)); got != 0 {
				t.Errorf("len(Hand(0)) = %d, want 0: the game ended before the draw step began", got)
			}
		})
	}
}

// TestRule800_4j_AStartWhoseActivePlayerLosesGoesOnWithoutThem checks that the turn of an active player who loses before a draw step begins, their turn begun at its untap step,
// goes on without them (800.4j): they draw nothing, and the next player in turn order receives priority.
func TestRule800_4j_AStartWhoseActivePlayerLosesGoesOnWithoutThem(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{Turn: 3, Active: 0, Step: model.StepDraw, Players: []engine.PlayerStart{
		{Life: 0, Library: engine.NewLibrary("Island")},
		{Life: 20, Library: engine.NewLibrary("Island")},
		{Life: 20, Library: engine.NewLibrary("Island")},
	}})

	if !g.HasLost(0) {
		t.Errorf("HasLost(0) = false, want true")
	}
	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("len(Hand(0)) = %d, want 0", got)
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 1 || g.Step() != model.StepDraw {
		t.Errorf("PriorityPlayer() = %d, %t in step %v, want 1 in the draw step", p, ok, g.Step())
	}
}

// TestRule800_4k_AStartWhoseActivePlayerLosesBeforeTheirTurnBegan checks that an active player who loses before an untap or upkeep step begins left the game before their turn began,
// which doesn't begin (800.4k): the next player's turn begins instead, numbered as the start's, and goes on to its upkeep.
func TestRule800_4k_AStartWhoseActivePlayerLosesBeforeTheirTurnBegan(t *testing.T) {
	t.Parallel()

	for _, step := range []model.Step{model.StepUntap, model.StepUpkeep} {
		t.Run(step.String(), func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, engine.Start{Turn: 4, Active: 0, Step: step, Players: []engine.PlayerStart{
				{Life: 0, Library: engine.NewLibrary("Island")},
				{Life: 20, Library: engine.NewLibrary("Island")},
				{Life: 20, Library: engine.NewLibrary("Island")},
			}})

			if !g.HasLost(0) {
				t.Errorf("HasLost(0) = false, want true")
			}
			if g.Turn() != 4 || g.ActivePlayer() != 1 {
				t.Errorf("Turn() = %d, ActivePlayer() = %d, want turn 4 of player 1", g.Turn(), g.ActivePlayer())
			}
			if p, ok := engine.PriorityPlayer(g); !ok || p != 1 || g.Step() != model.StepUpkeep {
				t.Errorf("PriorityPlayer() = %d, %t in step %v, want 1 in the upkeep", p, ok, g.Step())
			}
		})
	}
}

// TestNewGameAtListsTheZonesAsTheStartDoes checks that each zone of a start is read back in the order the start gives it (#248): a library and a graveyard from the bottom up,
// a hand as given, and exile by player in turn order.
func TestNewGameAtListsTheZonesAsTheStartDoes(t *testing.T) {
	t.Parallel()

	start := engine.Start{Turn: 3, Active: 1, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
		{Life: 20, Library: engine.NewLibrary("Island", "Forest", "Swamp"), Hand: []string{"Brainstorm", "Opt"}, Graveyard: []string{"Plains", "Mountain"}, Exile: []string{"Grizzly Bears"}},
		{Life: 7, Library: engine.NewLibrary("Llanowar Elves", "Forest"), Hand: []string{"Island"}, Graveyard: []string{"Humility"}, Exile: []string{"Opalescence", "Control Magic"}},
	}}

	g := mustStartAt(t, engine.Config{}, start)

	var got []engine.PlayerStart
	for p := range model.PlayerID(g.PlayerCount()) {
		var exile []string
		for _, id := range g.Exile() {
			if o, _ := g.Object(id); o.Owner == p {
				exile = append(exile, o.Name)
			}
		}
		got = append(got, engine.PlayerStart{Life: g.Life(p), Library: engine.NewLibrary(names(g, g.Library(p))...), Hand: names(g, g.Hand(p)), Graveyard: names(g, g.Graveyard(p)), Exile: exile})
	}
	if diff := cmp.Diff(start.Players, got, cmp.AllowUnexported(model.Counters{}, engine.Library{})); diff != "" {
		t.Errorf("the players of the game started at the start mismatch (-want +got):\n%s", diff)
	}
	if got := names(g, g.Exile()); !cmp.Equal(got, []string{"Grizzly Bears", "Opalescence", "Control Magic"}) {
		t.Errorf("Exile() = %v, want player 0's then player 1's", got)
	}
}

// TestRule514_1_AStartAtTheCleanupStepWaitsForTheDiscard checks that a start at the cleanup step has its active player discard to their maximum hand size (514.1),
// a choice the game waits for and goes on from when it is answered, the start's act done again from the game as built (#248).
func TestRule514_1_AStartAtTheCleanupStepWaitsForTheDiscard(t *testing.T) {
	t.Parallel()

	hand := []string{"Island", "Island", "Island", "Island", "Island", "Island", "Island", "Forest"}
	g := mustStartAt(t, engine.Config{Chooser: engine.Declining{}}, engine.Start{Turn: 4, Active: 0, Step: model.StepCleanup, Players: []engine.PlayerStart{
		{Life: 20, Hand: hand, Library: engine.NewLibrary("Island")},
		{Life: 20, Library: engine.NewLibrary("Island")},
	}})

	c, ok := engine.Waiting(g)
	if !ok || c.Player != 0 {
		t.Fatalf("Waiting() = %+v, %t, want player 0's discard", c, ok)
	}
	forest := g.Hand(0)[7]
	mustAnswer(t, g, indexes(c, forest)...)

	if got := names(g, g.Graveyard(0)); !cmp.Equal(got, []string{"Forest"}) {
		t.Errorf("Graveyard(0) = %v, want [Forest]", got)
	}
	if g.Turn() != 5 || g.ActivePlayer() != 1 {
		t.Errorf("Turn() = %d, ActivePlayer() = %d, want turn 5 of player 1", g.Turn(), g.ActivePlayer())
	}
}

// TestNewGameAtComesToTheSameGameFromTheSameStart checks that two games started at the same start, with the same configuration, have the same fingerprint (#248),
// as a clone of one has.
func TestNewGameAtComesToTheSameGameFromTheSameStart(t *testing.T) {
	t.Parallel()

	start := engine.Start{Turn: 2, Active: 1, Step: model.StepUpkeep, Players: []engine.PlayerStart{
		{Life: 12, Library: engine.NewLibrary("Island", "Forest"), Hand: []string{"Opt"}, Graveyard: []string{"Plains"}},
		{Life: 3, Counters: model.CountersOf(model.CounterKindPoison, 2), Library: engine.NewLibrary("Swamp"), Exile: []string{"Humility"}},
	}}

	a, b := mustStartAt(t, engine.Config{}, start), mustStartAt(t, engine.Config{}, start)

	if a.Fingerprint() != b.Fingerprint() {
		t.Errorf("Fingerprint() of two games started at the same start =\n%v\nand\n%v\nwant the same", a.Fingerprint(), b.Fingerprint())
	}
	if got := a.Clone().Fingerprint(); got != a.Fingerprint() {
		t.Errorf("Clone().Fingerprint() =\n%v\nwant\n%v", got, a.Fingerprint())
	}
}

// TestNewGameAtRefusesAStartThatCantBe checks that NewGameAt refuses a start whose fields break their own docs (#248), and the configurations NewGame refuses.
func TestNewGameAtRefusesAStartThatCantBe(t *testing.T) {
	t.Parallel()

	report := func(error) {}
	tests := []struct {
		name   string
		mutate func(*engine.Config, *engine.Start)
	}{
		{name: "turn_0", mutate: func(_ *engine.Config, s *engine.Start) { s.Turn = 0 }},
		{name: "active_player_unknown", mutate: func(_ *engine.Config, s *engine.Start) { s.Active = 2 }},
		{name: "active_player_negative", mutate: func(_ *engine.Config, s *engine.Start) { s.Active = -1 }},
		{name: "step_0", mutate: func(_ *engine.Config, s *engine.Start) { s.Step = 0 }},
		{name: "step_past_cleanup", mutate: func(_ *engine.Config, s *engine.Start) { s.Step = model.StepCleanup + 1 }},
		{name: "declare_blockers_step", mutate: func(_ *engine.Config, s *engine.Start) { s.Step = model.StepDeclareBlockers }},
		{name: "combat_damage_step", mutate: func(_ *engine.Config, s *engine.Start) { s.Step = model.StepCombatDamage }},
		{name: "checks_without_report", mutate: func(c *engine.Config, _ *engine.Start) { c.Checks = engine.Checks{RecomputeEvery: 1} }},
		{name: "replay_of_unreplayable", mutate: func(c *engine.Config, _ *engine.Start) {
			c.Unreplayable, c.Checks = true, engine.Checks{Replay: true, Report: report}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg, start := validStart(t)
			tc.mutate(&cfg, &start)

			if _, err := engine.NewGameAt(cfg, start); err == nil {
				t.Errorf("NewGameAt(%+v, %+v) error = nil, want a refusal", cfg, start)
			}
		})
	}
}

// TestNewGameAtRefusesWithTheSentinel checks the refusals of NewGameAt a caller can tell apart (#248), as NewGame's for the same inputs,
// the configuration's before the start's.
func TestNewGameAtRefusesWithTheSentinel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		mutate  func(*engine.Config, *engine.Start)
		wantErr error
	}{
		{name: "one_player", mutate: func(_ *engine.Config, s *engine.Start) { s.Players = s.Players[:1] }, wantErr: engine.ErrTooFewPlayers},
		{name: "no_format", mutate: func(c *engine.Config, _ *engine.Start) { c.Format = 0 }, wantErr: engine.ErrNoFormat},
		{name: "no_format_before_turn_0", mutate: func(c *engine.Config, s *engine.Start) { c.Format, s.Turn = 0, 0 }, wantErr: engine.ErrNoFormat},
		{name: "unknown_format", mutate: func(c *engine.Config, _ *engine.Start) { c.Format = 99 }, wantErr: engine.ErrNoFormat},
		{name: "unknown_library_card", mutate: func(_ *engine.Config, s *engine.Start) {
			s.Players[1].Library = engine.NewLibrary("Island", "Nonesuch")
		}, wantErr: engine.ErrUnknownCard},
		{name: "unknown_stated_top_card", mutate: func(_ *engine.Config, s *engine.Start) {
			s.Players[1].Library = engine.NewLibrary("Island").WithTop("Nonesuch")
		}, wantErr: engine.ErrUnknownCard},
		{name: "unknown_hand_card", mutate: func(_ *engine.Config, s *engine.Start) { s.Players[1].Hand = []string{"Nonesuch"} }, wantErr: engine.ErrUnknownCard},
		{name: "unknown_graveyard_card", mutate: func(_ *engine.Config, s *engine.Start) { s.Players[0].Graveyard = []string{"Nonesuch"} }, wantErr: engine.ErrUnknownCard},
		{name: "unknown_exile_card", mutate: func(_ *engine.Config, s *engine.Start) { s.Players[0].Exile = []string{"Nonesuch"} }, wantErr: engine.ErrUnknownCard},
		{name: "unknown_permanent", mutate: func(_ *engine.Config, s *engine.Start) { s.Battlefield = []engine.Permanent{{Card: "Nonesuch"}} }, wantErr: engine.ErrUnknownCard},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg, start := validStart(t)
			tc.mutate(&cfg, &start)

			if _, err := engine.NewGameAt(cfg, start); !errors.Is(err, tc.wantErr) {
				t.Errorf("NewGameAt(%+v, %+v) error = %v, want %v", cfg, start, err, tc.wantErr)
			}
		})
	}
}

// validStart returns a configuration and a start NewGameAt accepts, which a test of a refusal breaks in one place.
func validStart(tb testing.TB) (engine.Config, engine.Start) {
	tb.Helper()

	return engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(tb)}, engine.Start{Turn: 2, Active: 1, Step: model.StepUpkeep, Players: []engine.PlayerStart{
		{Life: 20, Library: engine.NewLibrary("Island")},
		{Life: 20, Library: engine.NewLibrary("Forest")},
	}}
}
