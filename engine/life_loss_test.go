package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule119_3_LosingLifeTriggersWhateverMakesThePlayerLoseIt checks 119.3, 119.4, 120.3a: Exquisite Blood's controller gains the life an opponent loses to combat damage,
// to an effect (Exsanguinate, which also gains them the 9 lost) and to paying it (Toxic Deluge's additional cost).
func TestRule119_3_LosingLifeTriggersWhateverMakesThePlayerLoseIt(t *testing.T) {
	t.Parallel()

	black, colorless := model.ColorBlack, model.ColorColorless
	tests := []struct {
		name        string
		controller  model.PlayerID // of Exquisite Blood
		loseLife    func(t *testing.T, g *engine.Game)
		controllers int // life once everything has resolved
	}{
		{name: "combat_damage", controller: 0, controllers: 43, loseLife: func(t *testing.T, g *engine.Game) {
			t.Helper()

			giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1})
			mustPassUntil(t, g, 1, model.StepEndOfCombat)
		}},
		{name: "an_effect", controller: 0, controllers: 58, loseLife: func(t *testing.T, g *engine.Game) {
			t.Helper()

			mustCastWith(t, g, 0, "Exsanguinate", engine.CastChoices{X: 3}, black, black, colorless, colorless, colorless)
			mustResolveStack(t, g)
		}},
		{name: "paying_it", controller: 1, controllers: 42, loseLife: func(t *testing.T, g *engine.Game) {
			t.Helper()

			mustCastWith(t, g, 0, "Toxic Deluge", engine.CastChoices{X: 2}, black, colorless, colorless)
			mustResolveStack(t, g)
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, tc.controller, "Exquisite Blood")
			tc.loseLife(t, g)

			if got := g.Life(tc.controller); got != tc.controllers {
				t.Errorf("Life(%d) = %d, want %d", tc.controller, got, tc.controllers)
			}
		})
	}
}

// TestRule119_8_APlayerWhoCantLoseLifeHasNoLifeLossEvent checks 119.8, 614.17c: an opponent who controls Platinum Emperion loses nothing to combat damage,
// and Exquisite Blood gains nothing.
func TestRule119_8_APlayerWhoCantLoseLifeHasNoLifeLossEvent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Exquisite Blood")
	engine.PutCardOntoBattlefield(g, 1, platinumEmperion())
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1})
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40", got)
	}
}

// TestRule120_4c_DamageDealtAtOnceIsOneLifeLossForEachPlayerDealtIt checks 120.3a, 120.4c, 603.2c: two creatures attacking player 1 and one attacking player 2
// deal their damage at once, which is one loss of 5 life for player 1 and one of 3 for player 2, so Exquisite Blood triggers twice.
func TestRule120_4c_DamageDealtAtOnceIsOneLifeLossForEachPlayerDealtIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Exquisite Blood")
	attackers := []model.Attack{
		{Attacker: engine.PutOntoBattlefield(g, 0, "Hill Giant"), Defender: 1},
		{Attacker: engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), Defender: 1},
		{Attacker: engine.PutOntoBattlefield(g, 0, "Hill Giant"), Defender: 2},
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attackers...)
	mustPassUntil(t, g, 1, model.StepCombatDamage)

	if got := len(g.Stack()); got != 2 {
		t.Errorf("Stack() has %d abilities, want Exquisite Blood's twice", got)
	}
	mustResolveStack(t, g)
	if got := g.Life(0); got != 48 {
		t.Errorf("Life(0) = %d, want 48", got)
	}
}

// TestRule120_8_DamagePreventedBelowZeroTakesNothingFromTheLifeLost checks 120.8, 615.6: Sphere of Law prevents 2 of the 1 damage a red Raging Goblin deals
// player 1 at once with Grizzly Bears, who lose the 2 of the Bears.
func TestRule120_8_DamagePreventedBelowZeroTakesNothingFromTheLifeLost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 1, sphereOfLaw())
	goblin := engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
		Name: "Raging Goblin", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Goblin", "Berserker"), Power: 1, Toughness: 1,
		Keywords: model.NewKeywordSet(model.KeywordHaste),
	}))
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: goblin, Defender: 1}, model.Attack{Attacker: bears, Defender: 1})
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Life(1); got != 38 {
		t.Errorf("Life(1) = %d, want 38", got)
	}
}
