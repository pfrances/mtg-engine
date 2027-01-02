package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDisallowCountersASpellAnActivatedOrATriggeredAbility checks "Counter target spell, activated ability, or triggered ability.".
func TestDisallowCountersASpellAnActivatedOrATriggeredAbility(t *testing.T) {
	t.Parallel()

	islands := permanentsNamed("Island", "Island", "Island", "Island", "Island", "Forest", "Forest", "Plains")
	for _, tc := range []struct {
		name    string
		hand    []string
		extra   []engine.Permanent
		onStack func(t *testing.T, g *engine.Game)
		check   func(t *testing.T, g *engine.Game)
	}{
		{
			name: "spell", hand: []string{"Grizzly Bears", "Disallow"},
			onStack: func(t *testing.T, g *engine.Game) {
				t.Helper()

				mustCast(t, g, "Grizzly Bears")
			},
			check: func(t *testing.T, g *engine.Game) {
				t.Helper()

				if got := permanentsCount(g, "Grizzly Bears"); got != 0 {
					t.Errorf("%d Grizzly Bears on the battlefield, want none", got)
				}
			},
		},
		{
			name: "triggered", hand: []string{"Wall of Omens", "Disallow"},
			onStack: func(t *testing.T, g *engine.Game) {
				t.Helper()

				mustCast(t, g, "Wall of Omens")
				passRound(t, g)
			},
			check: func(t *testing.T, g *engine.Game) {
				t.Helper()

				if got := len(g.Hand(0)); got != 0 {
					t.Errorf("%d cards in hand, want none drawn", got)
				}
			},
		},
		{
			name: "activated", hand: []string{"Disallow"}, extra: permanentsNamed("Wayfarer's Bauble"),
			onStack: func(t *testing.T, g *engine.Game) {
				t.Helper()

				bauble := mustPermanentNamed(t, g, 0, "Wayfarer's Bauble")
				if err := g.ActivateAbility(0, bauble.ID, 0, engine.CastChoices{}); err != nil {
					t.Fatalf("ActivateAbility(0, Wayfarer's Bauble) returned unexpected error: %v", err)
				}
			},
			check: func(t *testing.T, g *engine.Game) {
				t.Helper()

				if got := permanentsCount(g, "Mountain"); got != 0 {
					t.Errorf("%d Mountain on the battlefield, want none searched for", got)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: tc.hand, Library: engine.NewLibrary("Mountain", "Mountain")}, {Life: 20}},
				Battlefield: slices.Concat(islands, tc.extra),
			}
			g := mustGameAt(t, s)
			tc.onStack(t, g)

			mustCast(t, g, "Disallow", model.TargetObject(g.Stack()[0]))
			mustResolveStack(t, g)

			tc.check(t, g)
		})
	}
}
