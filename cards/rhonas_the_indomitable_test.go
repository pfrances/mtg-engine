package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRhonasAttacksOnlyWithAnotherCreatureWithPower4OrGreater checks "Rhonas can't attack or block unless you control another creature with power 4 or greater.".
func TestRhonasAttacksOnlyWithAnotherCreatureWithPower4OrGreater(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		other []engine.Permanent
		want  bool
	}{
		"alone":         {nil, false},
		"with a 6/6":    {permanentsNamed("Colossal Dreadmaw"), true},
		"an opponent's": {opponents("Colossal Dreadmaw"), false},
	} {
		g := mustGameAt(t, mainPhase(nil, with(c.other, "Rhonas the Indomitable")...))
		mustPassTo(t, g, 3, model.StepDeclareAttackers)

		err := g.DeclareAttackers(0, []model.Attack{{Attacker: mustPermanentNamed(t, g, 0, "Rhonas the Indomitable").ID, Defender: 1}})

		if got := err == nil; got != c.want {
			t.Errorf("%s: Rhonas attacks = %v, want %v", name, got, c.want)
		}
	}
}

// TestRhonasPumpsAnotherCreatureOnly checks "Another target creature gets +2/+0 and gains trample": not Rhonas.
func TestRhonasPumpsAnotherCreatureOnly(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(forests(3), "Rhonas the Indomitable", "Grizzly Bears")...))
	rhonas := mustPermanentNamed(t, g, 0, "Rhonas the Indomitable").ID
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID

	if err := g.ActivateAbility(0, rhonas, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(rhonas)}}}); err == nil {
		t.Error("ActivateAbility(0, Rhonas) at itself returned no error")
	}
	if err := g.ActivateAbility(0, rhonas, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Rhonas) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{4, 2} {
		t.Errorf("Grizzly Bears = %v, want 4/2", got)
	}
}

// TestRhonasBlocksOnlyWithAnotherCreatureWithPower4OrGreater checks "can't attack or block".
func TestRhonasBlocksOnlyWithAnotherCreatureWithPower4OrGreater(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		other []engine.Permanent
		want  bool
	}{
		"alone":      {nil, false},
		"with a 6/6": {permanentsNamed("Colossal Dreadmaw"), true},
	} {
		s := mainPhase(nil, append(with(c.other, "Rhonas the Indomitable"), opponents("Grizzly Bears")...)...)
		s.Active = 1
		g := mustGameAt(t, s)
		mustPassTo(t, g, 3, model.StepDeclareAttackers)
		attacker := g.Permanents(1)[0]
		if err := g.DeclareAttackers(1, []model.Attack{{Attacker: attacker, Defender: 0}}); err != nil {
			t.Fatalf("DeclareAttackers(1, Grizzly Bears) returned unexpected error: %v", err)
		}
		passRound(t, g)

		err := g.DeclareBlockers(0, []model.Block{{Blocker: mustPermanentNamed(t, g, 0, "Rhonas the Indomitable").ID, Attacker: attacker}})

		if got := err == nil; got != c.want {
			t.Errorf("%s: Rhonas blocks = %v, want %v", name, got, c.want)
		}
	}
}

// TestRhonasCountsTheCreaturesOfItsController checks that the "you" of "unless you control" is Rhonas's controller (109.5), here not the first player nor the active one.
func TestRhonasCountsTheCreaturesOfItsController(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Grizzly Bears"), opponents("Rhonas the Indomitable", "Colossal Dreadmaw")...)...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	attacker := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: attacker, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	passRound(t, g)

	err := g.DeclareBlockers(1, []model.Block{{Blocker: mustPermanentNamed(t, g, 1, "Rhonas the Indomitable").ID, Attacker: attacker}})
	if err != nil {
		t.Errorf("DeclareBlockers(1, Rhonas) with its controller's 6/6 returned unexpected error: %v", err)
	}
}
