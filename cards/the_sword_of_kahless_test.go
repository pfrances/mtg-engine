package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustEquipAndAttack has player 0 equip their first permanent, whose equip ability is at that index, to their second and attack player 1 with it, up to the end of combat.
func mustEquipAndAttack(t *testing.T, g *engine.Game, equip int) {
	t.Helper()

	equipment, creature := g.Permanents(0)[0], g.Permanents(0)[1]
	if err := g.ActivateAbility(0, equipment, equip, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(creature)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, equipment) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: creature, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, equipped creature) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, 3, model.StepEndOfCombat)
}

// kahlessStart has the Sword, a Bear and two lands on the battlefield, and six cards in the library, from the bottom: a Giant, three Islands, a Klingon and a Bear on top.
func kahlessStart() engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Hill Giant", "Island", "Island", "Island", "Ferocious Colonist", "Grizzly Bears")},
			{Life: 20},
		},
		Battlefield: permanentsNamed("The Sword of Kahless", "Grizzly Bears", "Forest", "Forest"),
	}
}

// TestTheSwordOfKahlessPumpsAndCallsAWarriorAsItsCreatureAttacks checks "Equipped creature gets +2/+2" and its granted "Whenever this creature attacks, look at the
// top five cards of your library. You may put a Klingon or Warrior creature card from among them onto the battlefield. Put the rest on the bottom of your library
// in a random order.".
func TestTheSwordOfKahlessPumpsAndCallsAWarriorAsItsCreatureAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, kahlessStart())

	mustEquipAndAttack(t, g, 1)

	if got, want := powerToughness(t, g, "Grizzly Bears"), [2]int{4, 4}; got != want {
		t.Errorf("Grizzly Bears is %v, want %v", got, want)
	}
	if got := names(g, g.Permanents(0)); !slices.Contains(got, "Ferocious Colonist") {
		t.Errorf("Permanents(0) = %q, want Ferocious Colonist among them", got)
	}
	library := names(g, g.Library(0))
	if len(library) != 5 || library[len(library)-1] != "Hill Giant" {
		t.Errorf("Library(0) = %q, want Hill Giant on top of the four others", library)
	}
}

// TestTheSwordOfKahlessMayPutNothingOntoTheBattlefield checks "You may": all five go to the bottom.
func TestTheSwordOfKahlessMayPutNothingOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, decliner{declined: []model.Action{model.ActionPutOntoBattlefield}}, kahlessStart())

	mustEquipAndAttack(t, g, 1)

	library := names(g, g.Library(0))
	if len(library) != 6 || library[len(library)-1] != "Hill Giant" {
		t.Errorf("Library(0) = %q, want Hill Giant on top of the five others", library)
	}
}
