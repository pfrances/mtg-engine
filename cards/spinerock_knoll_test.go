package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSpinerockKnollPlaysTheHiddenCardOnceAnOpponentWasDealtSevenDamage checks "{R}, {T}: You may play the exiled card without paying its mana cost if an opponent
// was dealt 7 or more damage this turn": the damage dealt to one opponent, combat or not, infect's included (120.3a-b), and no life lost otherwise.
func TestSpinerockKnollPlaysTheHiddenCardOnceAnOpponentWasDealtSevenDamage(t *testing.T) {
	t.Parallel()

	const dreadmaw, elf = "Colossal Dreadmaw", "Llanowar Elves" // 6 and 1 power
	for _, tc := range []struct {
		name      string
		players   int
		creatures []string
		defenders []model.PlayerID // whom each of the creatures attacks
		hand      []string         // the cards player 0 casts after combat, at player 1
		want      bool
	}{
		{name: "seven_damage", creatures: []string{dreadmaw, elf}, defenders: []model.PlayerID{1, 1}, want: true},
		{name: "six_damage", creatures: []string{dreadmaw}, defenders: []model.PlayerID{1}},
		{name: "six_damage_and_two_life_lost", creatures: []string{dreadmaw}, defenders: []model.PlayerID{1}, hand: []string{"Sign in Blood"}},
		{name: "combat_and_noncombat_damage", creatures: []string{"Serra Angel"}, defenders: []model.PlayerID{1}, hand: []string{"Lightning Bolt"}, want: true},
		{name: "damage_from_infect", creatures: []string{dreadmaw, "Glistener Elf"}, defenders: []model.PlayerID{1, 1}, want: true},
		{name: "split_among_two_opponents", players: 3, creatures: []string{dreadmaw, "Serra Angel"}, defenders: []model.PlayerID{1, 2}},
		{name: "seven_damage_to_the_second_opponent", players: 3, creatures: []string{dreadmaw, elf}, defenders: []model.PlayerID{2, 2}, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			players := make([]engine.PlayerStart, max(2, tc.players))
			for p := range players {
				players[p].Life = 20
			}
			battlefield := []engine.Permanent{{Card: "Mountain"}, {Card: "Mountain"}, {Card: "Swamp"}, {Card: "Swamp"}}
			for _, c := range tc.creatures {
				battlefield = append(battlefield, engine.Permanent{Card: c})
			}
			players[0].Hand = tc.hand
			g := mustHideAwayUnder(t, nil, "Spinerock Knoll", "Hill Giant", players, battlefield)

			mustAttackWith(t, g, tc.creatures, tc.defenders)
			for _, name := range tc.hand {
				mustCast(t, g, name, model.TargetPlayer(1))
				mustResolveStack(t, g)
			}
			mustActivateHideaway(t, g, "Spinerock Knoll")

			if got := slices.Contains(names(g, g.Permanents(0)), "Hill Giant"); got != tc.want {
				t.Errorf("Hill Giant on the battlefield = %t, want %t", got, tc.want)
			}
		})
	}
}

// TestSpinerockKnollCountsAnOpponentWhoLeftAfterBeingDealtTheDamage checks 800.4i: player 1, at 7 life, is dealt 7 damage and loses the game, and what was dealt to
// them this turn still counts.
func TestSpinerockKnollCountsAnOpponentWhoLeftAfterBeingDealtTheDamage(t *testing.T) {
	t.Parallel()

	creatures := []string{"Colossal Dreadmaw", "Llanowar Elves"}
	battlefield := []engine.Permanent{{Card: "Mountain"}, {Card: creatures[0]}, {Card: creatures[1]}}
	g := mustHideAwayUnder(t, nil, "Spinerock Knoll", "Hill Giant", []engine.PlayerStart{{Life: 20}, {Life: 7}, {Life: 20}}, battlefield)
	mustAttackWith(t, g, creatures, []model.PlayerID{1, 1})

	mustActivateHideaway(t, g, "Spinerock Knoll")

	if !slices.Contains(names(g, g.Permanents(0)), "Hill Giant") {
		t.Error("Hill Giant still hidden, want it played: an opponent who has left was dealt 7 damage this turn")
	}
}

// TestSpinerockKnollCountsNoDamageDealtToItsController checks "an opponent was dealt 7 or more damage": player 1's creatures deal player 0 that much.
func TestSpinerockKnollCountsNoDamageDealtToItsController(t *testing.T) {
	t.Parallel()

	attackers := []string{"Colossal Dreadmaw", "Llanowar Elves"}
	battlefield := []engine.Permanent{{Card: "Mountain"}}
	for _, c := range attackers {
		battlefield = append(battlefield, engine.Permanent{Card: c, Owner: 1, EnteredUnder: 1})
	}
	g := mustHideAwayUnder(t, nil, "Spinerock Knoll", "Hill Giant", []engine.PlayerStart{{Life: 20}, {Life: 20}}, battlefield)
	mustPassTo(t, g, 6, model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 1,
		model.Attack{Attacker: g.Permanents(1)[0], Defender: 0}, model.Attack{Attacker: g.Permanents(1)[1], Defender: 0})
	mustPassTo(t, g, 6, model.StepPostcombatMain)
	mustPass(t, g, 1) // player 1's, the active player

	mustActivateHideaway(t, g, "Spinerock Knoll")

	if slices.Contains(names(g, g.Permanents(0)), "Hill Giant") {
		t.Error("Hill Giant on the battlefield, want it hidden: no opponent was dealt damage")
	}
}

// TestSpinerockKnollCountsTheDamageOfThisTurnOnly checks "this turn": the damage dealt on player 0's turn doesn't count on player 1's.
func TestSpinerockKnollCountsTheDamageOfThisTurnOnly(t *testing.T) {
	t.Parallel()

	creatures := []string{"Colossal Dreadmaw", "Llanowar Elves"}
	battlefield := []engine.Permanent{{Card: "Mountain"}, {Card: creatures[0]}, {Card: creatures[1]}}
	g := mustHideAwayUnder(t, nil, "Spinerock Knoll", "Hill Giant", []engine.PlayerStart{{Life: 20}, {Life: 20}}, battlefield)
	mustAttackWith(t, g, creatures, []model.PlayerID{1, 1})
	mustPassTo(t, g, 6, model.StepPrecombatMain)
	mustPass(t, g, 1) // player 1's, the active player

	mustActivateHideaway(t, g, "Spinerock Knoll")

	if slices.Contains(names(g, g.Permanents(0)), "Hill Giant") {
		t.Error("Hill Giant on the battlefield, want it hidden: the damage was dealt last turn")
	}
}

// mustAttackWith has player 0's creatures of those names attack the players, one each, this turn, and passes until the postcombat main phase.
func mustAttackWith(t *testing.T, g *engine.Game, creatures []string, defenders []model.PlayerID) {
	t.Helper()

	attacks := make([]model.Attack, len(creatures))
	for i, name := range creatures {
		attacks[i] = model.Attack{Attacker: mustPermanentNamed(t, g, 0, name).ID, Defender: defenders[i]}
	}
	turn := g.Turn()
	mustPassTo(t, g, turn, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, attacks...)
	mustPassTo(t, g, turn, model.StepPostcombatMain)
}
