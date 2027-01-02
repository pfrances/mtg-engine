package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLivingLaserCreatesATokenForEachCardYouDiscardedThisTurn checks "Haste" and "Whenever Living Laser attacks, for each card you've discarded this turn, create a
// token that's a copy of Living Laser, except the token isn't legendary. The tokens enter tapped and attacking. Exile the tokens at the beginning of the next end
// step.".
func TestLivingLaserCreatesATokenForEachCardYouDiscardedThisTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 30, Hand: []string{"Careful Study"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 30, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Living Laser"}, {Card: "Island"}},
	})
	mustCastFromHandAndResolve(t, g) // draws two, discards two
	mustAttackWithFirstAndResolve(t, g)

	if laser := mustPermanentNamed(t, g, 0, "Living Laser"); !laser.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Living Laser has keywords %v, want haste", laser.Keywords)
	}
	permanents := g.Permanents(0)
	if len(permanents) != 4 {
		t.Fatalf("Permanents(0) = %q, want Living Laser, the Island and two tokens", names(g, permanents))
	}
	for _, id := range permanents[2:] {
		token := mustObject(t, g, id)
		if !token.Token || token.Name != "Living Laser" || !token.Tapped || token.Supertypes.Has(model.SupertypeLegendary) {
			t.Errorf("token = %q (token %t, tapped %t, %v), want a tapped nonlegendary token copy of Living Laser", token.Name, token.Token, token.Tapped, token.Supertypes)
		}
	}

	mustPassTo(t, g, 3, model.StepPostcombatMain)
	if player, _ := g.Player(1); player.Life != 30-3*4 {
		t.Errorf("Player(1).Life = %d after combat, want %d: Living Laser and two attacking tokens", player.Life, 30-3*4)
	}

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	if permanents := g.Permanents(0); len(permanents) != 2 {
		t.Errorf("Permanents(0) = %q at the end step, want the tokens exiled", names(g, permanents))
	}
}

// TestLivingLaserCountsNeitherAnOpponentsDiscardsNorThoseOfAnotherTurn checks "each card you've discarded this turn".
func TestLivingLaserCountsNeitherAnOpponentsDiscardsNorThoseOfAnotherTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 30, Hand: []string{"Barren Moor"}, Library: engine.NewLibrary("Island", "Island", "Island")},
			{Life: 30, Hand: []string{"Barren Moor"}, Library: engine.NewLibrary("Island", "Island", "Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Living Laser"}, {Card: "Swamp"}, {Card: "Swamp", Owner: 1, EnteredUnder: 1}},
	})
	if err := g.ActivateAbility(0, g.Hand(0)[0], 2, engine.CastChoices{}); err != nil { // cycling, on turn 3
		t.Fatalf("ActivateAbility(0, Barren Moor) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustPass(t, g, 0)
	if err := g.ActivateAbility(1, g.Hand(1)[0], 2, engine.CastChoices{}); err != nil { // cycling, on player 0's turn
		t.Fatalf("ActivateAbility(1, Barren Moor) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustAttackWithFirstAndResolve(t, g)

	if permanents := g.Permanents(0); len(permanents) != 2 {
		t.Errorf("Permanents(0) = %q, want no token", names(g, permanents))
	}
}
