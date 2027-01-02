package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// mustReplacement returns the replacement of a zone change that a card's own static ability generates.
func mustReplacement(t *testing.T, ability model.Static) model.Replacement[model.ProposedZoneChange] {
	t.Helper()
	if len(ability.Effect.Replacements) != 1 {
		t.Fatalf("%d replacement effects, want 1", len(ability.Effect.Replacements))
	}
	r, ok := ability.Effect.Replacements[0].Effect.(model.Replacement[model.ProposedZoneChange])
	if !ok {
		t.Fatalf("replacement effect of %T, want one of a zone change", ability.Effect.Replacements[0].Effect)
	}
	return r
}

// TestRule614_1c_EntersTappedUnlessCountsForThePlayerItEntersUnder checks 614.1c: "unless you control two or more", "two or fewer" and "you have two or more
// opponents" are read for the player the land would enter under the control of, who may not be the player the view is of.
func TestRule614_1c_EntersTappedUnlessCountsForThePlayerItEntersUnder(t *testing.T) {
	t.Parallel()

	atLeast := model.EntersTappedUnlessYouControl("text", 2, model.ObjectFilter{})
	atMost := model.EntersTappedUnlessYouControlAtMost("text", 1, model.ObjectFilter{})
	opponents := model.EntersTappedUnlessOpponents("text", 2)
	for _, tt := range []struct {
		name       string
		ability    model.Static
		controller model.PlayerID
		players    []model.PlayerID
		want       bool
	}{
		{name: "has_two_permanents", ability: atLeast, controller: 1},
		{name: "has_one_permanent", ability: atLeast, controller: 0, want: true},
		{name: "has_at_most_one_permanent", ability: atMost, controller: 0},
		{name: "has_more_than_one_permanent", ability: atMost, controller: 1, want: true},
		{name: "has_two_opponents", ability: opponents, controller: 1, players: []model.PlayerID{0, 1, 2}},
		{name: "has_one_opponent", ability: opponents, controller: 1, players: []model.PlayerID{0, 1}, want: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			view := board{players: tt.players, objects: map[model.ObjectID]model.Object{2: {Controller: 0}, 3: {Controller: 1}, 4: {Controller: 1}}, permanents: []model.ObjectID{2, 3, 4}}
			move := model.ProposedZoneChange{Object: 1, To: model.ZoneBattlefield, Controller: tt.controller}
			if got := mustReplacement(t, tt.ability).Applies(view, move); got != tt.want {
				t.Errorf("Applies() = %t, want %t", got, tt.want)
			}
		})
	}
}

