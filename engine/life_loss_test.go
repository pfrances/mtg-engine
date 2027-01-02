package engine_test

import (
	"slices"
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

// TestRule614_1a_BloodletterDoublesTheLifeAnOpponentLoses checks 614.1a, 120.4c: on the turn of Bloodletter of Aclazotz's controller, an opponent loses twice the life
// an effect or damage would have them lose. The damage dealt is the same, so lifelink gains no more, and Exquisite Blood gains what is lost.
func TestRule614_1a_BloodletterDoublesTheLifeAnOpponentLoses(t *testing.T) {
	t.Parallel()

	black, colorless := model.ColorBlack, model.ColorColorless
	tests := []struct {
		name     string
		also     string // another permanent of player 0's
		loseLife func(t *testing.T, g *engine.Game)
		want     []int // the life totals of players 0 and 1
	}{
		{name: "damage_from_lifelink", loseLife: attackPlayerOne("Relentless Drednok"), want: []int{41, 38}},
		{name: "an_effect_that_reads_the_life_lost", loseLife: func(t *testing.T, g *engine.Game) {
			t.Helper()

			mustCastWith(t, g, 0, "Exsanguinate", engine.CastChoices{X: 1}, black, black, colorless)
			mustResolveStack(t, g)
		}, want: []int{46, 38}},
		{name: "a_trigger_on_the_life_lost", also: "Exquisite Blood", loseLife: attackPlayerOne("Hill Giant"), want: []int{46, 34}},
		{name: "two_Bloodletters", also: "Bloodletter of Aclazotz", loseLife: attackPlayerOne("Hill Giant"), want: []int{40, 28}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Bloodletter of Aclazotz")
			if tc.also != "" {
				engine.PutOntoBattlefield(g, 0, tc.also)
			}
			tc.loseLife(t, g)

			if got := []int{g.Life(0), g.Life(1)}; !slices.Equal(got, tc.want) {
				t.Errorf("life of players 0 and 1 = %v, want %v", got, tc.want)
			}
		})
	}
}

// attackPlayerOne has player 0 attack player 1 with the creature, and what that triggers resolve.
func attackPlayerOne(creature string) func(t *testing.T, g *engine.Game) {
	return func(t *testing.T, g *engine.Game) {
		t.Helper()

		id := engine.PutOntoBattlefield(g, 0, creature)
		mustReachDeclareAttackers(t, g)
		mustDeclareAttackers(t, g, model.Attack{Attacker: id, Defender: 1})
		mustPassUntil(t, g, 1, model.StepCombatDamage)
		mustResolveStack(t, g)
	}
}

// TestRule119_4_PayingLifeIsLosingItWhichIsReplaced checks 119.4, 614.1a: player 1 pays 3 life for Bitter Triumph on the turn of Bloodletter of Aclazotz's controller,
// which they can with 3 life, and lose 6.
func TestRule119_4_PayingLifeIsLosingItWhichIsReplaced(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.SetLife(g, 1, 3) // before Bloodletter of Aclazotz, which would double the loss that sets it
	engine.PutOntoBattlefield(g, 0, "Bloodletter of Aclazotz")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustPass(t, g, 0) // player 1 receives priority
	triumph := engine.PutInHand(g, 1, "Bitter Triumph")[0]
	engine.AddMana(g, 1, model.ColorBlack)
	engine.AddMana(g, 1, model.ColorColorless)
	choices := engine.CastChoices{Targets: oneEach(model.TargetObject(bears)), AdditionalChoice: pay3Life}
	if err := g.CastSpell(1, triumph, choices); err != nil {
		t.Fatalf("CastSpell(1, Bitter Triumph, %+v) returned unexpected error: %v", choices, err)
	}

	if got := g.Life(1); got != -3 {
		t.Errorf("Life(1) = %d, want -3", got)
	}
}

// TestRule101_4_LifeLossReplacementChoicesAreMadeInAPNAPOrder checks 101.4, 616.1: player 2 is attacked before player 1, and each orders the two Bloodletters of Aclazotz
// that would double what they lose at once, player 1 first.
func TestRule101_4_LifeLossReplacementChoicesAreMadeInAPNAPOrder(t *testing.T) {
	t.Parallel()

	chooser := &asked{}
	g := mustNewGameInMainPhaseWith(t, chooser)
	engine.PutOntoBattlefield(g, 0, "Bloodletter of Aclazotz")
	engine.PutOntoBattlefield(g, 0, "Bloodletter of Aclazotz")
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 2}, model.Attack{Attacker: bears, Defender: 1})
	mustPassUntil(t, g, 1, model.StepCombatDamage)

	var players []model.PlayerID
	for _, c := range chooser.choices {
		if c.Purpose.Action == model.ActionApplyReplacement {
			players = append(players, c.Player)
		}
	}
	if want := []model.PlayerID{1, 2}; !slices.Equal(players, want) {
		t.Errorf("players asked which replacement applies = %v, want %v", players, want)
	}
}
