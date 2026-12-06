package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const tobias = "Tobias Andrion" // a legendary creature

// keepChooser keeps the permanent *keep when the legend rule asks which one stays; the others of a choice are left to DefaultChooser.
func keepChooser(keep *engine.ObjectID) picker {
	return picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionKeepLegendary {
			return nil
		}
		return indexes(c, *keep)
	}}
}

// TestRule704_5j_TheRestOfTwoLegendaryPermanentsWithTheSameNameGoToTheGraveyard checks 704.5j, 205.4d: a player who controls two legendary permanents with the same name
// keeps the one they choose, and the other is put into its owner's graveyard.
func TestRule704_5j_TheRestOfTwoLegendaryPermanentsWithTheSameNameGoToTheGraveyard(t *testing.T) {
	t.Parallel()

	var keep engine.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepChooser(&keep))
	first := engine.PutOntoBattlefield(g, 0, tobias)
	second := engine.PutOntoBattlefield(g, 0, tobias)
	keep = second

	passAll(g)

	if !controls(g, 0, second) || controls(g, 0, first) {
		t.Errorf("Permanents(0) = %v, want only the second Tobias Andrion, the one chosen", g.Permanents(0))
	}
	if got, want := names(g, g.Graveyard(0)), []string{tobias}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule704_5j_TheChoiceIsTheirs checks 704.5j: the player chooses which one stays, so the first one can be the one put into the graveyard and the second can be kept,
// as well as the other way round.
func TestRule704_5j_TheChoiceIsTheirs(t *testing.T) {
	t.Parallel()

	var keep engine.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepChooser(&keep))
	first := engine.PutOntoBattlefield(g, 0, tobias)
	second := engine.PutOntoBattlefield(g, 0, tobias)
	keep = first

	passAll(g)

	if !controls(g, 0, first) || controls(g, 0, second) {
		t.Errorf("Permanents(0) = %v, want only the first Tobias Andrion, the one chosen", g.Permanents(0))
	}
}

// TestRule704_5j_PermanentsOfDifferentPlayersStay checks 704.5j: the rule counts what one player controls, so two with the same name under two players both stay.
func TestRule704_5j_PermanentsOfDifferentPlayersStay(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, tobias)
	theirs := engine.PutOntoBattlefield(g, 1, tobias)

	passAll(g)

	if !controls(g, 0, mine) || !controls(g, 1, theirs) {
		t.Errorf("Permanents = %v and %v, want a Tobias Andrion each", g.Permanents(0), g.Permanents(1))
	}
}

// TestRule704_5j_TheRestGoToTheirOwnersGraveyards checks 704.5j: the rest are put into their owners' graveyards, not their controller's.
func TestRule704_5j_TheRestGoToTheirOwnersGraveyards(t *testing.T) {
	t.Parallel()

	var keep engine.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepChooser(&keep))
	mine := engine.PutOntoBattlefield(g, 0, tobias)
	stolen := engine.PutOntoBattlefieldOwnedBy(g, 1, 0, tobias)
	keep = mine

	passAll(g)

	if got, want := names(g, g.Graveyard(1)), []string{tobias}; !slices.Equal(got, want) || controls(g, 0, stolen) {
		t.Errorf("Graveyard(1) = %q, want %q, the one player 1 owns and 0 controls", got, want)
	}
}

// TestRule704_5j_ACopyOfALegendaryPermanentIsSubjectToTheLegendRule checks 704.5j, 707.2, 707.9b: two Chameleons that entered as copies of a legendary creature are legendary
// permanents with the same name, Chameleon's, and one of them is put into the graveyard.
func TestRule704_5j_ACopyOfALegendaryPermanentIsSubjectToTheLegendRule(t *testing.T) {
	t.Parallel()

	var of engine.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, tobias)
	mustEnterChameleon(t, g)
	mustEnterChameleon(t, g)

	if got, want := names(g, g.Graveyard(0)), []string{chameleon}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got, want := len(g.Permanents(0)), 2; got != want {
		t.Errorf("len(Permanents(0)) = %d, want %d: Tobias Andrion and one Chameleon", got, want)
	}
}

// TestRule704_5j_ATokenAndACardWithTheSameNameAreSubjectToTheLegendRule checks 704.5j: a token is a legendary permanent too, and ceases to exist in the graveyard (704.5d).
func TestRule704_5j_ATokenAndACardWithTheSameNameAreSubjectToTheLegendRule(t *testing.T) {
	t.Parallel()

	var keep engine.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepChooser(&keep))
	card := engine.PutOntoBattlefield(g, 0, tobias)
	token := engine.PutTokenOntoBattlefield(g, 0, tobias)
	keep = card

	passAll(g)

	if controls(g, 0, token) || !controls(g, 0, card) {
		t.Errorf("Permanents(0) = %v, want only the card, the one chosen", g.Permanents(0))
	}
}