// TestRule614_1c_EntersWithCountersAddsToThoseItAlreadyEntersWith checks 614.1c and 702.33d: the counters are added to the move's, as many as the card says.
func TestRule614_1c_EntersWithCountersAddsToThoseItAlreadyEntersWith(t *testing.T) {
	t.Parallel()

	const kind = model.CounterKindPlusOnePlusOne
	view := asking{objects: map[model.ObjectID]model.Object{1: {OptionalPaid: model.OptionalPaid{Kicked: 2}}}, x: 4}
	for _, tt := range []struct {
		name    string
		ability model.Static
		want    int
	}{
		{name: "a_number", ability: model.EntersWithCounters("text", kind, 3), want: 4},
		{name: "x", ability: model.EntersWithXCounters("text", kind), want: 5},
		{name: "one_for_each_kick", ability: model.EntersWithKickerCounters("text", kind), want: 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			move := model.ProposedZoneChange{Object: 1, To: model.ZoneBattlefield, Counters: model.Counters{}.With(kind, 1)}
			if got := mustReplacement(t, tt.ability).Modify(view, move).Counters.Of(kind); got != tt.want {
				t.Errorf("counters = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestRule614_12a_EntersTappedUnlessYouPayAsksThePlayerItEntersUnder checks 614.1c and 614.12a: the choice is made as it enters, by the player it would enter under
// the control of, and a permanent that would enter tapped anyway is still asked about.
func TestRule614_12a_EntersTappedUnlessYouPayAsksThePlayerItEntersUnder(t *testing.T) {
	t.Parallel()

	life := model.EntersTappedUnlessYouPayLife("text", 3)
	reveal := model.EntersTappedUnlessYouReveal("text", model.ObjectFilter{})
	for _, tt := range []struct {
		name          string
		ability       model.Static
		pays, tapped  bool
		wantQuestion  string
		wantTappedNow bool
	}{
		{name: "pays_the_life", ability: life, pays: true, wantQuestion: "player 2 may pay 3 life"},
		{name: "pays_no_life", ability: life, wantQuestion: "player 2 may pay 3 life", wantTappedNow: true},
		{name: "reveals", ability: reveal, pays: true, wantQuestion: "player 2 may reveal"},
		{name: "reveals_nothing", ability: reveal, wantQuestion: "player 2 may reveal", wantTappedNow: true},
		{name: "entering_tapped_anyway", ability: life, pays: true, tapped: true, wantQuestion: "player 2 may pay 3 life", wantTappedNow: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var asked []string
			view := asking{pays: tt.pays, asked: &asked}
			r := mustReplacement(t, tt.ability)
			move := model.ProposedZoneChange{Object: 1, To: model.ZoneBattlefield, Controller: 2, Tapped: tt.tapped}
			if !r.Applies(view, move) {
				t.Fatal("Applies() = false, want true")
			}
			if got := r.Modify(view, move).Tapped; got != tt.wantTappedNow {
				t.Errorf("Tapped = %t, want %t", got, tt.wantTappedNow)
			}
			if want := []string{tt.wantQuestion}; !slices.Equal(asked, want) {
				t.Errorf("asked %q, want %q", asked, want)
			}
		})
	}
}

// TestRule614_10_SkipStepSkipsThatStepOfThosePlayers checks 614.1b and 614.10: a skipped step is the one the effect names, of the players it names.
func TestRule614_10_SkipStepSkipsThatStepOfThosePlayers(t *testing.T) {
	t.Parallel()

	skip := model.SkipStep("text", model.You(), model.StepUpkeep)
	for _, tt := range []struct {
		name   string
		step   model.Step
		player model.PlayerID
		want   bool
	}{
		{name: "your_upkeep", step: model.StepUpkeep, player: 0, want: true},
		{name: "an_opponents_upkeep", step: model.StepUpkeep, player: 1},
		{name: "your_draw_step", step: model.StepDraw, player: 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			step := model.ProposedStep{Step: tt.step, Player: tt.player}
			if got := skip.Applies(board{}, step); got != tt.want {
				t.Errorf("Applies() = %t, want %t", got, tt.want)
			}
			if !skip.Modify(asking{}, step).Skipped {
				t.Error("Modify() skips no step, want it skipped")
			}
		})
	}
}

// TestRule614_1a_ExileInsteadOfGraveyardAppliesToAMoveIntoAGraveyard checks 614.1a and 113.6b.
func TestRule614_1a_ExileInsteadOfGraveyardAppliesToAMoveIntoAGraveyard(t *testing.T) {
	t.Parallel()

	ability := model.ExileInsteadOfGraveyard()
	r := mustReplacement(t, ability)
	if ability.Zones != model.EveryZone {
		t.Errorf("Zones = %v, want every zone", ability.Zones)
	}
	for _, tt := range []struct {
		to      model.Zone
		applies bool
	}{
		{to: model.ZoneGraveyard, applies: true},
		{to: model.ZoneHand},
		{to: model.ZoneExile},
	} {
		if got := r.Applies(board{}, model.ProposedZoneChange{Object: 1, From: model.ZoneStack, To: tt.to}); got != tt.applies {
			t.Errorf("Applies() of a move to zone %v = %t, want %t", tt.to, got, tt.applies)
		}
	}
	if got := r.Modify(asking{}, model.ProposedZoneChange{Object: 1, To: model.ZoneGraveyard}).To; got != model.ZoneExile {
		t.Errorf("To = %v, want exile", got)
	}
}
