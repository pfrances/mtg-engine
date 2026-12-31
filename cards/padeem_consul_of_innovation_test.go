package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPadeemGivesHexproofToTheArtifactsOfItsController checks "Artifacts you control have hexproof.".
func TestPadeemGivesHexproofToTheArtifactsOfItsController(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Padeem, Consul of Innovation", "Sol Ring", "Grizzly Bears"), theirs("Silver Myr")...)...))

	for _, test := range []struct {
		player model.PlayerID
		name   string
		want   bool
	}{{0, "Sol Ring", true}, {0, "Grizzly Bears", false}, {1, "Silver Myr", false}} {
		if got := mustPermanentNamed(t, g, test.player, test.name).Keywords.Has(model.KeywordHexproof); got != test.want {
			t.Errorf("%s has hexproof = %t, want %t", test.name, got, test.want)
		}
	}
}

// TestPadeemDrawsWithTheArtifactOfTheGreatestManaValue checks "At the beginning of your upkeep, if you control the artifact with the greatest mana value or tied for the
// greatest mana value, draw a card.".
func TestPadeemDrawsWithTheArtifactOfTheGreatestManaValue(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name          string
		yours, theirs []string
		want          int
	}{
		{name: "the greatest", yours: []string{"Hedron Archive"}, theirs: []string{"Sol Ring"}, want: 1},
		{name: "tied", yours: []string{"Sol Ring"}, theirs: []string{"Sol Ring"}, want: 1},
		{name: "an opponent's is greater", yours: []string{"Sol Ring"}, theirs: []string{"Hedron Archive"}, want: 0},
		{name: "no artifact of yours", theirs: []string{"Sol Ring"}, want: 0},
		{name: "no artifact", want: 0},
	} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepUntap,
			Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest")}, {Life: 20}},
			Battlefield: append(permanentsNamed(append([]string{"Padeem, Consul of Innovation"}, test.yours...)...), theirs(test.theirs...)...),
		})
		mustPassTo(t, g, 3, model.StepUpkeep)
		mustResolveStack(t, g)

		if got := handSize(g); got != test.want {
			t.Errorf("%s: hand = %d cards, want %d", test.name, got, test.want)
		}
	}
}
