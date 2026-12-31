package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCryptbreakerDiscardsACardForAZombieAndTapsThreeForACard checks "{1}{B}, {T}, Discard a card: Create a 2/2 black Zombie creature token." and
// "Tap three untapped Zombies you control: You draw a card and lose 1 life.", the token one of them.
func TestCryptbreakerDiscardsACardForAZombieAndTapsThreeForACard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Island"}, Library: engine.NewLibrary("Island", "Island")}, {Life: 20}},
		Battlefield: permanentsNamed("Cryptbreaker", "Cryptbreaker", "Cryptbreaker", "Swamp", "Swamp"),
	})
	breaker := g.Permanents(0)[0]

	if err := g.ActivateAbility(0, breaker, 0, engine.CastChoices{Paid: g.Hand(0)}); err != nil {
		t.Fatalf("ActivateAbility(0, Cryptbreaker, discarding) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	token := mustPermanentNamed(t, g, 0, "Zombie Token").ID
	second, third := g.Permanents(0)[1], g.Permanents(0)[2]

	if err := g.ActivateAbility(0, breaker, 1, engine.CastChoices{Paid: []model.ObjectID{token, second, third}}); err != nil {
		t.Fatalf("ActivateAbility(0, Cryptbreaker, tapping three Zombies) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 1 || mustPlayer(t, g, 0).Life != 19 {
		t.Errorf("len(Hand(0)) = %d, Life(0) = %d, want the card drawn and 19 life", got, mustPlayer(t, g, 0).Life)
	}
}
