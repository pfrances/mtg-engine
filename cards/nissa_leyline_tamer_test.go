package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestNissaLeylineTamerRevealsOnItsFirstResolutionOfEachTurn checks "if this is the first time this ability has resolved this turn": the second land of a turn
// only draws, and the first of the next turn reveals again.
func TestNissaLeylineTamerRevealsOnItsFirstResolutionOfEachTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, nissaStart("Forest", "Forest", "Rampant Growth"))

	mustPlayLandAndResolve(t, g)
	if got := countNamed(g, 0, "Grizzly Bears"); got != 1 {
		t.Fatalf("Grizzly Bears on the battlefield after the first land = %d, want 1", got)
	}
	mustInHand(t, g, "Island") // the card drawn before the revealing, which would otherwise have revealed it (608.2c)
	hand := len(g.Hand(0))

	mustCastAndResolve(t, g, "Rampant Growth")
	if got := countNamed(g, 0, "Grizzly Bears"); got != 1 {
		t.Errorf("Grizzly Bears after the second land of the turn = %d, want 1", got)
	}
	if got := len(g.Hand(0)); got != hand {
		t.Errorf("cards in hand after the second land = %d, want %d: Rampant Growth out, a card drawn", got, hand)
	}

	mustPassTo(t, g, 5, model.StepPrecombatMain)
	if _, err := g.PlayLand(0, mustInHand(t, g, "Forest")); err != nil {
		t.Fatalf("PlayLand(0, Forest) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if got := countNamed(g, 0, "Grizzly Bears"); got != 2 {
		t.Errorf("Grizzly Bears after the first land of the next turn = %d, want 2", got)
	}
}

// TestNissaLeylineTamerCounteredAbilityHasNotResolved checks that a countered ability isn't a time it has resolved, so the next one is the first (701.6a).
func TestNissaLeylineTamerCounteredAbilityHasNotResolved(t *testing.T) {
	t.Parallel()

	start := nissaStart("Forest", "Disallow", "Rampant Growth")
	for range 3 {
		start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Island"})
	}
	g := mustGameAt(t, start)

	if _, err := g.PlayLand(0, mustInHand(t, g, "Forest")); err != nil {
		t.Fatalf("PlayLand(0, Forest) returned unexpected error: %v", err)
	}
	mustCast(t, g, "Disallow", model.TargetObject(g.Stack()[0]))
	mustResolveStack(t, g)
	if got := countNamed(g, 0, "Grizzly Bears"); got != 0 {
		t.Fatalf("Grizzly Bears after the ability was countered = %d, want 0", got)
	}

	mustCastAndResolve(t, g, "Rampant Growth")
	if got := countNamed(g, 0, "Grizzly Bears"); got != 1 {
		t.Errorf("Grizzly Bears after the next land = %d, want 1", got)
	}
}

// TestNissaLeylineTamerIgnoresAnOpponentsLand checks "a land you control": another player's land entering draws you no card.
func TestNissaLeylineTamerIgnoresAnOpponentsLand(t *testing.T) {
	t.Parallel()

	start := nissaStart()
	start.Players[1].Hand = []string{"Island"}
	g := mustGameAt(t, start)

	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if _, err := g.PlayLand(1, g.Hand(1)[0]); err != nil {
		t.Fatalf("PlayLand(1, Island) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("cards in player 0's hand = %d, want 0", got)
	}
}

// nissaStart is player 0's main phase with Nissa, two Forests, the cards in hand and a library of creature cards under a few lands.
func nissaStart(hand ...string) engine.Start {
	bears := "Grizzly Bears"
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: hand, Library: engine.NewLibrary(bears, bears, bears, bears, bears, bears, "Forest", "Forest", bears, "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Nissa, Leyline Tamer"}, {Card: "Forest"}, {Card: "Forest"}},
	}
}
