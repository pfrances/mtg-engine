package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestProfessionalFaceBreakerCreatesOneTreasureForCreaturesHittingAPlayer checks "Whenever one or more creatures you control deal combat damage to a player,
// create a Treasure token.".
func TestProfessionalFaceBreakerCreatesOneTreasureForCreaturesHittingAPlayer(t *testing.T) {
	t.Parallel()

	g := mustHitWith(t, nil, "Professional Face-Breaker", "Grizzly Bears")

	want := []string{"Professional Face-Breaker", "Grizzly Bears", "Treasure Token"}
	if got := names(g, g.Permanents(0)); !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
}

// TestProfessionalFaceBreakerSacrificesATreasureToPlayTheTopCardThisTurn checks "Sacrifice a Treasure: Exile the top card of your library. You may play that card this turn.".
func TestProfessionalFaceBreakerSacrificesATreasureToPlayTheTopCardThisTurn(t *testing.T) {
	t.Parallel()

	g := mustHitWith(t, nil, "Professional Face-Breaker")
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	breaker := g.Permanents(0)[0]

	if err := g.ActivateAbility(0, breaker, 1, sacrificing(mustPermanentNamed(t, g, 0, "Treasure Token").ID)); err != nil {
		t.Fatalf("ActivateAbility(0, Professional Face-Breaker, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Permanents(0)), []string{"Professional Face-Breaker"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
	exiled := g.Exile()
	if len(exiled) != 1 {
		t.Fatalf("Exile() = %q, want one card", names(g, exiled))
	}
	if _, err := g.PlayLand(0, exiled[0]); err != nil {
		t.Errorf("PlayLand(0, exiled card) returned unexpected error: %v", err)
	}
}

// TestProfessionalFaceBreakerExiledCardCantBePlayedAfterTheTurn checks "this turn": the land isn't playable on the player's next turn.
func TestProfessionalFaceBreakerExiledCardCantBePlayedAfterTheTurn(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: []engine.Permanent{{Card: "Professional Face-Breaker"}},
	})
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	breaker := g.Permanents(0)[0]
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: breaker, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Professional Face-Breaker) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, 3, model.StepEndOfCombat)
	if err := g.ActivateAbility(0, breaker, 1, sacrificing(mustPermanentNamed(t, g, 0, "Treasure Token").ID)); err != nil {
		t.Fatalf("ActivateAbility(0, Professional Face-Breaker, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	exiled := g.Exile()[0]

	mustPassTo(t, g, 5, model.StepPrecombatMain)

	if _, err := g.PlayLand(0, exiled); err == nil {
		t.Error("PlayLand(0, exiled card) succeeded on a later turn")
	}
}

// sacrificing are the choices of a cost paid by sacrificing id.
func sacrificing(id model.ObjectID) engine.CastChoices {
	var choices engine.CastChoices
	choices.Paid = []model.ObjectID{id}
	return choices
}
