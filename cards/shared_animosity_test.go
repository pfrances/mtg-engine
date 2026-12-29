package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSharedAnimosityPumpsEachAttackerByTheOtherAttackersSharingAType checks "Whenever a creature you control attacks, it gets +1/+0 until end of turn for each other attacking
// creature that shares a creature type with it": of three attacking Grizzly Bears each counts the two others, the Bear that stays home and the Hill Giant counting for none (205.3m).
func TestSharedAnimosityPumpsEachAttackerByTheOtherAttackersSharingAType(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears"}, {Card: "Grizzly Bears"}, {Card: "Grizzly Bears"}, {Card: "Hill Giant"}, {Card: "Grizzly Bears"}, {Card: "Shared Animosity"},
		},
	})
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	creatures := g.Permanents(0)
	var attacks []engine.Attack
	for _, id := range creatures[:4] {
		attacks = append(attacks, engine.Attack{Attacker: id, Defender: 1})
	}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
	}
	mustResolveStack(t, g)

	for i, want := range []int{4, 4, 4, 3, 2} {
		if got := mustObject(t, g, creatures[i]).Power; got != want {
			t.Errorf("Object(%s #%d).Power = %d, want %d", mustObject(t, g, creatures[i]).Name, i, got, want)
		}
	}
}

// TestSharedAnimosityLeavesAnOpponentsAttackersAlone checks "a creature you control": player 1's Grizzly Bears attack player 0, who controls Shared Animosity, and get nothing.
func TestSharedAnimosityLeavesAnOpponentsAttackersAlone(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 4, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Shared Animosity"}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}},
	})
	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	bears := g.Permanents(1)
	attacks := []engine.Attack{{Attacker: bears[0], Defender: 0}, {Attacker: bears[1], Defender: 0}}
	if err := g.DeclareAttackers(1, attacks); err != nil {
		t.Fatalf("DeclareAttackers(1, %+v) returned unexpected error: %v", attacks, err)
	}
	mustResolveStack(t, g)

	for _, id := range bears {
		if got := mustObject(t, g, id).Power; got != 2 {
			t.Errorf("Object(Grizzly Bears).Power = %d, want 2: player 0 doesn't control it", got)
		}
	}
}
