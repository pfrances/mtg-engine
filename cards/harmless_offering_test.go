package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHarmlessOfferingGivesTheTargetOpponentThePermanent checks "Target opponent gains control of target permanent you control." (613.1b).
func TestHarmlessOfferingGivesTheTargetOpponentThePermanent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, offeringStart(0, "Harmless Offering"))

	mustOffer(t, g, g.Permanents(0)[6])

	if got, want := bearsControllers(g), []model.PlayerID{1}; !slices.Equal(got, want) {
		t.Errorf("the players controlling Grizzly Bears = %v, want %v", got, want)
	}
}

// TestHarmlessOfferingEndsAsTheOpponentLeaves checks that what gives a player control ends as they leave the game (800.4a).
func TestHarmlessOfferingEndsAsTheOpponentLeaves(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, offeringStart(0, "Harmless Offering"))
	mustOffer(t, g, g.Permanents(0)[6])

	g.Concede(1)

	if got, want := bearsControllers(g), []model.PlayerID{0}; !slices.Equal(got, want) {
		t.Errorf("the players controlling Grizzly Bears = %v, want %v", got, want)
	}
}

// TestHarmlessOfferingStaysAsItsCasterLeaves checks that only what gives the leaving player control ends (800.4a): the caster gives away a permanent
// of player 2's, taken with Act of Treason, and leaves the game.
func TestHarmlessOfferingStaysAsItsCasterLeaves(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, offeringStart(2, "Harmless Offering", "Act of Treason"))
	bears := g.Permanents(2)[0]
	treason := g.Hand(0)[1]
	if err := g.CastSpell(0, treason, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("CastSpell(0, Act of Treason) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustOffer(t, g, bears)

	g.Concede(0)

	if got, want := bearsControllers(g), []model.PlayerID{1}; !slices.Equal(got, want) {
		t.Errorf("the players controlling Grizzly Bears = %v, want %v", got, want)
	}
}

// TestHarmlessOfferingPhasesInUnderTheOpponent checks that a permanent given away and phased out by Brokers Confluence phases in under the player
// who was given it (702.26d), as its controller's next untap step begins.
func TestHarmlessOfferingPhasesInUnderTheOpponent(t *testing.T) {
	t.Parallel()

	s := offeringStart(0, "Harmless Offering", "Brokers Confluence")
	s.Battlefield = append(s.Battlefield, slices.Repeat([]engine.Permanent{{Card: "Forest"}, {Card: "Plains"}, {Card: "Island"}}, 2)...)
	g := mustGameAt(t, s)
	bears := g.Permanents(0)[6]
	mustOffer(t, g, bears)
	phaseOut := engine.CastChoices{Modes: []int{0, 0, 1}, Targets: [][]model.Target{{model.TargetObject(bears)}}}
	if err := g.CastSpell(0, g.Hand(0)[0], phaseOut); err != nil {
		t.Fatalf("CastSpell(0, Brokers Confluence) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if o, _ := g.Object(bears); !o.PhasedOut || o.Controller != 1 {
		t.Errorf("Object(%d) = phased out %t under player %d, want phased out under player 1", bears, o.PhasedOut, o.Controller)
	}
	for g.ActivePlayer() != 1 || g.Step() != model.StepUpkeep {
		passRound(t, g)
	}

	if got, want := bearsControllers(g), []model.PlayerID{1}; !slices.Equal(got, want) {
		t.Errorf("the players controlling Grizzly Bears = %v, want %v", got, want)
	}
}

// offeringStart is a start of player 0's main phase in a game of 3 players, with the cards in their hand, the Mountains to cast two spells of 3 mana
// and Grizzly Bears, owned by the player, on the battlefield under their control.
func offeringStart(owner model.PlayerID, hand ...string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: hand, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: append(slices.Repeat([]engine.Permanent{{Card: "Mountain"}}, 6), engine.Permanent{Card: "Grizzly Bears", Owner: owner, EnteredUnder: owner}),
	}
}

// mustOffer has player 0 cast Harmless Offering, giving player 1 the permanent, and resolve it.
func mustOffer(t *testing.T, g *engine.Game, id model.ObjectID) {
	t.Helper()

	offering := g.Hand(0)[0]
	targets := [][]model.Target{{{Player: 1}}, {model.TargetObject(id)}}
	if err := g.CastSpell(0, offering, engine.CastChoices{Targets: targets}); err != nil {
		t.Fatalf("CastSpell(0, Harmless Offering) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// bearsControllers returns the players of the game who control Grizzly Bears.
func bearsControllers(g *engine.Game) []model.PlayerID {
	var controllers []model.PlayerID
	for p := range model.PlayerID(g.PlayerCount()) {
		if slices.Contains(names(g, g.Permanents(p)), "Grizzly Bears") {
			controllers = append(controllers, p)
		}
	}
	return controllers
}
