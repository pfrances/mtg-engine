package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const tchaka = "T'Chaka, Venerable King"

// TestTchakaTakesAnArtifactOrALandAmongTheMilledCards checks "When T'Chaka enters, mill three cards, then you may put an artifact or land card from among the
// milled cards into your hand.".
func TestTchakaTakesAnArtifactOrALandAmongTheMilledCards(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		top     []string // the library, from the bottom
		chooser engine.Chooser
		hand    []string
	}{
		{[]string{"Grizzly Bears", "Sol Ring", "Grizzly Bears"}, nil, []string{"Sol Ring"}},
		{[]string{"Grizzly Bears", "Forest", "Grizzly Bears"}, nil, []string{"Forest"}},
		{[]string{"Grizzly Bears", "Forest", "Grizzly Bears"}, decliner{declined: []model.Action{model.ActionPutIntoHand}}, nil},
		{[]string{"Grizzly Bears", "Grizzly Bears", "Grizzly Bears"}, nil, nil},
	} {
		s := mainPhase([]string{tchaka}, permanentsNamed("Forest", "Plains")...)
		s.Players[0].Library = engine.NewLibrary(c.top...)
		s.Players[0].Graveyard = []string{"Sol Ring"} // already there: not among the milled cards
		g := mustGameChoosingAt(t, c.chooser, s)

		mustCastFromHandAndResolve(t, g)

		if got := names(g, g.Hand(0)); !slices.Equal(got, c.hand) {
			t.Errorf("Hand(0) = %q after milling %q, want %q", got, c.top, c.hand)
		}
		if got, want := len(g.Graveyard(0)), 4-len(c.hand); got != want {
			t.Errorf("cards in the graveyard = %d after milling %q, want %d", got, c.top, want)
		}
	}
}

// TestTchakaInTheGraveyardMakesYouTheMonarchWhileYouControlYourCommander checks "{3}, Exile this card from your graveyard: You become the monarch. Activate only
// if you control your commander.".
func TestTchakaInTheGraveyardMakesYouTheMonarchWhileYouControlYourCommander(t *testing.T) {
	t.Parallel()

	start := func() engine.Start {
		commander := []engine.Commander{{Card: "Tobias Andrion"}}
		return engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{
				{Life: 40, Commanders: commander, Graveyard: []string{tchaka}},
				{Life: 40, Commanders: commander},
			},
			Battlefield: permanentsNamed("Plains", "Plains", "Plains", "Island", "Island", "Forest", "Forest", "Forest"),
		}
	}

	g := mustGameOfFormatAt(t, model.FormatCommander, leavingCommandersWhereTheyGo{}, start())
	if err := g.ActivateAbility(0, g.Graveyard(0)[0], 1, engine.CastChoices{}); err == nil {
		t.Error("activating T'Chaka without controlling your commander returned no error, want it refused")
	}

	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Tobias Andrion) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if err := g.ActivateAbility(0, g.Graveyard(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, T'Chaka) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if p, ok := g.Monarch(); !ok || p != 0 {
		t.Errorf("Monarch() = %d, %t, want player 0", p, ok)
	}
	wantExiled(t, g, tchaka)
}
