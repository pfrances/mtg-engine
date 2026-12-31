package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestAntManCantBeBlockedByCreaturesWithGreaterPower checks "Ant-Man can't be blocked by creatures with greater power.".
func TestAntManCantBeBlockedByCreaturesWithGreaterPower(t *testing.T) {
	t.Parallel()

	const antMan = "Ant-Man, Elusive Avenger"
	g := mustGameAt(t, mainPhase(nil, with(theirs("Grizzly Bears", "Mother of Runes"), antMan)...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	attacker := mustPermanentNamed(t, g, 0, antMan).ID
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	mustPassTo(t, g, 3, model.StepDeclareBlockers)

	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID
	if err := g.DeclareBlockers(1, []model.Block{{Blocker: bears, Attacker: attacker}}); err == nil {
		t.Error("DeclareBlockers() with a creature of greater power returned no error")
	}
	mustDeclareBlockers(t, g, model.Block{Blocker: mustPermanentNamed(t, g, 1, "Mother of Runes").ID, Attacker: attacker})
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got := countNamed(g, 0, "Treasure Token"); got != 0 {
		t.Errorf("Treasures after being blocked = %d, want 0", got)
	}
}

// TestAntManCreatesThatManyTreasures checks "Whenever Ant-Man deals combat damage to a player, create that many Treasure tokens.".
func TestAntManCreatesThatManyTreasures(t *testing.T) {
	t.Parallel()

	const antMan = "Ant-Man, Elusive Avenger"
	perms := with(nil, antMan)
	perms[0].Counters = model.Counters{}.With(model.CounterKindPlusOnePlusOne, 2)
	g := mustGameAt(t, mainPhase(nil, perms...))

	mustAttackWith(t, g, []string{antMan}, []model.PlayerID{1})

	if got := countNamed(g, 0, "Treasure Token"); got != 3 {
		t.Errorf("Treasures = %d, want 3", got)
	}
}
