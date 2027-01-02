package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPlanetKillerGrowsWithTheLandsOfThePlayerItDealsDamageTo checks "Whenever this creature deals combat damage to a player, put a +1/+1 counter on it for
// each land that player controls.": their three lands, not its controller's one.
func TestPlanetKillerGrowsWithTheLandsOfThePlayerItDealsDamageTo(t *testing.T) {
	t.Parallel()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}, Battlefield: permanentsNamed("Planet Killer", "Island")}
	for range 3 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest", Owner: 1, EnteredUnder: 1})
	}
	g := mustGameAt(t, s)
	killer := mustPermanentNamed(t, g, 0, "Planet Killer").ID

	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: killer, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	mustPassTo(t, g, 3, model.StepEndOfCombat)

	if got := mustPermanentNamed(t, g, 0, "Planet Killer").Counters.Of(model.CounterKindPlusOnePlusOne); got != 3 {
		t.Errorf("Planet Killer has %d +1/+1 counters, want 3", got)
	}
}

// TestPlanetKillerFliesIndestructibleAndAttacks checks "Flying, indestructible. This creature attacks each combat if able.".
func TestPlanetKillerFliesIndestructibleAndAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: permanentsNamed("Planet Killer"),
	})
	killer := mustPermanentNamed(t, g, 0, "Planet Killer")
	if !killer.Keywords.Has(model.KeywordFlying) || !killer.Keywords.Has(model.KeywordIndestructible) {
		t.Errorf("Planet Killer keywords = %v, want flying and indestructible", killer.Keywords)
	}

	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	if err := g.DeclareAttackers(0, nil); err == nil {
		t.Error("DeclareAttackers(0, nil) returned no error, want one")
	}
}
