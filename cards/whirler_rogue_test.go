package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWhirlerRogueTapsTwoArtifactsSoThatACreatureCantBeBlocked checks "When this creature enters, create two 1/1 colorless Thopter artifact creature tokens with flying." and
// "Tap two untapped artifacts you control: Target creature can't be blocked this turn.", with no artifact of an opponent's.
func TestWhirlerRogueTapsTwoArtifactsSoThatACreatureCantBeBlocked(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Whirler Rogue"}}, {Life: 20}},
		Battlefield: append(permanentsNamed("Grizzly Bears", "Hill Giant", "Island", "Island", "Island", "Island"),
			engine.Permanent{Card: "Sol Ring", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}),
	})
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Whirler Rogue) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	rogue := mustPermanentNamed(t, g, 0, "Whirler Rogue").ID
	var thopters []model.ObjectID
	for _, id := range g.Permanents(0) {
		if mustObject(t, g, id).Name == "Thopter Token" {
			thopters = append(thopters, id)
		}
	}
	if len(thopters) != 2 {
		t.Fatalf("Thopter tokens = %d, want 2", len(thopters))
	}
	tapping := func(artifacts ...model.ObjectID) engine.CastChoices {
		return engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}, Paid: artifacts}
	}

	if err := g.ActivateAbility(0, rogue, 1, tapping(thopters[0], mustPermanentNamed(t, g, 1, "Sol Ring").ID)); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Errorf("ActivateAbility(0, Whirler Rogue) tapping an opponent's artifact = %v, want %v", err, engine.ErrIllegalPaid)
	}
	if err := g.ActivateAbility(0, rogue, 1, tapping(thopters...)); err != nil {
		t.Fatalf("ActivateAbility(0, Whirler Rogue) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}, {Attacker: mustPermanentNamed(t, g, 0, "Hill Giant").ID, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0) returned unexpected error: %v", err)
	}
	passRound(t, g)

	err := g.DeclareBlockers(1, []model.Block{{Blocker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Attacker: bears}})

	if !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1) = %v, want %v", err, engine.ErrCantBlock)
	}
}
