package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestAngelOfTheRuinsExilesUpToTwoArtifactsAndEnchantments checks "When this creature enters, exile up to two target artifacts and/or enchantments.":
// two of the three here, and no creature that isn't one.
func TestAngelOfTheRuinsExilesUpToTwoArtifactsAndEnchantments(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Angel of the Ruins"}, with(theirs("Glorious Anthem", "Grizzly Bears", "Charcoal Diamond"),
		"Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Marble Diamond")...)
	g := mustGameChoosingAt(t, allTargets{}, s)

	mustCastAndResolve(t, g, "Angel of the Ruins")

	exiled := slices.Sorted(slices.Values(names(g, g.Exile())))
	if want := []string{"Glorious Anthem", "Marble Diamond"}; !slices.Equal(exiled, want) {
		t.Errorf("Exile() = %q, want %q", exiled, want)
	}
	if got := countNamed(g, 1, "Grizzly Bears"); got != 1 {
		t.Errorf("player 1 controls %d Grizzly Bears, want 1", got)
	}
}

// TestAngelOfTheRuinsTargetsArtifactsAndEnchantmentsOnly checks "artifacts and/or enchantments": neither a creature nor a land, and the Angel itself, an artifact.
func TestAngelOfTheRuinsTargetsArtifactsAndEnchantmentsOnly(t *testing.T) {
	t.Parallel()

	var offered []string
	g := mustGameChoosingAt(t, seeingTargets{&offered}, mainPhase([]string{"Angel of the Ruins"}, with(theirs("Grizzly Bears", "Glorious Anthem"),
		"Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Marble Diamond")...))

	mustCastAndResolve(t, g, "Angel of the Ruins")

	slices.Sort(offered)
	if want := []string{"Angel of the Ruins", "Glorious Anthem", "Marble Diamond"}; !slices.Equal(offered, want) {
		t.Errorf("targets = %q, want %q", offered, want)
	}
}

// TestAngelOfTheRuinsIsPlainscycled checks "Plainscycling {2}": a Plains card, basic or not, and no other land.
func TestAngelOfTheRuinsIsPlainscycled(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, searchStart("Angel of the Ruins", "Forest", "Irrigated Farmland"))

	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(plainscycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Irrigated Farmland"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Angel of the Ruins"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}
