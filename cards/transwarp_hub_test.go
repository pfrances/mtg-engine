package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

func TestTranswarpHubMillsFiveAndTakesUpToTwoArtifactCardsAmongThem(t *testing.T) {
	t.Parallel()

	var asked [][2]int
	g := mustGameChoosingAt(t, takingAllIntoHand{asked: &asked}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Transwarp Hub"}, Graveyard: []string{"Sol Ring"}, Library: engine.NewLibrary("Island", "Eon Hub", "Grizzly Bears", "Sol Ring", "Forest", "Command Subadjunct")},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{{Card: "Island"}, {Card: "Island"}, {Card: "Island"}},
	})
	mustCastFromHandAndResolve(t, g)

	// The Sol Ring already in the graveyard wasn't milled.
	if got, want := names(g, g.Hand(0)), []string{"Command Subadjunct", "Sol Ring"}; !slices.Equal(slices.Sorted(slices.Values(got)), want) {
		t.Errorf("Hand(0) = %q, want %q, the first two artifact cards among the three milled", got, want)
	}
	if want := [][2]int{{0, 2}}; !slices.Equal(asked, want) || len(g.Graveyard(0)) != 4 {
		t.Errorf("asked at least and at most %v with %d cards left in the graveyard, want %v and 4", asked, len(g.Graveyard(0)), want)
	}
}

// takingAllIntoHand takes as many cards into hand as it may, the first ones, adding to asked at least and at most how many.
type takingAllIntoHand struct {
	engine.DefaultChooser

	asked *[][2]int
}

func (p takingAllIntoHand) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionPutIntoHand {
		return p.DefaultChooser.Choose(v, c)
	}
	*p.asked = append(*p.asked, [2]int{c.Least, c.Most})
	chosen := make([]int, c.Most)
	for i := range chosen {
		chosen[i] = i
	}
	return chosen, true
}

func TestTranswarpHubMakesACreatureUnblockableOnceStationed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Transwarp Hub", Counters: model.CountersOf(model.CounterKindCharge, 3)}, {Card: "Grizzly Bears"},
			{Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
		},
	})
	hub, bears, giant := g.Permanents(0)[0], g.Permanents(0)[1], g.Permanents(1)[0]
	// The station ability is the first, and the one the station symbol gives the next.
	if err := g.ActivateAbility(0, hub, 3, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Transwarp Hub) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	passRound(t, g)

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: giant, Attacker: bears}}); err == nil {
		t.Error("DeclareBlockers(1) of the targeted creature succeeded, want an error")
	}
}
