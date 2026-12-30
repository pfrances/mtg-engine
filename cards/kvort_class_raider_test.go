package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestKVortGivesHexproofToItselfAndYourCreaturesOnlyInYourTurn checks "During your turn, this Spacecraft and creatures you control have hexproof.".
func TestKVortGivesHexproofToItselfAndYourCreaturesOnlyInYourTurn(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		active model.PlayerID
		want   bool
	}{
		"your_turn":      {active: 0, want: true},
		"opponents_turn": {active: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := stationedStart("K'Vort-Class Raider", 0, "Grizzly Bears", "Swamp")
			s.Turn, s.Active = 3+int(tc.active), tc.active
			s.Battlefield = append(s.Battlefield, opponents("Hill Giant")...)
			g := mustGameAt(t, s)

			for _, permanent := range []struct {
				player model.PlayerID
				name   string
				want   bool
			}{
				{name: "K'Vort-Class Raider", want: tc.want},
				{name: "Grizzly Bears", want: tc.want},
				{name: "Swamp"},
				{player: 1, name: "Hill Giant"},
			} {
				if got := mustPermanentNamed(t, g, permanent.player, permanent.name).Keywords.Has(model.KeywordHexproof); got != permanent.want {
					t.Errorf("%s has hexproof = %t, want %t", permanent.name, got, permanent.want)
				}
			}
		})
	}
}

// TestKVortGivesNoHexproofInATurnWhosePlayerLeft checks "During your turn" in the turn of a player who left the game during it, which continues without
// an active player (800.4j): it is not the next player's turn.
func TestKVortGivesNoHexproofInATurnWhosePlayerLeft(t *testing.T) {
	t.Parallel()

	s := threePlayers(opponents("K'Vort-Class Raider", "Grizzly Bears")...)
	g := mustGameAt(t, s)
	if err := g.Concede(0); err != nil {
		t.Fatalf("Concede(0) returned unexpected error: %v", err)
	}

	for _, name := range []string{"K'Vort-Class Raider", "Grizzly Bears"} {
		if mustPermanentNamed(t, g, 1, name).Keywords.Has(model.KeywordHexproof) {
			t.Errorf("%s has hexproof in the turn of player 0, who left, want none", name)
		}
	}
}

// TestKVortIsAFlyingMenacingHastyCreatureAtFourCharge checks "4+ | Flying, menace, haste".
func TestKVortIsAFlyingMenacingHastyCreatureAtFourCharge(t *testing.T) {
	t.Parallel()

	assertStationedAt(t, "K'Vort-Class Raider", 4, [2]int{5, 3}, model.KeywordFlying, model.KeywordMenace, model.KeywordHaste)
}
