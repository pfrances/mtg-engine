package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// postStart is a start of player 0's main phase with a Trading Post, a Forest to activate it, a creature, another artifact, a card in hand, and an artifact card
// and a creature card in the graveyard.
func postStart() engine.Start {
	s := mainPhase([]string{"Island"}, permanentsNamed("Trading Post", "Forest", "Grizzly Bears", "Mind Stone")...)
	s.Players[0].Graveyard = []string{"Hedron Archive", "Hill Giant"}
	s.Players[1].Graveyard = []string{"Mind Stone"}
	return s
}

// postAbility activates the ability of the Trading Post with the choices and resolves it.
func postAbility(t *testing.T, g *engine.Game, ability int, choices engine.CastChoices) {
	t.Helper()

	mustActivate(t, g, "Trading Post", ability, choices)
	mustResolveStack(t, g)
}

// TestTradingPostDiscardsACardForFourLife checks "{1}, {T}, Discard a card: You gain 4 life.".
func TestTradingPostDiscardsACardForFourLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, postStart())

	postAbility(t, g, 0, engine.CastChoices{Paid: g.Hand(0)})

	if got := [2]int{lifeOfEach(g)[0], handSize(g)}; got != [2]int{24, 0} {
		t.Errorf("life and cards in hand = %v, want [24 0]", got)
	}
}

// TestTradingPostPaysALifeForAGoat checks "{1}, {T}, Pay 1 life: Create a 0/1 white Goat creature token.".
func TestTradingPostPaysALifeForAGoat(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, postStart())

	postAbility(t, g, 1, engine.CastChoices{})

	goat := mustPermanentNamed(t, g, 0, "Goat Token")
	if lifeOfEach(g)[0] != 19 || goat.Power != 0 || goat.Toughness != 1 || !goat.Colors.Has(model.ColorWhite) || !goat.Subtypes.Has("Goat") {
		t.Errorf("life %d, a %d/%d %v %v token, want 19 life and a 0/1 white Goat", lifeOfEach(g)[0], goat.Power, goat.Toughness, goat.Colors, goat.Subtypes)
	}
}

// TestTradingPostSacrificesACreatureToReturnAnArtifactCard checks "{1}, {T}, Sacrifice a creature: Return target artifact card from your graveyard to your hand.".
// An opponent's artifact card is no target.
func TestTradingPostSacrificesACreatureToReturnAnArtifactCard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, postStart())
	archive, giant := g.Graveyard(0)[0], g.Graveyard(0)[1]
	card := func(id model.ObjectID) [][]model.Target { return [][]model.Target{{model.TargetObject(id)}} }
	bears := []model.ObjectID{mustPermanentNamed(t, g, 0, "Grizzly Bears").ID}
	stone := []model.ObjectID{mustPermanentNamed(t, g, 0, "Mind Stone").ID}
	post := mustPermanentNamed(t, g, 0, "Trading Post").ID

	for name, c := range map[string]engine.CastChoices{
		"a creature card":           {Targets: card(giant), Paid: bears},
		"an opponent's artifact":    {Targets: card(g.Graveyard(1)[0]), Paid: bears},
		"sacrificing a noncreature": {Targets: card(archive), Paid: stone},
	} {
		if err := g.ActivateAbility(0, post, 2, c); err == nil {
			t.Fatalf("activating for %s returned no error", name)
		}
	}
	postAbility(t, g, 2, engine.CastChoices{Targets: card(archive), Paid: bears})

	if got := [3]int{countNamed(g, 0, "Grizzly Bears"), handSize(g), len(g.Graveyard(0))}; got != [3]int{0, 2, 2} {
		t.Errorf("Bears, cards in hand and in the graveyard = %v, want [0 2 2]", got)
	}
}

// TestTradingPostSacrificesAnArtifactToDraw checks "{1}, {T}, Sacrifice an artifact: Draw a card.".
func TestTradingPostSacrificesAnArtifactToDraw(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, postStart())
	post := mustPermanentNamed(t, g, 0, "Trading Post").ID

	bears := []model.ObjectID{mustPermanentNamed(t, g, 0, "Grizzly Bears").ID}
	if err := g.ActivateAbility(0, post, 3, engine.CastChoices{Paid: bears}); err == nil {
		t.Fatal("activating by sacrificing a creature returned no error")
	}
	postAbility(t, g, 3, engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Mind Stone").ID}})

	if got := [2]int{countNamed(g, 0, "Mind Stone"), handSize(g)}; got != [2]int{0, 2} {
		t.Errorf("Mind Stones and cards in hand = %v, want [0 2]", got)
	}
}
