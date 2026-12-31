package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFracturedIdentityGivesEachOtherPlayerACopyOfTheExiledPermanent checks "Exile target nonland permanent. Each player other than its controller creates a token that's a
// copy of it.": the copy has the copiable values of the permanent as it last was (608.2h, 111.3), not what the continuous effects of others and its counters make of it (707.2).
func TestFracturedIdentityGivesEachOtherPlayerACopyOfTheExiledPermanent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Fractured Identity"}, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{
			{Card: "Island"}, {Card: "Island"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 2)},
			{Card: "Glorious Anthem", Owner: 1, EnteredUnder: 1},
		},
	})
	bears := g.Permanents(1)[0]

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("CastSpell(0, Fractured Identity) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Fatalf("Exile() = %q, want the Bears", got)
	}
	for _, p := range []model.PlayerID{0, 2} {
		permanents := g.Permanents(p)
		copied, _ := g.Object(permanents[len(permanents)-1])
		if copied.Name != "Grizzly Bears" || !copied.Token || copied.Owner != p || copied.Power != 2 || copied.Toughness != 2 || copied.Counters.Of(model.CounterKindPlusOnePlusOne) != 0 {
			t.Errorf("player %d's last permanent = %q, token %t, owner %d, %d/%d, want a 2/2 token copy of the Bears they own", p, copied.Name, copied.Token, copied.Owner, copied.Power, copied.Toughness)
		}
	}
	if got := names(g, g.Permanents(1)); !slices.Equal(got, []string{"Glorious Anthem"}) {
		t.Errorf("Permanents(1) = %q, want its controller to create no token", got)
	}
}
