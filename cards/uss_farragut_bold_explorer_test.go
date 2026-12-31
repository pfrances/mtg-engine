package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// farragutStart is a start of player 0's main phase with Farragut on the battlefield, a Forest and a Grizzly Bears in hand, and an Island on top of the library.
func farragutStart(permanents ...string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Forest", "Grizzly Bears", "Swords to Plowshares"}, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: permanentsNamed(append([]string{"U.S.S. Farragut, Bold Explorer"}, permanents...)...),
	}
}

// TestFarragutPutsACreatureWithHasteThatGoesUnderTheLibraryForACard checks "Landfall — Whenever a land you control enters, you may put a creature card
// from your hand onto the battlefield. That creature gains haste. At the beginning of the next end step, put it on the bottom of your library. When you do,
// draw a card.".
func TestFarragutPutsACreatureWithHasteThatGoesUnderTheLibraryForACard(t *testing.T) {
	t.Parallel()

	var asked [][2]int
	g := mustGameChoosingAt(t, takingMost{asked: &asked}, farragutStart())

	mustPlayFirstAndResolve(t, g)
	if bears := mustPermanentNamed(t, g, 0, "Grizzly Bears"); !bears.Keywords.Has(model.KeywordHaste) {
		t.Error("Grizzly Bears has no haste, want haste")
	}

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	if got, want := names(g, g.Library(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Library(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Hand(0)), []string{"Swords to Plowshares", "Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// TestFarragutDrawsNothingForACreatureGoneBeforeTheEndStep checks "When you do": the creature exiled before the end step isn't put on the library.
func TestFarragutDrawsNothingForACreatureGoneBeforeTheEndStep(t *testing.T) {
	t.Parallel()

	var asked [][2]int
	g := mustGameChoosingAt(t, takingMost{asked: &asked}, farragutStart("Plains"))

	mustPlayFirstAndResolve(t, g)
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	plains := mustPermanentNamed(t, g, 0, "Plains").ID
	if err := g.TapForMana(0, plains, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana() returned unexpected error: %v", err)
	}
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("Hand(0) = %q, want none", names(g, got))
	}
}

// TestFarragutPutsNothingForAnOpponentsLand checks "a land you control": the creature card stays in hand as an opponent's land enters.
func TestFarragutPutsNothingForAnOpponentsLand(t *testing.T) {
	t.Parallel()

	start := farragutStart()
	start.Players[1] = engine.PlayerStart{Life: 20, Hand: []string{"Forest"}, Library: engine.NewLibrary("Island")}
	var asked [][2]int
	g := mustGameChoosingAt(t, takingMost{asked: &asked}, start)

	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if _, err := g.PlayLand(1, g.Hand(1)[0]); err != nil {
		t.Fatalf("PlayLand() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Forest", "Grizzly Bears", "Swords to Plowshares"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// TestFarragutFliesFromSevenChargeCounters checks its station symbol "7+: Flying".
func TestFarragutFliesFromSevenChargeCounters(t *testing.T) {
	t.Parallel()

	assertStationedAt(t, "U.S.S. Farragut, Bold Explorer", 7, [2]int{4, 4}, model.KeywordFlying)
}
