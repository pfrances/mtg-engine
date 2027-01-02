package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestShurisFabricatorCreatesTwoTappedVibraniumTokensAsItEnters checks "When this artifact enters, create two tapped Vibranium tokens.":
// both are tapped.
func TestShurisFabricatorCreatesTwoTappedVibraniumTokensAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Shuri's Fabricator"}, lands("Forest", 4)...))

	mustCastAndResolve(t, g, "Shuri's Fabricator")
	mustResolveStack(t, g)

	tokens := 0
	for _, id := range g.Permanents(0) {
		if o := mustObject(t, g, id); o.Name == "Vibranium Token" {
			tokens++
			if !o.Token || !o.Tapped {
				t.Errorf("Vibranium: token %t, tapped %t, want true, true", o.Token, o.Tapped)
			}
		}
	}
	if tokens != 2 {
		t.Errorf("Vibranium tokens = %d, want 2", tokens)
	}
}

// TestShurisFabricatorReturnsAnArtifactCardOfYoursWithAFinalityCounter checks "{6}, {T}: Return target artifact card from your graveyard to the battlefield with a
// finality counter on it.": neither a card that is no artifact nor an opponent's artifact card can be targeted.
func TestShurisFabricatorReturnsAnArtifactCardOfYoursWithAFinalityCounter(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(lands("Forest", 6), "Shuri's Fabricator")...)
	s.Players[0].Graveyard = []string{"Porcelain Legionnaire", "Grizzly Bears"}
	s.Players[1].Graveyard = []string{"Darksteel Myr"}
	g := mustGameAt(t, s)
	fabricator := mustPermanentNamed(t, g, 0, "Shuri's Fabricator").ID
	legionnaire, bears, myr := g.Graveyard(0)[0], g.Graveyard(0)[1], g.Graveyard(1)[0]
	for _, id := range []model.ObjectID{bears, myr} {
		assertCantActivate(t, g, "Shuri's Fabricator", 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(id)}}})
	}

	mustActivateAndResolve(t, g, "Shuri's Fabricator", 1, model.TargetObject(legionnaire))

	if got := mustPermanentNamed(t, g, 0, "Porcelain Legionnaire").Counters.Of(model.CounterKindFinality); got != 1 {
		t.Errorf("finality counters on Porcelain Legionnaire = %d, want 1", got)
	}
	if !mustObject(t, g, fabricator).Tapped {
		t.Errorf("Shuri's Fabricator is untapped after its ability")
	}
	if slices.Contains(g.Graveyard(0), legionnaire) {
		t.Errorf("Porcelain Legionnaire is still in the graveyard")
	}
}

// TestShurisFabricatorsFinalityCounterCanBePutByAnEffectToo checks 122.1h, 122.6a: the counter the returned creature enters with is one player 0 put on it,
// which Captain Marvel puts on herself too.
func TestShurisFabricatorsFinalityCounterCanBePutByAnEffectToo(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(lands("Forest", 6), "Shuri's Fabricator", captainMarvel)...)
	s.Players[0].Graveyard = []string{"Porcelain Legionnaire"}
	g := mustGameAt(t, s)

	mustActivateAndResolve(t, g, "Shuri's Fabricator", 1, model.TargetObject(g.Graveyard(0)[0]))
	mustResolveStack(t, g)

	if got := countersOnNamed(g, 0, captainMarvel, model.CounterKindFinality); got != 1 {
		t.Errorf("finality counters on %s = %d, want 1", captainMarvel, got)
	}
}

// TestShurisFabricatorIsActivatedOnlyAsASorcery checks "Activate only as a sorcery.".
func TestShurisFabricatorIsActivatedOnlyAsASorcery(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(lands("Forest", 6), "Shuri's Fabricator")...)
	s.Step = model.StepUpkeep
	s.Players[0].Graveyard = []string{"Porcelain Legionnaire"}
	g := mustGameAt(t, s)

	assertCantActivate(t, g, "Shuri's Fabricator", 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Graveyard(0)[0])}}})
}
