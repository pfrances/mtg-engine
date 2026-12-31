package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAdaptiveOmnitoolGivesPlusOnePlusOneForEachArtifact checks "Equipped creature gets +1/+1 for each artifact you control.".
func TestAdaptiveOmnitoolGivesPlusOnePlusOneForEachArtifact(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(append(permanentsNamed("Adaptive Omnitool", "Grizzly Bears", "Sol Ring"), lands("Forest", 3)...), theirs("Sol Ring")...)...))

	mustActivateAndResolve(t, g, "Adaptive Omnitool", 2, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))

	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{4, 4} {
		t.Errorf("Grizzly Bears is %v, want [4 4]", got)
	}
}

// TestAdaptiveOmnitoolPutsAnArtifactCardOfTheTopSixIntoHand checks "Whenever equipped creature attacks, look at the top six cards of your library. You may reveal an
// artifact card from among them and put it into your hand. Put the rest on the bottom of your library in a random order.": the seventh card is not looked at.
func TestAdaptiveOmnitoolPutsAnArtifactCardOfTheTopSixIntoHand(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		chooser engine.Chooser
		library []string // the top one last
		hand    []string
	}{
		{name: "an artifact", chooser: engine.DefaultChooser{}, library: []string{"Island", "Sol Ring", "Forest", "Forest", "Forest", "Forest", "Forest"}, hand: []string{"Sol Ring"}},
		{name: "declined", chooser: decliner{declined: []model.Action{model.ActionPutIntoHand}}, library: []string{"Island", "Sol Ring", "Forest", "Forest", "Forest", "Forest", "Forest"}},
		{name: "the artifact seventh", chooser: engine.DefaultChooser{}, library: []string{"Sol Ring", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}},
	} {
		s := mainPhase(nil, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Adaptive Omnitool", AttachedTo: 1})
		s.Players[0].Library = engine.NewLibrary(test.library...)
		g := mustGameChoosingAt(t, test.chooser, s)

		mustAttackWithFirstAndResolve(t, g)

		if got := names(g, g.Hand(0)); !slices.Equal(got, test.hand) {
			t.Errorf("%s: Hand(0) = %q, want %q", test.name, got, test.hand)
		}
		if got := len(g.Library(0)) + len(g.Hand(0)); got != 7 {
			t.Errorf("%s: %d cards in library and hand, want 7", test.name, got)
		}
	}
}

// TestAdaptiveOmnitoolLooksAtNothingAsAnotherCreatureAttacks checks "Whenever equipped creature attacks".
func TestAdaptiveOmnitoolLooksAtNothingAsAnotherCreatureAttacks(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Hill Giant"}, engine.Permanent{Card: "Adaptive Omnitool", AttachedTo: 2})
	s.Players[0].Library = engine.NewLibrary("Sol Ring")
	g := mustGameAt(t, s)

	mustAttackWithFirstAndResolve(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("hand = %d cards, want 0", got)
	}
}

// TestAdaptiveOmnitoolIsNotEquippedWithTwoMana checks "Equip {3}".
func TestAdaptiveOmnitoolIsNotEquippedWithTwoMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Adaptive Omnitool", "Grizzly Bears"), lands("Forest", 2)...)...))

	assertCantActivate(t, g, "Adaptive Omnitool", 2, targetingObject(g.Permanents(0)[1]))
}
