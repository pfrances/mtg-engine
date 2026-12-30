package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// elspethGame is player 0's main phase with Elspeth, seven loyalty counters on it, beside creatures of both players.
func elspethGame(t *testing.T) *engine.Game {
	t.Helper()

	battlefield := []engine.Permanent{{Card: "Elspeth, Sun's Champion", Counters: model.CountersOf(model.CounterKindLoyalty, 7)}, {Card: "Serra Angel"}, {Card: "Grizzly Bears"}}
	return mustGameAt(t, mainPhase(nil, append(battlefield, opponents("Hill Giant", "Colossal Dreadmaw")...)...))
}

// TestElspethSunsChampionCreatesThreeSoldiers checks "+1: Create three 1/1 white Soldier creature tokens.".
func TestElspethSunsChampionCreatesThreeSoldiers(t *testing.T) {
	t.Parallel()

	g := elspethGame(t)

	mustActivateAndResolve(t, g, "Elspeth, Sun's Champion", 0)

	if got := countNamed(g, 0, "Soldier Token"); got != 3 {
		t.Errorf("player 0 has %d Soldier tokens, want 3", got)
	}
}

// TestElspethSunsChampionDestroysCreaturesWithPowerFourOrGreater checks "−3: Destroy all creatures with power 4 or greater.": everyone's, and none of power 3.
func TestElspethSunsChampionDestroysCreaturesWithPowerFourOrGreater(t *testing.T) {
	t.Parallel()

	g := elspethGame(t)

	mustActivateAndResolve(t, g, "Elspeth, Sun's Champion", 1)

	left := append(names(g, g.Permanents(0)), names(g, g.Permanents(1))...)
	slices.Sort(left)
	if want := []string{"Elspeth, Sun's Champion", "Grizzly Bears", "Hill Giant"}; !slices.Equal(left, want) {
		t.Errorf("the battlefield holds %q, want %q", left, want)
	}
}

// TestElspethSunsChampionEmblemPumpsYourCreatures checks "−7: You get an emblem with "Creatures you control get +2/+2 and have flying."": yours alone.
func TestElspethSunsChampionEmblemPumpsYourCreatures(t *testing.T) {
	t.Parallel()

	g := elspethGame(t)

	mustActivateAndResolve(t, g, "Elspeth, Sun's Champion", 2)

	bears, giant := mustPermanentNamed(t, g, 0, "Grizzly Bears"), mustPermanentNamed(t, g, 1, "Hill Giant")
	if bears.Power != 4 || bears.Toughness != 4 || !bears.Keywords.Has(model.KeywordFlying) {
		t.Errorf("your Grizzly Bears is %d/%d with keywords %v, want 4/4 with flying", bears.Power, bears.Toughness, bears.Keywords)
	}
	if giant.Power != 3 || giant.Keywords.Has(model.KeywordFlying) {
		t.Errorf("the opponent's Hill Giant has power %d and keywords %v, want 3 and no flying", giant.Power, giant.Keywords)
	}
}
