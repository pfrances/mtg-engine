package engine_test

// Platinum Emperion: "Your life total can't change. (You can't gain or lose life. You can't pay any amount of life except 0.)" (119.7, 119.8)

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule119_8_PlatinumEmperionsControllerLosesNoLifeToCombatDamageNorGainsAnyFromLifelink checks 119.7, 119.8, 120.3a, 120.3f and Platinum Emperion's rulings of 2018-12-07:
// Vampire Nighthawk's 2 combat damage to the player who controls Emperion doesn't change their life total, and its controller still gains 2 life; when its controller controls Emperion,
// the player dealt the damage loses 2 life and its controller gains none.
func TestRule119_8_PlatinumEmperionsControllerLosesNoLifeToCombatDamageNorGainsAnyFromLifelink(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name               string
		emperion           engine.PlayerID
		attacker, defender int // the life totals after combat damage
	}{
		{name: "of_the_player_dealt_damage", emperion: 1, attacker: 42, defender: 40},
		{name: "of_the_lifelink_creatures_controller", emperion: 0, attacker: 40, defender: 38},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, tc.emperion, "Platinum Emperion")
			nighthawk := engine.PutOntoBattlefield(g, 0, "Vampire Nighthawk")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: nighthawk, Defender: 1})
			mustPassUntil(t, g, 1, engine.StepEndOfCombat)

			if got := g.Life(0); got != tc.attacker {
				t.Errorf("Life(0) = %d, want %d", got, tc.attacker)
			}
			if got := g.Life(1); got != tc.defender {
				t.Errorf("Life(1) = %d, want %d", got, tc.defender)
			}
		})
	}
}

// TestRule119_7_APlayerWhoCantGainLifeLosesItAndOneWhoCantLoseItGainsIt checks 119.7, 119.8, 613.11: each of the two rules says nothing of the other change. Vampire Nighthawk's 2 combat damage
// has player 1 lose 2 life and its controller gain none when players can't gain life, and player 1 lose none and its controller gain 2 when they can't lose any.
// Platinum Emperion, the one card of the catalog with either rule, has both, so the artifact with one of them is of the test's own.
func TestRule119_7_APlayerWhoCantGainLifeLosesItAndOneWhoCantLoseItGainsIt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name               string
		rule               model.RulesMod
		attacker, defender int // the life totals after combat damage
	}{
		{name: "players_cant_gain_life", rule: model.CantGainLife{}, attacker: 40, defender: 38},
		{name: "players_cant_lose_life", rule: model.CantLoseLife{}, attacker: 42, defender: 40},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutCardOntoBattlefield(g, 2, model.Permanent(model.CopiableValues{
				Name: "Test Idol", Types: model.NewTypeSet(model.CardTypeArtifact),
				Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: tc.rule}}}}},
			}))
			nighthawk := engine.PutOntoBattlefield(g, 0, "Vampire Nighthawk")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: nighthawk, Defender: 1})
			mustPassUntil(t, g, 1, engine.StepEndOfCombat)

			if got := g.Life(0); got != tc.attacker {
				t.Errorf("Life(0) = %d, want %d", got, tc.attacker)
			}
			if got := g.Life(1); got != tc.defender {
				t.Errorf("Life(1) = %d, want %d", got, tc.defender)
			}
		})
	}
}

// TestRule119_8_ExsanguinateGainsTheLifeItsOpponentsLost checks 119.7, 119.8, 608.2c: Exsanguinate with X = 3 has each opponent of player 0 lose 3 life, and player 0 gain the life lost
// this way: 6 when player 2 controls Platinum Emperion and loses none, of three opponents; when player 0 controls it, the opponents lose 3 each and player 0 gains none.
func TestRule119_8_ExsanguinateGainsTheLifeItsOpponentsLost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		emperion engine.PlayerID
		want     []int // the life totals of players 0 to 3 once it resolves
	}{
		{name: "an_opponent_controls_Platinum_Emperion", emperion: 2, want: []int{46, 37, 40, 37}},
		{name: "its_controller_controls_Platinum_Emperion", emperion: 0, want: []int{40, 37, 37, 37}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, tc.emperion, "Platinum Emperion")
			mustCastWith(t, g, 0, "Exsanguinate", engine.CastChoices{X: 3}, engine.ColorBlack, engine.ColorBlack, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)
			passAll(g)

			var got []int
			for p := range engine.PlayerID(4) {
				got = append(got, g.Life(p))
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("Life(0..3) = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestRule119_8_PlatinumEmperionsControllerCantPayLife checks 119.8, 107.4f, 601.2h: the player who controls Platinum Emperion can't pay Tezzeret's Gambit's {U/P} with 2 life,
// so can't cast it with {3} alone, and casts it with {3}{U}, paying no life.
func TestRule119_8_PlatinumEmperionsControllerCantPayLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Platinum Emperion")
	spell := gambitSpell(g, 40, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)

	if err := g.CastSpell(0, spell, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughLife) {
		t.Fatalf("CastSpell(0, %s) with {3} and 40 life under Platinum Emperion returned %v, want %v", tezzeretsGambit, err, engine.ErrNotEnoughLife)
	}
	engine.AddMana(g, 0, engine.ColorBlue)
	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) with {3}{U} returned unexpected error: %v", tezzeretsGambit, err)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40", got)
	}
}

// TestRule119_8_FleshgorgersWardCantBePaidByThePlayerWhoControlsPlatinumEmperion checks 119.8, 702.21a: player 1, at 20 life, controls Platinum Emperion, so can't pay
// the 7 life of Phyrexian Fleshgorger's ward, and Swords to Plowshares is countered.
func TestRule119_8_FleshgorgersWardCantBePaidByThePlayerWhoControlsPlatinumEmperion(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	fleshgorger := engine.PutOntoBattlefield(g, 0, "Phyrexian Fleshgorger")
	engine.SetLife(g, 1, 20) // as if they had lost it before Platinum Emperion came
	engine.PutOntoBattlefield(g, 1, "Platinum Emperion")
	g.PassPriority() // player 1 receives priority
	mustSwordsAt(t, g, 1, fleshgorger)
	resolveStack(t, g)

	if !controls(g, 0, fleshgorger) {
		t.Errorf("Permanents(0) = %q, want Phyrexian Fleshgorger", permanentNames(g, 0))
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Swords to Plowshares"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q: countered", got, want)
	}
	if got := g.Life(1); got != 20 {
		t.Errorf("Life(1) = %d, want 20", got)
	}
}
