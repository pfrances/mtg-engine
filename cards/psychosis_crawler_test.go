package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPsychosisCrawlerIsAsBigAsItsControllersHand checks "Psychosis Crawler's power and toughness are each equal to the number of cards in your hand.".
func TestPsychosisCrawlerIsAsBigAsItsControllersHand(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Forest", "Island"}, permanentsNamed("Psychosis Crawler")...)
	s.Players[1].Hand = []string{"Forest"}
	g := mustGameAt(t, s)

	if got := powerToughness(t, g, "Psychosis Crawler"); got != [2]int{2, 2} {
		t.Errorf("Psychosis Crawler is %v, want [2 2]", got)
	}
}

// TestPsychosisCrawlerHasEachOpponentLoseLifeAsItsControllerDraws checks "Whenever you draw a card, each opponent loses 1 life.".
func TestPsychosisCrawlerHasEachOpponentLoseLifeAsItsControllerDraws(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		drawer model.PlayerID
		life   []int
	}{{drawer: 0, life: []int{20, 19, 19}}, {drawer: 1, life: []int{20, 20, 20}}} {
		s := mainPhase(nil, permanentsNamed("Psychosis Crawler", "Forest")...)
		s.Players = append(s.Players, engine.PlayerStart{Life: 20})
		s.Players[0].Hand = []string{"Forest"} // the Crawler stays alive without the card cast
		s.Active = test.drawer
		s.Players[test.drawer].Hand = append(s.Players[test.drawer].Hand, "Opt")
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Island", Owner: test.drawer, EnteredUnder: test.drawer})
		g := mustGameAt(t, s)
		opt := g.Hand(test.drawer)[slices.Index(names(g, g.Hand(test.drawer)), "Opt")]
		if err := g.CastSpell(test.drawer, opt, engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(%d, Opt) returned unexpected error: %v", test.drawer, err)
		}
		mustResolveStack(t, g)

		if got := lifeOfEach(g); !slices.Equal(got, test.life) {
			t.Errorf("as player %d draws, life totals = %v, want %v", test.drawer, got, test.life)
		}
	}
}
