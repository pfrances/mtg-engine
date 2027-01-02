package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestKarnLivingLegacyEmblemDealsDamageForEachArtifactTapped checks "−7: You get an emblem with "Tap an untapped artifact you control: This emblem deals 1 damage to any
// target."": the ability is activated once with Sol Ring and once with Darksteel Myr, and deals 1 damage each time.
func TestKarnLivingLegacyEmblemDealsDamageForEachArtifactTapped(t *testing.T) {
	t.Parallel()

	g, emblem := mustGetKarnLivingLegacyEmblem(t, engine.Permanent{Card: "Sol Ring"}, engine.Permanent{Card: "Darksteel Myr"})

	for _, artifact := range g.Permanents(0) { // Karn, out of loyalty, is gone
		mustActivateKarnsEmblem(t, g, emblem, artifact)
		mustResolveStack(t, g)
	}

	if got := mustPlayer(t, g, 1).Life; got != 18 {
		t.Errorf("Player(1).Life = %d, want 18", got)
	}
}

// TestRule114_5_GrandAbolisherDoesntReachAnEmblemsAbility checks 114.5 and 602.5: during player 1's turn, their Grand Abolisher keeps player 0 from activating abilities
// of artifacts, creatures and enchantments, and the emblem of Karn, Living Legacy, no permanent, is none of those.
func TestRule114_5_GrandAbolisherDoesntReachAnEmblemsAbility(t *testing.T) {
	t.Parallel()

	g, emblem := mustGetKarnLivingLegacyEmblem(t, engine.Permanent{Card: "Sol Ring"}, engine.Permanent{Card: "Grand Abolisher", Owner: 1})
	mustPassTo(t, g, 4, model.StepEnd)
	mustPass(t, g, 1) // player 0 has priority in player 1's end step

	mustActivateKarnsEmblem(t, g, emblem, g.Permanents(0)[0])
}

// mustGetKarnLivingLegacyEmblem starts a game of player 0's turn with Karn, Living Legacy at 7 loyalty before the other permanents, has player 0 activate its −7,
// and returns the game and the emblem.
func mustGetKarnLivingLegacyEmblem(t *testing.T, others ...engine.Permanent) (*engine.Game, model.ObjectID) {
	t.Helper()

	library := []string{"Swamp", "Swamp", "Swamp"}
	karn := engine.Permanent{Card: "Karn, Living Legacy", Counters: model.CountersOf(model.CounterKindLoyalty, 7)}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: append([]engine.Permanent{karn}, others...),
	})
	if err := g.ActivateAbility(0, g.Permanents(0)[0], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Karn, −7) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	emblems := g.CommandZone(0)
	if len(emblems) != 1 {
		t.Fatalf("CommandZone(0) = %v, want the emblem", emblems)
	}
	return g, emblems[0]
}

// mustActivateKarnsEmblem has player 0 activate the ability of the emblem at player 1, tapping the artifact.
func mustActivateKarnsEmblem(t *testing.T, g *engine.Game, emblem, artifact model.ObjectID) {
	t.Helper()

	choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}, Paid: []model.ObjectID{artifact}}
	if err := g.ActivateAbility(0, emblem, 0, choices); err != nil {
		t.Fatalf("ActivateAbility(0, emblem) returned unexpected error: %v", err)
	}
}
