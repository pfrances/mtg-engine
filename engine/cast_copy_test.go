package engine_test

// Casting a copy of a card (707.12): Shiko, Paragon of the Way exiles a card from its controller's graveyard, copies it and may cast the copy without paying its mana cost.

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

const (
	shiko        = "Shiko, Paragon of the Way"
	heartlessAct = "Heartless Act"
)

// shikoEnters has player 0 cast Shiko with the cards in their graveyard, and everyone pass until its enters trigger resolved. The players choose as the chooser does, nil being DefaultChooser.
func shikoEnters(t *testing.T, chooser engine.Chooser, graveyard ...string) *engine.Game {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, chooser)
	engine.PutOntoBattlefield(g, 1, bears) // a creature for Heartless Act to target
	for _, name := range graveyard {
		engine.PutInGraveyard(g, 0, name)
	}
	mustCastWith(t, g, 0, shiko, engine.CastChoices{}, engine.ColorBlue, engine.ColorRed, engine.ColorWhite, engine.ColorColorless, engine.ColorColorless)
	passAll(g) // Shiko resolves, and its trigger is put on the stack
	passAll(g) // the trigger resolves
	return g
}

// TestRule707_12_ACopyOfACardIsCastWhileTheCardStaysWhereItIs checks 707.12, 608.2g, 118.9: Shiko exiles Heartless Act from the graveyard and has player 0 cast a copy of it
// without paying its mana cost (Shiko used all the mana the player had): the copy is a spell on the stack, and the card, which isn't the copy, stays in exile.
func TestRule707_12_ACopyOfACardIsCastWhileTheCardStaysWhereItIs(t *testing.T) {
	t.Parallel()

	g := shikoEnters(t, nil, heartlessAct)

	if got := names(g, g.Stack()); !slices.Equal(got, []string{heartlessAct}) {
		t.Fatalf("Stack() = %q, want a copy of Heartless Act", got)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{heartlessAct}) {
		t.Errorf("Exile() = %q, want the card, which the copy hasn't moved", got)
	}
	if got := names(g, g.Graveyard(0)); len(got) != 0 {
		t.Errorf("Graveyard(0) = %q, want it empty: the card was exiled", got)
	}
}

// TestRule608_3f_ACopyOfAPermanentSpellBecomesATokenAsItResolves checks 608.3f, 707.10f, 707.12: the copy of Grizzly Bears that Shiko has player 0 cast enters the battlefield
// as a token, under player 0's control, while the card stays in exile.
func TestRule608_3f_ACopyOfAPermanentSpellBecomesATokenAsItResolves(t *testing.T) {
	t.Parallel()

	g := shikoEnters(t, nil, bears)
	passAll(g) // the copy of Grizzly Bears resolves

	var tokens []engine.ObjectID
	for _, id := range g.Permanents(0) {
		if g.Name(id) == bears {
			tokens = append(tokens, id)
		}
	}
	if len(tokens) != 1 || !engine.ObjectAsSeen(g, tokens[0]).Token {
		t.Fatalf("Permanents(0) = %q, want one Grizzly Bears that is a token", names(g, g.Permanents(0)))
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{bears}) {
		t.Errorf("Exile() = %q, want the card", got)
	}
}

// TestRule704_5e_ACopyOfAnInstantSpellCeasesToExistOnceItHasResolved checks 704.5e, 707.10a: the copy of Heartless Act is put into its owner's graveyard as it resolves,
// and ceases to exist as state-based actions are checked: only the card is anywhere else.
func TestRule704_5e_ACopyOfAnInstantSpellCeasesToExistOnceItHasResolved(t *testing.T) {
	t.Parallel()

	g := shikoEnters(t, nil, heartlessAct)
	passAll(g) // the copy of Heartless Act resolves

	if got := names(g, g.Graveyard(0)); len(got) != 0 {
		t.Errorf("Graveyard(0) = %q, want it empty: the copy has ceased to exist", got)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{heartlessAct}) {
		t.Errorf("Exile() = %q, want only the card", got)
	}
}

// TestRule704_5e_ACopyThatIsNotCastCeasesToExist checks 704.5e, 707.10a, 707.12: the player who declines to cast the copy of Heartless Act doesn't keep it: it is in exile
// until state-based actions are checked, and the card stays.
func TestRule704_5e_ACopyThatIsNotCastCeasesToExist(t *testing.T) {
	t.Parallel()

	g := shikoEnters(t, declines(), heartlessAct)

	if got := len(g.Stack()); got != 0 {
		t.Fatalf("Stack() = %q, want it empty: the copy wasn't cast", names(g, g.Stack()))
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{heartlessAct}) {
		t.Errorf("Exile() = %q, want only the card: the copy has ceased to exist", got)
	}
}

// TestShikoTargetsOnlyANonlandCardWithManaValueThreeOrLess checks Shiko's text: Rout, whose mana value is 5, and an Island are no targets, so nothing is exiled or copied.
func TestShikoTargetsOnlyANonlandCardWithManaValueThreeOrLess(t *testing.T) {
	t.Parallel()

	g := shikoEnters(t, nil, "Rout", "Island")

	if got := len(g.Stack()) + len(g.Exile()); got != 0 {
		t.Errorf("Stack() = %q and Exile() = %q, want both empty", names(g, g.Stack()), names(g, g.Exile()))
	}
	if got := names(g, g.Graveyard(0)); len(got) != 2 {
		t.Errorf("Graveyard(0) = %q, want both cards left", got)
	}
}
