package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAncestralCommunionIsCopiedWhileYouControlYourCommander checks "When you cast this spell while you control your commander, copy this spell. You may choose a
// new target for the copy.".
func TestAncestralCommunionIsCopiedWhileYouControlYourCommander(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		permanents []engine.Permanent
		want       []string
	}{
		"your commander":          {permanentsNamed("Tobias Andrion"), []string{"Grizzly Bears", "Hill Giant"}},
		"no commander":            {nil, []string{"Grizzly Bears"}},
		"an opponent's commander": {theirs("Lyra Dawnbringer"), []string{"Grizzly Bears"}},
	} {
		s := marshalStart("Tobias Andrion", "Lyra Dawnbringer", append(lands("Forest", 2), c.permanents...)...)
		s.Players[0].Hand = []string{"Ancestral Communion"}
		s.Players[0].Graveyard = []string{"Hill Giant", "Grizzly Bears"}
		g := mustGameOfFormatAt(t, model.FormatCommander, targeting{"Hill Giant"}, s)

		mustCast(t, g, "Ancestral Communion", model.TargetObject(g.Graveyard(0)[1]))
		mustResolveStack(t, g)

		got := slices.Sorted(slices.Values(names(g, g.Hand(0))))
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: Hand(0) = %q, want %q", name, got, c.want)
		}
	}
}

// TestAncestralCommunionTargetsOnlyAPermanentCardOfYourGraveyard checks "target permanent card from your graveyard".
func TestAncestralCommunionTargetsOnlyAPermanentCardOfYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Ancestral Communion"}, lands("Forest", 2)...)
	s.Players[0].Graveyard = []string{"Opt"}
	s.Players[1].Graveyard = []string{"Grizzly Bears"}
	g := mustGameAt(t, s)

	for name, target := range map[string]model.ObjectID{"an instant card": g.Graveyard(0)[0], "a card of an opponent's graveyard": g.Graveyard(1)[0]} {
		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(target)}}})
		if err == nil {
			t.Errorf("CastSpell targeting %s returned no error", name)
		}
	}
}
