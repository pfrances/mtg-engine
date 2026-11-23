package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule701_23a_PathToExileLetsItsTargetsControllerSearchForABasicLand checks 701.23a, 701.24a, 608.2h: Path to Exile exiles its target,
// then that creature's controller searches their library for a basic land card, which DefaultChooser finds, and puts it onto the battlefield tapped, then shuffles.
func TestRule701_23a_PathToExileLetsItsTargetsControllerSearchForABasicLand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	before := g.LibrarySize(1)

	mustCastWith(t, g, 0, "Path to Exile", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(bears)}}, engine.ColorWhite)
	passAll(g)

	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	lands := g.Permanents(1)
	if got, want := names(g, lands), []string{"Island"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(1) = %q, want %q", got, want)
	}
	if tapped, _ := g.IsTapped(lands[0]); !tapped {
		t.Errorf("IsTapped(Island) = false, want true: it is put onto the battlefield tapped")
	}
	if got, want := g.LibrarySize(1), before-1; got != want {
		t.Errorf("LibrarySize(1) = %d, want %d", got, want)
	}
}

// mustNewGameOfForestsInMainPhase starts a four-player game in which every library holds only Forests, and moves it to player 0's first precombat main phase.
func mustNewGameOfForestsInMainPhase(t *testing.T) *engine.Game {
	t.Helper()

	cfg := engine.Config{Players: make([]engine.PlayerConfig, 4)}
	for p := range cfg.Players {
		cfg.Players[p].Library = []string{"Forest", "Forest", "Forest", "Forest", "Forest"}
	}
	g := mustNewGameFrom(t, cfg)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	return g
}

// TestRule701_23a_FarseekFindsOnlyALandOfTheSubtypesNamed checks 701.23a, 205.3i: Farseek searches for a Plains, Island, Swamp or Mountain card,
// so it finds the Swamp in a library of Forests, and puts it onto the battlefield tapped.
func TestRule701_23a_FarseekFindsOnlyALandOfTheSubtypesNamed(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfForestsInMainPhase(t)
	engine.PutOnTopOfLibrary(g, 0, "Swamp", "Forest")

	mustCastWithFloatingMana(t, g, 0, "Farseek", engine.ColorGreen, engine.ColorGreen)
	passAll(g)

	lands := g.Permanents(0)
	if got, want := names(g, lands), []string{"Swamp"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(0) = %q, want %q", got, want)
	}
	if tapped, _ := g.IsTapped(lands[0]); !tapped {
		t.Errorf("IsTapped(Swamp) = false, want true")
	}
}

// TestNaturesLoreAndThreeVisitsPutAForestOntoTheBattlefieldUntapped checks Nature's Lore and Three Visits: each searches its caster's library for a Forest card,
// and puts it onto the battlefield untapped (110.5b).
func TestNaturesLoreAndThreeVisitsPutAForestOntoTheBattlefieldUntapped(t *testing.T) {
	t.Parallel()

	for _, card := range []string{"Nature's Lore", "Three Visits"} {
		t.Run(card, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t) // a library of Islands
			engine.PutOnTopOfLibrary(g, 0, "Forest", "Island")

			mustCastWithFloatingMana(t, g, 0, card, engine.ColorGreen, engine.ColorGreen)
			passAll(g)

			lands := g.Permanents(0)
			if got, want := names(g, lands), []string{"Forest"}; !slices.Equal(got, want) {
				t.Fatalf("Permanents(0) = %q, want %q", got, want)
			}
			if tapped, _ := g.IsTapped(lands[0]); tapped {
				t.Errorf("IsTapped(Forest) = true, want false")
			}
		})
	}
}

// namedSearchChooser finds the first card with its name when it searches, recording whether it was allowed to find none, and chooses everything else as DefaultChooser does.
type namedSearchChooser struct {
	engine.DefaultChooser

	name        string
	mayFindNone *[]bool
}

func (c namedSearchChooser) Search(g *engine.Game, _ engine.PlayerID, found []engine.ObjectID, mayFindNone bool) engine.ObjectID {
	*c.mayFindNone = append(*c.mayFindNone, mayFindNone)
	for _, id := range found {
		if g.Name(id) == c.name {
			return id
		}
	}
	return 0
}

// TestRule701_23d_DemonicTutorFindsTheCardItsCasterChooses checks 701.23a, 701.23d: Demonic Tutor has its caster search their library for a card, any one they choose,
// which they must find since the search is for a quantity of cards, and put it into their hand.
func TestRule701_23d_DemonicTutorFindsTheCardItsCasterChooses(t *testing.T) {
	t.Parallel()

	var mayFindNone []bool
	g := mustNewGameInMainPhaseWith(t, namedSearchChooser{name: "Sol Ring", mayFindNone: &mayFindNone})
	engine.PutOnTopOfLibrary(g, 0, "Sol Ring", "Island")
	before := g.LibrarySize(0)

	mustCastWithFloatingMana(t, g, 0, "Demonic Tutor", engine.ColorBlack, engine.ColorBlack)
	passAll(g)

	if got := names(g, g.Hand(0)); !slices.Contains(got, "Sol Ring") {
		t.Errorf("Hand(0) = %q, want it to hold Sol Ring", got)
	}
	if got, want := g.LibrarySize(0), before-1; got != want {
		t.Errorf("LibrarySize(0) = %d, want %d", got, want)
	}
	if want := []bool{false}; !slices.Equal(mayFindNone, want) {
		t.Errorf("Search called with mayFindNone %v, want %v", mayFindNone, want)
	}
}
