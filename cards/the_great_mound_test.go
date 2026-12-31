package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTheGreatMoundCreatesATappedIndestructibleVibraniumToken checks "{3}, {T}: Create a tapped Vibranium token." with its "indestructible".
func TestTheGreatMoundCreatesATappedIndestructibleVibraniumToken(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("The Great Mound"), lands("Forest", 3)...)...))

	mustActivateAndResolve(t, g, "The Great Mound", 1)

	token := mustPermanentNamed(t, g, 0, "Vibranium Token")
	if !token.Tapped || !token.Keywords.Has(model.KeywordIndestructible) || !token.Types.Has(model.CardTypeArtifact) {
		t.Errorf("the token is %v %v, tapped = %t, want a tapped indestructible artifact", token.Types, token.Keywords, token.Tapped)
	}
}

// TestAVibraniumTokensManaCastsNoNonartifactSpell checks "{T}: Add {C}. This mana can't be spent to cast a nonartifact spell." (106.6):
// it helps cast Sol Ring and activate an ability, not cast Grizzly Bears.
func TestAVibraniumTokensManaCastsNoNonartifactSpell(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		card  string
		lands int
		cast  bool
	}{
		{card: "Sol Ring", cast: true},
		{card: "Grizzly Bears", lands: 1},
		{card: "Grizzly Bears", lands: 2, cast: true},
	} {
		t.Run(tc.card, func(t *testing.T) {
			t.Parallel()

			g := mustGameWithAVibraniumToken(t, []string{tc.card}, lands("Forest", tc.lands))

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); (err == nil) != tc.cast {
				t.Errorf("CastSpell(0, %s) with %d Forests returned error %v, want it cast = %t", tc.card, tc.lands, err, tc.cast)
			}
		})
	}
	t.Run("an_ability", func(t *testing.T) {
		t.Parallel()

		g := mustGameWithAVibraniumToken(t, nil, permanentsNamed("Forest", "Nakia, Wakandan Operative"))
		nakia := mustPermanentNamed(t, g, 0, "Nakia, Wakandan Operative").ID

		mustActivateAndResolve(t, g, "Nakia, Wakandan Operative", 1, model.TargetObject(nakia))
	})
}

// mustGameWithAVibraniumToken is a game on player 0's turn in which they hold the cards, and control the permanents and a Vibranium token The Great Mound
// made the turn before, which has untapped since. Their Plains are tapped, so that they pay for nothing else.
func mustGameWithAVibraniumToken(t *testing.T, hand []string, permanents []engine.Permanent) *engine.Game {
	t.Helper()

	s := mainPhase(hand, append(append(permanentsNamed("The Great Mound"), lands("Plains", 3)...), permanents...)...)
	g := mustGameAt(t, s)
	mustActivateAndResolve(t, g, "The Great Mound", 1)
	mustPassTo(t, g, g.Turn()+2, model.StepPrecombatMain)
	mustActivateAndResolve(t, g, "The Great Mound", 1) // a second token, which stays tapped
	return g
}

// TestTheGreatMoundDrawsACard checks "{6}, {T}: Draw a card.".
func TestTheGreatMoundDrawsACard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("The Great Mound"), lands("Forest", 6)...)...))

	mustActivateAndResolve(t, g, "The Great Mound", 2)

	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want 1", got)
	}
}
