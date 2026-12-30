package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// firemaneStart is a three-player start of the active player's main phase, player 0 controlling Firemane Commando and each player two Grizzly Bears.
func firemaneStart(active model.PlayerID) engine.Start {
	permanents := permanentsNamed("Firemane Commando")
	for p := range model.PlayerID(3) {
		bears := engine.Permanent{Card: "Grizzly Bears", Owner: p, EnteredUnder: p}
		permanents = append(permanents, bears, bears)
	}
	s := threePlayers(permanents...)
	s.Active = active
	return s
}

// firemaneAttack has the active player attack with their Grizzly Bears, one for each defender, resolves what that triggers, and returns the cards each
// player then holds.
func firemaneAttack(t *testing.T, s engine.Start, defenders ...model.PlayerID) []int {
	t.Helper()

	g := mustGameAt(t, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	var bears []model.ObjectID
	for _, id := range g.Permanents(s.Active) {
		if nameOf(g, id) == "Grizzly Bears" {
			bears = append(bears, id)
		}
	}
	attacks := make([]model.Attack, len(defenders))
	for i, d := range defenders {
		attacks[i] = model.Attack{Attacker: bears[i], Defender: d}
	}
	if err := g.DeclareAttackers(s.Active, attacks); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	var hands []int
	for p := range model.PlayerID(3) {
		hands = append(hands, len(g.Hand(p)))
	}
	return hands
}

// TestFiremaneCommandoDrawsAsYouAttackWithTwoOrMore checks "Whenever you attack with two or more creatures, draw a card.": not with one.
func TestFiremaneCommandoDrawsAsYouAttackWithTwoOrMore(t *testing.T) {
	t.Parallel()

	if got := firemaneAttack(t, firemaneStart(0), 1, 2); !slices.Equal(got, []int{1, 0, 0}) {
		t.Errorf("hands = %v after two attackers, want [1 0 0]", got)
	}
	if got := firemaneAttack(t, firemaneStart(0), 1); !slices.Equal(got, []int{0, 0, 0}) {
		t.Errorf("hands = %v after one attacker, want [0 0 0]", got)
	}
}

// TestFiremaneCommandoHasAnotherPlayerDrawUnlessTheyAttackedYou checks "Whenever another player attacks with two or more creatures, they draw a card if
// none of those creatures attacked you.".
func TestFiremaneCommandoHasAnotherPlayerDrawUnlessTheyAttackedYou(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		defenders []model.PlayerID
		want      []int
	}{
		{"two at another player", []model.PlayerID{2, 2}, []int{0, 1, 0}},
		{"one of them at you", []model.PlayerID{0, 2}, []int{0, 0, 0}},
		{"one attacker", []model.PlayerID{2}, []int{0, 0, 0}},
	} {
		if got := firemaneAttack(t, firemaneStart(1), tc.defenders...); !slices.Equal(got, tc.want) {
			t.Errorf("%s: hands = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestFiremaneCommandoHasThemDrawForAttackingYourPlaneswalker checks "attacked you": attacking a planeswalker of yours isn't attacking you (508.1b).
func TestFiremaneCommandoHasThemDrawForAttackingYourPlaneswalker(t *testing.T) {
	t.Parallel()

	s := firemaneStart(1)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Liliana, the Last Hope", Counters: model.CountersOf(model.CounterKindLoyalty, 3)})
	g := mustGameAt(t, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	liliana := mustPermanentNamed(t, g, 0, "Liliana, the Last Hope").ID
	var attacks []model.Attack
	for _, id := range g.Permanents(1) {
		attacks = append(attacks, model.Attack{Attacker: id, Defender: 0, Planeswalker: liliana})
	}

	if err := g.DeclareAttackers(1, attacks); err != nil {
		t.Fatalf("DeclareAttackers(1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := len(g.Hand(1)); got != 1 {
		t.Errorf("player 1 holds %d cards, want 1", got)
	}
}
