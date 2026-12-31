package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestElegyAcolyteVoidMakesARobotWhenANonlandPermanentLeftThisTurn checks "Void — At the beginning of your end step,
// if a nonland permanent left the battlefield this turn or a spell was warped this turn, create a 2/2 colorless Robot artifact creature token."
// It covers a creature leaving (yours or an opponent's), a token leaving, and confirms it does not trigger on an opponent's end step.
func TestElegyAcolyteVoidMakesARobotWhenANonlandPermanentLeftThisTurn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target engine.Permanent
	}{
		{name: "own_creature", target: engine.Permanent{Card: "Grizzly Bears"}},
		{name: "opponents_creature", target: engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}},
		{name: "token", target: engine.Permanent{Card: "Grizzly Bears", Token: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := threePlayers(with([]engine.Permanent{{Card: "Elegy Acolyte"}, tc.target, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1}, {Card: "Plains", Owner: 1, EnteredUnder: 1}}, "Plains")...)
			s.Players[0].Hand = []string{"Swords to Plowshares"}
			s.Players[1].Hand = []string{"Swords to Plowshares"}
			g := mustGameAt(t, s)
			target := mustPermanentNamed(t, g, tc.target.EnteredUnder, "Grizzly Bears")
			mustCast(t, g, "Swords to Plowshares", model.TargetObject(target.ID))
			mustResolveStack(t, g)

			mustPassTo(t, g, 3, model.StepEnd)
			mustResolveStack(t, g)
			if got := countNamed(g, 0, "Robot Token"); got != 1 {
				t.Fatalf("player 0 controls %d Robot tokens, want 1", got)
			}
			robot := mustPermanentNamed(t, g, 0, "Robot Token")
			if robot.Power != 2 || robot.Toughness != 2 || robot.Colors != 0 ||
				!robot.Types.Has(model.CardTypeArtifact) || !robot.Types.Has(model.CardTypeCreature) || !robot.Subtypes.Has("Robot") {
				t.Errorf("Robot token = %+v, want a 2/2 colorless Robot artifact creature", robot)
			}

			// Next turn is an opponent's turn; destroying a creature on it does not trigger your Void.
			mustPassTo(t, g, 4, model.StepPrecombatMain)
			giant := mustPermanentNamed(t, g, 1, "Hill Giant")
			if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(giant.ID)}}}); err != nil {
				t.Fatalf("CastSpell(1, Swords to Plowshares) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)
			mustPassTo(t, g, 4, model.StepEnd)
			mustResolveStack(t, g)
			if got := countNamed(g, 0, "Robot Token"); got != 1 {
				t.Errorf("player 0 controls %d Robot tokens after an opponent's end step, want 1", got)
			}
		})
	}
}

