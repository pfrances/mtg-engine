package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestThrashingBrontodonSacrificesItselfToDestroyAnArtifact checks "{1}, Sacrifice this creature: Destroy target artifact or enchantment.".
func TestThrashingBrontodonSacrificesItselfToDestroyAnArtifact(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(append(forests(1), opponents("Sol Ring")...), "Thrashing Brontodon")...))
	brontodon := mustPermanentNamed(t, g, 0, "Thrashing Brontodon").ID

	if err := g.ActivateAbility(0, brontodon, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 1, "Sol Ring").ID)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Thrashing Brontodon) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := permanentsCount(g, "Sol Ring") + permanentsCount(g, "Thrashing Brontodon"); got != 0 {
		t.Errorf("Sol Ring and Brontodon on the battlefield = %d, want 0", got)
	}
}
