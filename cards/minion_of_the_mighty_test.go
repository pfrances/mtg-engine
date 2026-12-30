package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMinionOfTheMightyPutsADragonAttackingIfSixPowerAttacked checks "Pack tactics — Whenever this creature attacks, if you attacked with creatures with total
// power 6 or greater this combat, you may put a Dragon creature card from your hand onto the battlefield tapped and attacking.": the power is that of the
// creatures as they were declared, 6 being enough and 5 not.
func TestMinionOfTheMightyPutsADragonAttackingIfSixPowerAttacked(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		attackers []string
		want      int
	}{
		{name: "six_power", attackers: []string{"Hill Giant", "Hill Giant"}, want: 1},
		{name: "five_power", attackers: []string{"Hill Giant", "Grizzly Bears"}, want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := threePlayers(permanentsNamed(append([]string{"Minion of the Mighty"}, tc.attackers...)...)...)
			s.Players[0].Hand = []string{"Lathliss, Dragon Queen"}
			g := mustGameChoosingAt(t, allTargets{}, s)
			mustPassTo(t, g, 3, model.StepDeclareAttackers)
			var attacks []model.Attack
			for _, id := range g.Permanents(0) {
				attacks = append(attacks, model.Attack{Attacker: id, Defender: 1})
			}
			mustDeclareAttackers(t, g, attacks...)
			mustResolveStack(t, g)

			if got := countNamed(g, 0, "Lathliss, Dragon Queen"); got != tc.want {
				t.Errorf("player 0 controls %d Lathliss, want %d", got, tc.want)
			}
		})
	}
}

// TestMinionOfTheMightyCountsTheAttackersOfThisCombatAsDeclared checks "you attacked with creatures with total power 6 or greater this combat": one of them that
// died since still counts, and those of the turn's first combat don't count in the second.
func TestMinionOfTheMightyCountsTheAttackersOfThisCombatAsDeclared(t *testing.T) {
	t.Parallel()

	start := func() *engine.Game {
		s := threePlayers(permanentsNamed("Minion of the Mighty", "Hill Giant", "Hill Giant", "Aggravated Assault", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...)
		s.Players[0].Hand = []string{"Lathliss, Dragon Queen", "Lightning Bolt"}
		return mustGameChoosingAt(t, allTargets{}, s)
	}
	attack := func(g *engine.Game, ids ...model.ObjectID) {
		mustPassTo(t, g, 3, model.StepDeclareAttackers)
		var attacks []model.Attack
		for _, id := range ids {
			attacks = append(attacks, model.Attack{Attacker: id, Defender: 1})
		}
		mustDeclareAttackers(t, g, attacks...)
	}

	g := start()
	attack(g, g.Permanents(0)[:3]...)
	mustCast(t, g, "Lightning Bolt", model.TargetObject(g.Permanents(0)[1]))
	mustResolveStack(t, g)
	if got := [2]int{countNamed(g, 0, "Hill Giant"), countNamed(g, 0, "Lathliss, Dragon Queen")}; got != [2]int{1, 1} {
		t.Errorf("Hill Giants and Lathliss = %v once an attacker died, want [1 1]", got)
	}

	g = start()
	minion, giants := g.Permanents(0)[0], g.Permanents(0)[1:3]
	attack(g, giants...)
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	if err := g.ActivateAbility(0, g.Permanents(0)[3], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Aggravated Assault) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	attack(g, minion)
	mustResolveStack(t, g)
	if got := countNamed(g, 0, "Lathliss, Dragon Queen"); got != 0 {
		t.Errorf("player 0 controls %d Lathliss after attacking with 0 power in the second combat, want none", got)
	}
}
