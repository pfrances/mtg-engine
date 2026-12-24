package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSpotCreatesAFoodAsItOrAnotherNontokenLegendaryPermanentYouControlEnters checks "Whenever Spot or another nontoken legendary permanent you control enters, create a Food token.".
func TestSpotCreatesAFoodAsItOrAnotherNontokenLegendaryPermanentYouControlEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Spot, Felis catus", "Commander William Riker", "Grizzly Bears"}}, {Life: 20}},
		Battlefield: permanentsNamed("Plains", "Plains", "Plains", "Mountain", "Plains", "Plains", "Forest", "Forest"),
	})

	for card, want := range [...]struct {
		card  string
		foods int
	}{{"Spot, Felis catus", 1}, {"Commander William Riker", 2}, {"Grizzly Bears", 2}} {
		mustCast(t, g, want.card)
		mustResolveStack(t, g)

		if got := permanentsCount(g, "Food Token"); got != want.foods {
			t.Errorf("after cast %d, of %s, there are %d Food tokens, want %d", card, want.card, got, want.foods)
		}
	}
}

// TestSpotSacrificesAFoodToDestroyAnArtifact checks "{4}, Sacrifice a Food: Destroy target artifact.".
func TestSpotSacrificesAFoodToDestroyAnArtifact(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Spot, Felis catus"}}, {Life: 20}},
		Battlefield: append(permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains"),
			engine.Permanent{Card: "Sol Ring", Owner: 1, EnteredUnder: 1}),
	})
	mustCast(t, g, "Spot, Felis catus")
	mustResolveStack(t, g)
	spot, ring := mustPermanentNamed(t, g, 0, "Spot, Felis catus"), mustPermanentNamed(t, g, 1, "Sol Ring")

	choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(ring.ID)}}, Paid: []model.ObjectID{spot.ID}}
	if err := g.ActivateAbility(0, spot.ID, 2, choices); err == nil {
		t.Error("ActivateAbility(0, Spot) sacrificing Spot, no Food, returned nil, want an error")
	}

	choices.Paid = []model.ObjectID{mustPermanentNamed(t, g, 0, "Food Token").ID}
	if err := g.ActivateAbility(0, spot.ID, 2, choices); err != nil {
		t.Fatalf("ActivateAbility(0, Spot) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := permanentsCount(g, "Sol Ring") + permanentsCount(g, "Food Token"); got != 0 {
		t.Errorf("%d of Sol Ring and the Food token are on the battlefield, want neither", got)
	}
}

// TestSpotCreatesNoFoodForALegendaryToken checks "another nontoken legendary permanent": the token copy of a legendary creature that Fractured Identity
// gives you enters without a Food.
func TestSpotCreatesNoFoodForALegendaryToken(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Fractured Identity"}}, {Life: 20}},
		Battlefield: append(permanentsNamed("Spot, Felis catus", "Island", "Island", "Plains", "Plains", "Plains"),
			engine.Permanent{Card: "Commander William Riker", Owner: 1, EnteredUnder: 1}),
	})

	mustCast(t, g, "Fractured Identity", model.TargetObject(mustPermanentNamed(t, g, 1, "Commander William Riker").ID))
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Commander William Riker")
	if got := permanentsCount(g, "Food Token"); got != 0 {
		t.Errorf("%d Food tokens, want none", got)
	}
}
