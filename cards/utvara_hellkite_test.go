package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestUtvaraHellkiteCreatesADragonForEachDragonOfItsControllerThatAttacks checks "Whenever a Dragon you control attacks, create a 6/6 red Dragon creature
// token with flying.".
func TestUtvaraHellkiteCreatesADragonForEachDragonOfItsControllerThatAttacks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		attackers []string
		tokens    [][2]int
	}{
		{name: "two_dragons", attackers: []string{"Utvara Hellkite", "Shimmer Dragon"}, tokens: [][2]int{{6, 6}, {6, 6}}},
		{name: "a_creature_that_is_no_dragon", attackers: []string{"Hill Giant"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, permanentsNamed("Utvara Hellkite", "Shimmer Dragon", "Hill Giant")...))
			mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
			var attacks []model.Attack
			for _, name := range tc.attackers {
				attacks = append(attacks, model.Attack{Attacker: mustPermanentNamed(t, g, 0, name).ID, Defender: 1})
			}
			mustDeclareAttackers(t, g, attacks...)
			mustResolveStack(t, g)

			var got [][2]int
			for _, id := range g.Permanents(0) {
				if o := mustObject(t, g, id); o.Name == "Dragon Token" {
					got = append(got, [2]int{o.Power, o.Toughness})
				}
			}
			if !slices.Equal(got, tc.tokens) {
				t.Errorf("Dragon tokens = %v, want %v", got, tc.tokens)
			}
		})
	}
}

// TestUtvaraHellkiteIgnoresAnOpponentsDragon checks the "you control" of "a Dragon you control".
func TestUtvaraHellkiteIgnoresAnOpponentsDragon(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(opponents("Shimmer Dragon"), "Utvara Hellkite")...)
	s.Active = 1
	g := mustGameAt(t, s)
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: mustPermanentNamed(t, g, 1, "Shimmer Dragon").ID, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := permanentsCount(g, "Dragon Token"); got != 0 {
		t.Errorf("%d Dragon tokens, want none", got)
	}
}
