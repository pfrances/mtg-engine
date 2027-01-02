package engine_test

// Necrogen Rotpriest: "Toxic 2 / Whenever a creature you control with toxic deals combat damage to a player, that player gets an additional poison counter. /
// {1}{B}{G}: Target creature you control with toxic gains deathtouch until end of turn."

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule702_164c_NecrogenRotpriestGivesAnAdditionalPoisonCounterForEachCreatureWithToxic checks 702.164c, 603.2: a creature with toxic that deals combat damage to a player,
// Venerated Rotpriest (toxic 1), gives them its poison counter and one more from Necrogen Rotpriest, once, and a creature without toxic, Grizzly Bears, gives them none.
// Necrogen Rotpriest attacking alone gives its two poison counters of toxic 2 and the one more of its own trigger.
func TestRule702_164c_NecrogenRotpriestGivesAnAdditionalPoisonCounterForEachCreatureWithToxic(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		attacker string
		want     int
	}{
		{name: "creature_with_toxic", attacker: "Venerated Rotpriest", want: 2},
		{name: "creature_without_toxic", attacker: "Grizzly Bears", want: 0},
		{name: "necrogen_rotpriest_itself", attacker: "Necrogen Rotpriest", want: 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			attacker := engine.PutOntoBattlefield(g, 0, "Necrogen Rotpriest")
			if tc.attacker != "Necrogen Rotpriest" {
				attacker = engine.PutOntoBattlefield(g, 0, tc.attacker)
			}
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			mustPassUntil(t, g, 1, model.StepCombatDamage)
			passAll(t, g) // the ability, if it triggered, resolves

			if got := g.PoisonCounters(1); got != tc.want {
				t.Errorf("PoisonCounters(1) = %d, want %d", got, tc.want)
			}
		})
	}
}

// necrogenGivesDeathtouch is the index of Necrogen Rotpriest's activated ability, after its toxic 2 and the triggered ability printed before it.
const necrogenGivesDeathtouch = 2

// TestRule602_2_NecrogenRotpriestGivesDeathtouchToATargetCreatureWithToxic checks 602.2, 115.1, 702.2: its ability targets a creature its controller controls with toxic,
// Venerated Rotpriest, which gains deathtouch until end of turn; Grizzly Bears has no toxic, so it isn't a legal target.
func TestRule602_2_NecrogenRotpriestGivesDeathtouchToATargetCreatureWithToxic(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	necrogen := engine.PutOntoBattlefield(g, 0, "Necrogen Rotpriest")
	venerated := engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	for _, c := range []model.Color{model.ColorColorless, model.ColorBlack, model.ColorGreen} {
		engine.AddMana(g, 0, c)
	}

	err := g.ActivateAbility(0, necrogen, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})
	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Fatalf("ActivateAbility(0, Necrogen Rotpriest, targeting Grizzly Bears) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
	if err := g.ActivateAbility(0, necrogen, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(model.TargetObject(venerated))}); err != nil {
		t.Fatalf("ActivateAbility(0, Necrogen Rotpriest, targeting Venerated Rotpriest) returned unexpected error: %v", err)
	}
	passAll(t, g)

	if !engine.HasKeyword(g, venerated, model.KeywordDeathtouch) {
		t.Errorf("Venerated Rotpriest has no deathtouch after the ability resolved, want it")
	}
	if engine.HasKeyword(g, bears, model.KeywordDeathtouch) {
		t.Errorf("Grizzly Bears has deathtouch, want none")
	}
}
