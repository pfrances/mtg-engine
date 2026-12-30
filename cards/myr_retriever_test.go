package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestMyrRetrieverReturnsAnotherArtifactCardOfYourGraveyardAsItDies checks "When this creature dies, return another target artifact card from your graveyard to your hand.":
// not itself, another Myr Retriever being another card, nor a card that is no artifact, nor an opponent's.
func TestMyrRetrieverReturnsAnotherArtifactCardOfYourGraveyardAsItDies(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		graveyard, theirs []string
		want              []string
	}{
		{graveyard: []string{"Grizzly Bears", "Sol Ring"}, want: []string{"Sol Ring"}},
		{graveyard: []string{"Myr Retriever"}, want: []string{"Myr Retriever"}},
		{graveyard: []string{"Grizzly Bears"}, theirs: []string{"Sol Ring"}},
	} {
		s := mainPhase([]string{"Day of Judgment"}, permanentsNamed("Myr Retriever", "Plains", "Plains", "Plains", "Plains")...)
		s.Players[0].Graveyard, s.Players[1].Graveyard = test.graveyard, test.theirs
		g := mustGameChoosingAt(t, targeting{"Myr Retriever", "Sol Ring", "Grizzly Bears"}, s)

		if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(0, Day of Judgment) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		if got := names(g, g.Hand(0)); !slices.Equal(got, test.want) {
			t.Errorf("with %q in the graveyard, Hand(0) = %q, want %q", test.graveyard, got, test.want)
		}
	}
}

// TestMyrRetrieverReturnsAnotherMyrRetrieverThatDiesWithIt checks that "another" is another object, not another name (201.5): of two that die together,
// each returns the other.
func TestMyrRetrieverReturnsAnotherMyrRetrieverThatDiesWithIt(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Day of Judgment"}, permanentsNamed("Myr Retriever", "Myr Retriever", "Plains", "Plains", "Plains", "Plains")...))

	mustCastAndResolve(t, g, "Day of Judgment")

	if got, want := names(g, g.Hand(0)), []string{"Myr Retriever", "Myr Retriever"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