// TestElegyAcolyteVoidIgnoresLandsPhasingNonWarpAltCostsAndLateDepartures checks that only a nonland permanent leaving
// before the end step begins, or a spell cast for its warp cost, satisfies Void.
func TestElegyAcolyteVoidIgnoresLandsPhasingNonWarpAltCostsAndLateDepartures(t *testing.T) {
	t.Parallel()

	t.Run("land_leaving", func(t *testing.T) {
		t.Parallel()

		s := threePlayers(engine.Permanent{Card: "Elegy Acolyte"}, engine.Permanent{Card: "Evolving Wilds"})
		s.Players[0].Library = engine.NewLibrary("Swamp", "Swamp")
		g := mustGameAt(t, s)
		wilds := mustPermanentNamed(t, g, 0, "Evolving Wilds")
		if err := g.ActivateAbility(0, wilds.ID, 0, engine.CastChoices{}); err != nil {
			t.Fatalf("ActivateAbility(0, Evolving Wilds) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		mustPassTo(t, g, 3, model.StepEnd)
		mustResolveStack(t, g)
		if got := countNamed(g, 0, "Robot Token"); got != 0 {
			t.Errorf("Robot tokens after only a land left = %d, want 0", got)
		}
	})

	t.Run("phasing_out", func(t *testing.T) {
		t.Parallel()

		s := threePlayers(with([]engine.Permanent{{Card: "Elegy Acolyte"}, {Card: "Grizzly Bears"}}, "Plains", "Island", "Forest", "Forest", "Forest")...)
		s.Players[0].Hand = []string{"Brokers Confluence"}
		g := mustGameAt(t, s)
		bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
		if err := g.CastSpell(0, mustInHand(t, g, "Brokers Confluence"), engine.CastChoices{
			Modes:   []int{1, 1, 1},
			Targets: [][]model.Target{{model.TargetObject(bears.ID)}, {model.TargetObject(bears.ID)}, {model.TargetObject(bears.ID)}},
		}); err != nil {
			t.Fatalf("CastSpell(0, Brokers Confluence) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		mustPassTo(t, g, 3, model.StepEnd)
		mustResolveStack(t, g)
		if got := countNamed(g, 0, "Robot Token"); got != 0 {
			t.Errorf("Robot tokens after phasing out = %d, want 0", got)
		}
	})

	t.Run("non_warp_alternative_cost", func(t *testing.T) {
		t.Parallel()

		s := threePlayers(engine.Permanent{Card: "Elegy Acolyte"}, engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Mountain"})
		s.Players[0].Hand = []string{"Fireblast"}
		g := mustGameAt(t, s)
		if err := g.CastSpell(0, mustInHand(t, g, "Fireblast"), engine.CastChoices{
			Way:     spellcast.Way{AlternativeCost: model.AlternativeCostKindRatherThanPayingManaCost},
			Targets: [][]model.Target{{model.TargetPlayer(1)}},
			Paid:    g.Permanents(0)[1:], // the two Mountains
		}); err != nil {
			t.Fatalf("CastSpell(0, Fireblast) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		mustPassTo(t, g, 3, model.StepEnd)
		mustResolveStack(t, g)
		if got := countNamed(g, 0, "Robot Token"); got != 0 {
			t.Errorf("Robot tokens after Fireblast (non-warp alt cost, only lands sacrificed) = %d, want 0", got)
		}
	})

	t.Run("leaving_after_end_step_began", func(t *testing.T) {
		t.Parallel()

		s := threePlayers(with([]engine.Permanent{{Card: "Elegy Acolyte"}, {Card: "Grizzly Bears"}}, "Plains")...)
		s.Players[0].Hand = []string{"Swords to Plowshares"}
		g := mustGameAt(t, s)
		bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
		mustPassTo(t, g, 3, model.StepEnd)
		mustCast(t, g, "Swords to Plowshares", model.TargetObject(bears.ID))
		mustResolveStack(t, g)
		if got := countNamed(g, 0, "Robot Token"); got != 0 {
			t.Errorf("Robot tokens when permanent left during the end step = %d, want 0", got)
		}
	})
}

// TestElegyAcolyteVoidCountsWarpedSpellsEvenIfCounteredOrByALeavingPlayer checks 702.185c, 800.4i:
// a spell cast for its warp cost triggers Void even when countered (no permanent leaves), even if cast by an opponent who then left,
// and casting that warped card from exile on a later turn for its normal mana cost does not trigger Void.
func TestElegyAcolyteVoidCountsWarpedSpellsEvenIfCounteredOrByALeavingPlayer(t *testing.T) {
	t.Parallel()

	t.Run("countered_warp", func(t *testing.T) {
		t.Parallel()

		s := threePlayers(with([]engine.Permanent{{Card: "Elegy Acolyte"}}, "Plains", "Forest", "Island", "Island")...)
		s.Players[0].Hand = []string{"Knight Luminary"}
		s.Players[1].Hand = []string{"Counterspell"}
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Island", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Island", Owner: 1, EnteredUnder: 1})
		g := mustGameAt(t, s)

		if err := g.CastSpell(0, mustInHand(t, g, "Knight Luminary"), engine.CastChoices{
			Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindWarp},
		}); err != nil {
			t.Fatalf("CastSpell(0, Knight Luminary, warp) returned unexpected error: %v", err)
		}
		spell := g.Stack()[0]
		g.PassPriority()
		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(spell)}}}); err != nil {
			t.Fatalf("CastSpell(1, Counterspell) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		mustPassTo(t, g, 3, model.StepEnd)
		mustResolveStack(t, g)
		if got := countNamed(g, 0, "Robot Token"); got != 1 {
			t.Errorf("Robot tokens after countered warp = %d, want 1", got)
		}
	})

	t.Run("opponent_warps_and_leaves", func(t *testing.T) {
		t.Parallel()

		s := threePlayers(
			engine.Permanent{Card: "Elegy Acolyte"},
			engine.Permanent{Card: "Island"}, engine.Permanent{Card: "Island"},
			engine.Permanent{Card: "Vedalken Orrery", Owner: 1, EnteredUnder: 1},
			engine.Permanent{Card: "Plains", Owner: 1, EnteredUnder: 1},
			engine.Permanent{Card: "Plains", Owner: 1, EnteredUnder: 1},
		)
		s.Players[0].Hand = []string{"Counterspell"}
		s.Players[1].Hand = []string{"Knight Luminary"}
		g := mustGameAt(t, s)

		g.PassPriority()
		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{
			Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindWarp},
		}); err != nil {
			t.Fatalf("CastSpell(1, Knight Luminary, warp) returned unexpected error: %v", err)
		}
		spell := g.Stack()[0]
		g.PassPriority() // 1 passes
		g.PassPriority() // 2 passes
		if err := g.CastSpell(0, mustInHand(t, g, "Counterspell"), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(spell)}}}); err != nil {
			t.Fatalf("CastSpell(0, Counterspell) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		if err := g.Concede(1); err != nil {
			t.Fatalf("Concede(1) returned unexpected error: %v", err)
		}

		mustPassTo(t, g, 3, model.StepEnd)
		mustResolveStack(t, g)
		if got := countNamed(g, 0, "Robot Token"); got != 1 {
			t.Errorf("Robot tokens after opponent warped a spell and left = %d, want 1", got)
		}
	})

	t.Run("warped_card_cast_normally_later_turn", func(t *testing.T) {
		t.Parallel()

		s := threePlayers(with([]engine.Permanent{{Card: "Elegy Acolyte"}}, "Plains", "Plains", "Plains", "Plains")...)
		s.Players[0].Hand = []string{"Knight Luminary"}
		g := mustGameAt(t, s)

		if err := g.CastSpell(0, mustInHand(t, g, "Knight Luminary"), engine.CastChoices{
			Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindWarp},
		}); err != nil {
			t.Fatalf("CastSpell(0, Knight Luminary, warp) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g) // Knight Luminary enters and makes a Soldier token
		mustPassTo(t, g, 3, model.StepEnd)
		mustResolveStack(t, g) // warp exiles Knight Luminary; Void makes a Robot token
		if got := countNamed(g, 0, "Robot Token"); got != 1 {
			t.Fatalf("Robot tokens on warp turn = %d, want 1", got)
		}

		mustPassTo(t, g, 6, model.StepPrecombatMain) // player 0's next turn
		var exiled model.ObjectID
		for _, id := range g.Exile() {
			if nameOf(g, id) == "Knight Luminary" {
				exiled = id
				break
			}
		}
		if exiled == 0 {
			t.Fatalf("Knight Luminary is not in exile on the next turn")
		}
		if err := g.CastSpell(0, exiled, engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(0, exiled Knight Luminary) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		mustPassTo(t, g, 6, model.StepEnd)
		mustResolveStack(t, g)
		if got := countNamed(g, 0, "Robot Token"); got != 1 {
			t.Errorf("Robot tokens after casting warped card normally from exile = %d, want 1", got)
		}
	})
}
