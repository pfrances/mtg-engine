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

// TestKVortIsAFlyingMenacingHastyCreatureAtFourCharge checks "4+ | Flying, menace, haste".
func TestKVortIsAFlyingMenacingHastyCreatureAtFourCharge(t *testing.T) {
	t.Parallel()

	assertStationedAt(t, "K'Vort-Class Raider", 4, [2]int{5, 3}, model.KeywordFlying, model.KeywordMenace, model.KeywordHaste)
}
