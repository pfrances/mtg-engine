package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// foesStart is player 0's main phase with Superior Foes of Spider-Man, Mountains and the hand given. The library is Island on top of Forest.
func foesStart(hand ...string) engine.Start {
	s := mainPhase(hand, with(append(lands("Mountain", 6), lands("Swamp", 3)...), "Superior Foes of Spider-Man")...)
	s.Players[0].Library = engine.NewLibrary("Plains", "Forest", "Island")
	return s
}

// canPlayLand reports whether player 0 can play the exiled card of that name, playing it if so.
func canPlayLand(t *testing.T, g *engine.Game, name string) bool {
	t.Helper()

	for _, id := range g.Exile() {
		if mustObject(t, g, id).Name == name {
			_, err := g.PlayLand(0, id)
			return err == nil
		}
	}
	t.Fatalf("Exile() = %q, want %s", names(g, g.Exile()), name)
	return false
}

// TestSuperiorFoesOfSpiderManExilesForASpellOfManaValueFourOrGreater checks "Whenever you cast a spell with mana value 4 or greater, you may exile the top
// card of your library. If you do, you may play that card".
func TestSuperiorFoesOfSpiderManExilesForASpellOfManaValueFourOrGreater(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		spell   string
		chooser engine.Chooser
		exiled  int
	}{
		{"mana value 4", "Hill Giant", engine.DefaultChooser{}, 1},
		{"mana value 3", "Liliana, the Last Hope", engine.DefaultChooser{}, 0},
		{"declined", "Hill Giant", decliner{declined: []model.Action{model.ActionExile}}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, test.chooser, foesStart(test.spell))

			mustCastAndResolve(t, g, test.spell)

			if got := len(g.Exile()); got != test.exiled {
				t.Errorf("len(Exile()) = %d, want %d", got, test.exiled)
			}
			if test.exiled == 1 && !canPlayLand(t, g, "Island") {
				t.Errorf("PlayLand(0, Island) failed, want the exiled card playable")
			}
		})
	}
}

// TestSuperiorFoesOfSpiderManStopsAtItsNextExiledCard checks "until you exile another card with this creature".
func TestSuperiorFoesOfSpiderManStopsAtItsNextExiledCard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, foesStart("Hill Giant", "Hill Giant"))

	mustCastAndResolve(t, g, "Hill Giant")
	mustCastAndResolve(t, g, "Hill Giant")

	if canPlayLand(t, g, "Island") {
		t.Errorf("PlayLand(0, Island) succeeded, want no: another card was exiled")
	}
	if !canPlayLand(t, g, "Forest") {
		t.Errorf("PlayLand(0, Forest) failed, want the card exiled last playable")
	}
}

// TestSuperiorFoesOfSpiderManKeepsThePermissionAfterItLeaves checks that only another card exiled with it ends the permission (611.2a).
func TestSuperiorFoesOfSpiderManKeepsThePermissionAfterItLeaves(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, foesStart("Hill Giant", "Lightning Bolt"))

	mustCastAndResolve(t, g, "Hill Giant")
	foes := mustPermanentNamed(t, g, 0, "Superior Foes of Spider-Man").ID
	mustCast(t, g, "Lightning Bolt", model.TargetObject(foes))
	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepPrecombatMain)

	if !canPlayLand(t, g, "Island") {
		t.Errorf("PlayLand(0, Island) failed on a later turn, want still playable")
	}
}

// TestSuperiorFoesOfSpiderManIgnoresOpponentsSpells checks "you cast".
func TestSuperiorFoesOfSpiderManIgnoresOpponentsSpells(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Hill Giant", []string{"Mountain", "Mountain", "Mountain", "Mountain"}, "Superior Foes of Spider-Man"))

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Hill Giant) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := len(g.Exile()); got != 0 {
		t.Errorf("len(Exile()) = %d, want 0", got)
	}
}
