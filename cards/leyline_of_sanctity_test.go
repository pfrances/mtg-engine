package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLeylineOfSanctityBeginsTheGameOnTheBattlefield checks 103.6a: the player whose opening hand holds it may begin the game with it on the battlefield,
// and an opponent can't target them from the first turn on.
func TestLeylineOfSanctityBeginsTheGameOnTheBattlefield(t *testing.T) {
	t.Parallel()

	catalog, err := sharedCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	mountains := append([]string{"Lightning Bolt"}, slices.Repeat([]string{"Mountain"}, 6)...)
	leyline := append([]string{"Leyline of Sanctity"}, slices.Repeat([]string{"Plains"}, 6)...)
	g, err := engine.NewGame(engine.Config{
		Format: model.FormatNoCommander, Catalog: catalog,
		Checks: engine.Checks{Replay: true, Cards: true, Choices: true, RecomputeEvery: 1, Report: func(err error) { t.Error(err) }},
	}, []engine.Deck{{Library: mountains}, {Library: leyline}})
	if err != nil {
		t.Fatalf("NewGame() returned unexpected error: %v", err)
	}

	if got := names(g, g.Permanents(1)); !slices.Equal(got, []string{"Leyline of Sanctity"}) {
		t.Fatalf("permanents of player 1 = %q, want Leyline of Sanctity", got)
	}
	mustPassTo(t, g, 1, model.StepPrecombatMain)
	landsPlayedThisTurn(g)
	bolt := g.Hand(0)[slices.Index(names(g, g.Hand(0)), "Lightning Bolt")]
	if err := g.CastSpell(0, bolt, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err == nil {
		t.Error("CastSpell() at the controller of Leyline of Sanctity returned no error, want one")
	}
	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(0))
}
