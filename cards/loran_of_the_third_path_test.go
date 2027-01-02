package cards_test

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLoranDestroysAnArtifactOrAnEnchantmentAsSheEnters checks "When Loran enters, destroy up to one target artifact or enchantment.".
func TestLoranDestroysAnArtifactOrAnEnchantmentAsSheEnters(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"Sol Ring", "Glorious Anthem"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Loran of the Third Path"}}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: target, Owner: 1, EnteredUnder: 1}},
			}
			s.Battlefield = append(s.Battlefield, permanentsNamed("Plains", "Plains", "Plains")...)
			g := mustGameChoosingAt(t, targeting{target}, s)

			mustCastFromHandAndResolve(t, g)
			mustResolveStack(t, g)
			if got, want := names(g, g.Graveyard(1)), []string{target}; !slices.Equal(got, want) {
				t.Errorf("Graveyard(1) = %q, want %q", got, want)
			}
			if !mustPermanentNamed(t, g, 0, "Loran of the Third Path").Keywords.Has(model.KeywordVigilance) {
				t.Error("Loran has no vigilance, want vigilance")
			}
		})
	}
}

// TestLoranHasItsControllerAndAnOpponentDraw checks "{T}: You and target opponent each draw a card.": the active player draws first (121.2c).
func TestLoranHasItsControllerAndAnOpponentDraw(t *testing.T) {
	t.Parallel()

	for _, active := range []model.PlayerID{0, 1} {
		t.Run(fmt.Sprintf("turn of player %d", active), func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Active: active, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Forest")}},
				Battlefield: permanentsNamed("Loran of the Third Path"),
			})
			if active != 0 {
				mustPass(t, g, 1)
			}
			loran := mustPermanentNamed(t, g, 0, "Loran of the Third Path").ID

			if err := g.ActivateAbility(0, loran, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
				t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
				t.Fatalf("Hand(0) = %q, want %q", got, want)
			}
			if got, want := names(g, g.Hand(1)), []string{"Forest"}; !slices.Equal(got, want) {
				t.Fatalf("Hand(1) = %q, want %q", got, want)
			}
			// A card drawn is a new object, numbered after those before it (400.7).
			if first, second := g.Hand(active)[0], g.Hand(1 - active)[0]; first > second {
				t.Errorf("player %d drew object %d after object %d, want the active player to draw first", active, first, second)
			}
		})
	}
}
