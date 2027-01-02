package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSSBotanyBayReturnsTheCreatureCardsYouOwnExiledWithIt checks "{T}: Each opponent exiles a card from their graveyard. You may exile a card from your graveyard."
// and "Whenever S.S. Botany Bay deals combat damage to a player, return each creature card you own exiled with it to the battlefield.": the opponent's Grizzly Bears,
// exiled with it too, stays, as do the Llanowar Elves that something else exiled and the Serra Angel exiled
// with the opponent's S.S. Botany Bay (607.2a).
func TestSSBotanyBayReturnsTheCreatureCardsYouOwnExiledWithIt(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary(library...), Graveyard: []string{"Hill Giant", "Serra Angel"}, Exile: []string{"Llanowar Elves"}},
			{Life: 20, Library: engine.NewLibrary(library...), Graveyard: []string{"Grizzly Bears"}},
		},
		Battlefield: []engine.Permanent{
			{Card: "S.S. Botany Bay", Counters: model.CountersOf(model.CounterKindCharge, 8)},
			{Card: "S.S. Botany Bay", Owner: 1, EnteredUnder: 1},
		},
	})
	if err := g.ActivateAbility(0, g.Permanents(0)[0], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, S.S. Botany Bay) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPass(t, g, 0)
	if err := g.ActivateAbility(1, g.Permanents(1)[0], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, S.S. Botany Bay) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepPrecombatMain)

	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, 5, model.StepPostcombatMain)
	mustResolveStack(t, g)

	if got, want := names(g, g.Permanents(0)), []string{"S.S. Botany Bay", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %v, want %v", got, want)
	}
	if got, want := names(g, g.Exile()), []string{"Llanowar Elves", "Grizzly Bears", "Serra Angel"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %v, want %v", got, want)
	}
}
