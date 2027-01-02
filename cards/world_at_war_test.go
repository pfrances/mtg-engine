package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// Cast in the first main phase, World at War has the added combat phase follow the second one, not the turn's own combat phase (500.8, 505.1b),
// and untaps the creatures that attacked as that combat begins, so they attack again.
func TestWorldAtWarAddsACombatAndAMainPhaseAfterTheSecondMainPhase(t *testing.T) {
	t.Parallel()

	start := worldAtWarStart()
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Grizzly Bears", Tapped: true, Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, start)
	bears, idle := g.Permanents(0)[5], g.Permanents(1)[0]
	mustCastFromHandAndResolve(t, g)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustAttack(t, g, bears)
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	if !mustPermanent(t, g, bears).Tapped {
		t.Fatal("Object(Grizzly Bears).Tapped = false in the second main phase, want true until the added combat")
	}

	mustPass(t, g, 0)
	mustPass(t, g, 1)
	if got := g.Step(); got != model.StepBeginningOfCombat {
		t.Fatalf("Step() after the second main phase = %v, want the beginning of the added combat", got)
	}
	mustResolveStack(t, g)
	if !mustPermanent(t, g, idle).Tapped {
		t.Error("Object(the Grizzly Bears that didn't attack).Tapped = false, want them still tapped")
	}
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustAttack(t, g, bears)
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got, want := mustPlayer(t, g, 1).Life, 16; got != want {
		t.Errorf("Player(1).Life after two attacks of Grizzly Bears = %d, want %d", got, want)
	}
}

// World at War cast from hand is exiled as it resolves, and its controller may cast it from exile at their next upkeep without paying its mana cost (702.88a);
// cast from exile then, it goes to the graveyard.
func TestWorldAtWarReboundsAtItsControllersNextUpkeep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, worldAtWarStart())
	mustCastFromHandAndResolve(t, g)
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"World at War"}) {
		t.Fatalf("Exile() after it resolved = %q, want World at War", got)
	}

	mustPassTo(t, g, 4, model.StepUpkeep)
	if got := g.Stack(); len(got) != 0 {
		t.Fatalf("Stack() in the opponent's upkeep = %v, want it empty", names(g, got))
	}
	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"World at War"}) {
		t.Errorf("Graveyard(0) after the rebound cast = %q, want World at War", got)
	}
}

// worldAtWarStart is player 0's first main phase, with World at War in hand, five Mountains and Grizzly Bears.
func worldAtWarStart() engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"World at War"}, Library: engine.NewLibrary("Island", "Island", "Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island", "Island")},
		},
	}
	for _, c := range []string{"Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Grizzly Bears"} {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: c})
	}
	return s
}
