package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// enragedRevolutionary is Enraged Revolutionary: "Dethrone".
func enragedRevolutionary() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Enraged Revolutionary", Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 1,
		Oracle:    "Dethrone (Whenever this creature attacks the player with the most life or tied for most life, put a +1/+1 counter on it.)",
		Abilities: []model.Ability{model.Dethrone().Paragraph(1)},
	})
}

// dethroneStart is player 0 about to declare attackers with Enraged Revolutionary, the players having these life totals.
func dethroneStart(life ...int) engine.Start {
	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Battlefield: []engine.Permanent{{Card: "Enraged Revolutionary"}}}
	for _, l := range life {
		s.Players = append(s.Players, engine.PlayerStart{Life: l, Library: engine.NewLibrary("Island", "Island")})
	}
	return s
}

// TestRule702_105a_DethroneCountsAnAttackOnAPlayerWithTheMostLife checks "Whenever this creature attacks the player with the most life or tied for most life": the
// attacking player's own life counts among them.
func TestRule702_105a_DethroneCountsAnAttackOnAPlayerWithTheMostLife(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		life []int
		want int
	}{
		"tied":                       {life: []int{20, 20}, want: 1},
		"the_most":                   {life: []int{20, 21}, want: 1},
		"less_than_the_attacker":     {life: []int{20, 19}, want: 0},
		"less_than_another_opponent": {life: []int{10, 20, 21}, want: 0},
		"tied_with_another_opponent": {life: []int{10, 21, 21}, want: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, enragedRevolutionary())}, dethroneStart(tt.life...))
			attacker := g.Permanents(0)[0]
			mustReachDeclareAttackers(t, g)

			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			mustResolveStack(t, g)

			if got := g.Counters(attacker, model.CounterKindPlusOnePlusOne); got != tt.want {
				t.Errorf("+1/+1 counters with life totals %v = %d, want %d", tt.life, got, tt.want)
			}
		})
	}
}

// TestRule702_105a_DethroneCountsNoAttackOnAPlaneswalker checks "attacks the player": a planeswalker of the player with the most life isn't the player (508.1b).
func TestRule702_105a_DethroneCountsNoAttackOnAPlaneswalker(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, enragedRevolutionary(), jaceBeleren())}, dethroneStart(20, 20))
	attacker, walker := g.Permanents(0)[0], putWalker(g, 1, jace, 3)
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1, Planeswalker: walker})
	mustResolveStack(t, g)

	if got := g.Counters(attacker, model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("+1/+1 counters after attacking a planeswalker = %d, want 0", got)
	}
}

// TestRule702_105a_DethroneDoesNotCheckTheLifeTotalsAgain checks that the most life is part of the trigger event, not an "if" clause (603.4): the attacker's
// controller gains life with Hope Charm before the ability resolves.
func TestRule702_105a_DethroneDoesNotCheckTheLifeTotalsAgain(t *testing.T) {
	t.Parallel()

	start := dethroneStart(20, 20)
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Plains"})
	start.Players[0].Hand = []string{"Hope Charm"}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, enragedRevolutionary())}, start)
	attacker := g.Permanents(0)[0]
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{1}, Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err != nil {
		t.Fatalf("CastSpell(0, Hope Charm) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := g.Counters(attacker, model.CounterKindPlusOnePlusOne); g.Life(0) != 22 || got != 1 {
		t.Errorf("life %d, +1/+1 counters %d, want 22 and 1", g.Life(0), got)
	}
}
