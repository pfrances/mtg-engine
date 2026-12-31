package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const nickFury = "Director Nick Fury"

// TestNickFuryMakesHeroSpellsCheaper checks "Hero spells you cast cost {1} less to cast.".
func TestNickFuryMakesHeroSpellsCheaper(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Patriot, Shield Wielder", "Grizzly Bears"}, with(lands("Plains", 1), nickFury)...))

	mustCast(t, g, "Patriot, Shield Wielder")
	mustResolveStack(t, g)

	g = mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, with(lands("Forest", 1), nickFury)...))
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Error("a spell that is no Hero cost less")
	}
}

// TestNickFuryRevealsAHeroAsYouAttack checks "Whenever you attack, look at the top four cards of your library. You may reveal a Hero card from among them and put that
// card into your hand. Put the rest on the bottom of your library in a random order.".
func TestNickFuryRevealsAHeroAsYouAttack(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Grizzly Bears", nickFury)...)
	s.Players[0].Library = engine.NewLibrary("Island", "Opt", "Patriot, Shield Wielder", "Grizzly Bears", "Forest")
	g := mustGameAt(t, s)

	mustAttackWith(t, g, []string{"Grizzly Bears"}, []model.PlayerID{1})

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Patriot, Shield Wielder"}) {
		t.Errorf("Hand(0) = %q, want the Hero", got)
	}
	if got := len(g.Library(0)); got != 4 {
		t.Errorf("cards in the library = %d, want 4", got)
	}
}

// TestNickFuryLeavesAnOpponentsHeroSpellAtItsCost checks "Hero spells you cast".
func TestNickFuryLeavesAnOpponentsHeroSpellAtItsCost(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Patriot, Shield Wielder", []string{"Plains"}, nickFury))

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("an opponent's Hero spell cost less")
	}
}

// TestNickFuryIgnoresAnOpponentsAttack checks "Whenever you attack".
func TestNickFuryIgnoresAnOpponentsAttack(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(theirs("Grizzly Bears"), nickFury)...)
	s.Players[0].Library = engine.NewLibrary("Patriot, Shield Wielder")
	s.Active = 1
	g := mustGameAt(t, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("cards in hand = %d, want 0", got)
	}
}
