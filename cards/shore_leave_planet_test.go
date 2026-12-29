package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestShoreLeavePlanetBecomesACreatureUntilEndOfTurn checks "{4}{U}: This land becomes a copy of target creature you control until end of turn, except it isn't legendary and
// it's a Robot artifact in addition to its other types.": it stays the same permanent, and the copy effect ends with the turn (707.4, 514.2).
func TestShoreLeavePlanetBecomesACreatureUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: []string{"Island"}}, {Life: 20, Library: []string{"Island", "Island"}}},
		Battlefield: []engine.Permanent{
			{Card: "Shore Leave Planet"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"},
			{Card: "Kurn, Son of Mogh"},
		},
	})
	planet := g.Permanents(0)[0]
	kurn := g.Permanents(0)[6]
	if err := g.ActivateAbility(0, planet, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(kurn)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Shore Leave Planet, 2) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	copied, _ := g.Object(planet)
	if copied.Name != "Kurn, Son of Mogh" || copied.Supertypes.Has(model.SupertypeLegendary) || copied.Types.Has(model.CardTypeLand) ||
		!copied.Types.Has(model.CardTypeArtifact) || !copied.Types.Has(model.CardTypeCreature) || !copied.Subtypes.Has("Robot") || !copied.Subtypes.Has("Klingon") {
		t.Errorf("the Planet is %q %v %v %v, want a nonlegendary Robot artifact creature copy of Kurn", copied.Name, copied.Supertypes, copied.Types, copied.Subtypes)
	}

	mustPassTo(t, g, 4, model.StepUpkeep)
	reverted, _ := g.Object(planet)
	if reverted.Name != "Shore Leave Planet" || !reverted.Types.Has(model.CardTypeLand) || reverted.Types.Has(model.CardTypeCreature) {
		t.Errorf("the Planet is %q %v the next turn, want the land again", reverted.Name, reverted.Types)
	}
}

// TestShoreLeavePlanetCopyingKudoSetsPowerAfterTurnToFrog checks 613.7a: the Planet's static ability of Kudo is created by the copy effect, after Turn to Frog made
// Hill Giant 1/1, so its 2/2 applies last.
func TestShoreLeavePlanetCopyingKudoSetsPowerAfterTurnToFrog(t *testing.T) {
	t.Parallel()

	island := engine.Permanent{Card: "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Turn to Frog"}, Library: []string{"Island"}}, {Life: 20, Library: []string{"Island"}}},
		Battlefield: []engine.Permanent{
			{Card: "Shore Leave Planet"}, {Card: "Kudo, King Among Bears"}, {Card: "Hill Giant"},
			island, island, island, island, island, island, island,
		},
	})
	permanents := g.Permanents(0)
	planet, kudo, giant := permanents[0], permanents[1], permanents[2]
	mustCastAt(t, g, giant)
	if err := g.ActivateAbility(0, planet, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(kudo)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Shore Leave Planet, 2) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustObject(t, g, giant).Power; got != 2 {
		t.Errorf("Power of Hill Giant = %d, want 2: the Planet's ability is the latest", got)
	}
}
