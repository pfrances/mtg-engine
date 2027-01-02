package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestScourgeOfValkasDealsDamageForEachDragonAsADragonOfItsControllerEnters checks "Whenever this creature or another Dragon you control enters, it deals X
// damage to any target, where X is the number of Dragons you control.".
func TestScourgeOfValkasDealsDamageForEachDragonAsADragonOfItsControllerEnters(t *testing.T) {
	t.Parallel()

	scourge := permanentsNamed("Scourge of Valkas")
	tests := []struct {
		name   string
		board  []engine.Permanent
		caster model.PlayerID
		card   string
		damage int
	}{
		{name: "itself", card: "Scourge of Valkas", damage: 2},
		{name: "another_dragon", board: scourge, card: "Rapacious Dragon", damage: 3},
		{name: "a_creature_that_is_no_dragon", board: scourge, card: "Hill Giant"},
		{name: "an_opponents_dragon", board: scourge, caster: 1, card: "Rapacious Dragon"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			theirs := opponents("Charix, the Raging Isle", "Shimmer Dragon", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain")
			s := mainPhase(nil, slices.Concat(lands("Mountain", 5), permanentsNamed("Shimmer Dragon"), tc.board, theirs)...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{tc.card}
			g := mustGameChoosingAt(t, targeting{"Charix, the Raging Isle"}, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", tc.caster, tc.card, err)
			}
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, 1, "Charix, the Raging Isle").Damage; got != tc.damage {
				t.Errorf("damage on Charix = %d, want %d", got, tc.damage)
			}
		})
	}
}

// TestScourgeOfValkasTriggersForEachDragonThatEntersAtOnce checks that two Dragons entering together each deal the damage (603.2c, 603.6a).
func TestScourgeOfValkasTriggersForEachDragonThatEntersAtOnce(t *testing.T) {
	t.Parallel()

	g := mustReturnAtOnce(t, targeting{"Charix, the Raging Isle"}, []string{"Rapacious Dragon", "Shimmer Dragon"},
		append(permanentsNamed("Scourge of Valkas"), opponents("Charix, the Raging Isle")...)...)

	if got := mustPermanentNamed(t, g, 1, "Charix, the Raging Isle").Damage; got != 6 {
		t.Errorf("damage on Charix = %d, want 3 from each of the two", got)
	}
}

// TestScourgeOfValkasCountsTheDragonsAsItResolves checks that X is read as the ability resolves, a Dragon destroyed in response no longer counted (608.2h).
func TestScourgeOfValkasCountsTheDragonsAsItResolves(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Charix, the Raging Isle"}, mainPhase([]string{"Rapacious Dragon", "Lightning Bolt"},
		slices.Concat(lands("Mountain", 6), permanentsNamed("Scourge of Valkas", "Shimmer Dragon"), opponents("Charix, the Raging Isle"))...))
	mustCast(t, g, "Rapacious Dragon")
	passRound(t, g) // the spell resolves, and both abilities are put on the stack
	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 0, "Rapacious Dragon").ID))

	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 1, "Charix, the Raging Isle").Damage; got != 2 {
		t.Errorf("damage on Charix = %d, want 2", got)
	}
}

// TestScourgeOfValkasPumpsItself checks "{R}: This creature gets +1/+0 until end of turn.".
func TestScourgeOfValkasPumpsItself(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Scourge of Valkas", "Mountain")...))

	mustActivateAndResolve(t, g, "Scourge of Valkas", 1)
	if got := powerToughness(t, g, "Scourge of Valkas"); got != [2]int{5, 4} {
		t.Errorf("Scourge of Valkas = %v, want 5/4", got)
	}

	mustPassTo(t, g, g.Turn()+1, model.StepUpkeep)
	if got := powerToughness(t, g, "Scourge of Valkas"); got != [2]int{4, 4} {
		t.Errorf("Scourge of Valkas next turn = %v, want 4/4", got)
	}
}
