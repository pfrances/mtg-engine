package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGuardianProjectDrawsForACreatureOfANameTheControllerHasNowhere checks "Whenever a nontoken creature you control enters, if it doesn't have the same
// name as another creature you control or a creature card in your graveyard, draw a card.".
func TestGuardianProjectDrawsForACreatureOfANameTheControllerHasNowhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		permanent []string
		graveyard []string
		draws     bool
	}{
		{name: "new_name", draws: true},
		{name: "name_of_another_creature", permanent: []string{"Grizzly Bears"}},
		{name: "name_of_a_card_in_the_graveyard", graveyard: []string{"Grizzly Bears"}},
		{name: "other_names", permanent: []string{"Hill Giant"}, graveyard: []string{"Hill Giant", "Forest"}, draws: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Grizzly Bears"}, Library: engine.NewLibrary("Island"), Graveyard: tc.graveyard}, {Life: 20}},
				Battlefield: permanentsNamed("Guardian Project", "Forest", "Forest"),
			}
			s.Battlefield = append(s.Battlefield, permanentsNamed(tc.permanent...)...)
			g := mustGameAt(t, s)

			mustCastFromHandAndResolve(t, g)
			mustResolveStack(t, g)

			want := []string(nil)
			if tc.draws {
				want = []string{"Island"}
			}
			if got := names(g, g.Hand(0)); !slices.Equal(got, want) {
				t.Errorf("Hand(0) = %q, want %q", got, want)
			}
		})
	}
}

// TestGuardianProjectDrawsNothingForAToken checks "a nontoken creature": the Knight History of Benalia creates draws nothing.
func TestGuardianProjectDrawsNothingForAToken(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"History of Benalia"}, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: permanentsNamed("Guardian Project", "Plains", "Plains", "Plains"),
	})

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Knight Token")
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("Hand(0) = %q, want none", names(g, got))
	}
}
