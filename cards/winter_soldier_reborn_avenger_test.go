package cards_test

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWinterSoldierReturnsACreatureCardAndCountsAHero checks "Whenever Winter Soldier attacks, return target creature card with mana value less than or equal
// to Winter Soldier's power from your graveyard to the battlefield. If a Hero enters this way, it enters with an additional +1/+1 counter on it.".
func TestWinterSoldierReturnsACreatureCardAndCountsAHero(t *testing.T) {
	t.Parallel()

	const winterSoldier, wolfsbane, hercules = "Winter Soldier, Reborn Avenger", "Wolfsbane, Highland Hero", "Hercules, Olympian Hero"
	for _, c := range []struct {
		name            string
		counters        int // on Winter Soldier, a 3/5
		yours, opponent []string
		want            []string // your permanents afterwards, each with its +1/+1 counters
	}{
		{name: "hero", yours: []string{wolfsbane}, want: []string{winterSoldier + " 0", wolfsbane + " 1"}},
		{name: "no_hero", yours: []string{"Grizzly Bears"}, want: []string{winterSoldier + " 0", "Grizzly Bears 0"}},
		{name: "mana_value_above_his_power", yours: []string{hercules}, want: []string{winterSoldier + " 0"}},
		{name: "mana_value_up_to_his_power", counters: 2, yours: []string{hercules}, want: []string{winterSoldier + " 2", hercules + " 1"}},
		{name: "noncreature_card", yours: []string{"Sol Ring"}, want: []string{winterSoldier + " 0"}},
		{name: "opponents_graveyard", opponent: []string{wolfsbane}, want: []string{winterSoldier + " 0"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Graveyard: c.yours}, {Life: 20, Graveyard: c.opponent}},
				Battlefield: []engine.Permanent{{Card: winterSoldier, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, c.counters)}},
			})
			passRound(g) // precombat main
			passRound(g) // beginning of combat

			mustDeclareAttackers(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, 0, winterSoldier).ID, Defender: 1})
			mustResolveStack(t, g)

			var got []string
			for _, id := range g.Permanents(0) {
				got = append(got, fmt.Sprintf("%s %d", nameOf(g, id), mustPermanent(t, g, id).Counters.Of(model.CounterKindPlusOnePlusOne)))
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("Permanents(0) with their +1/+1 counters = %q, want %q", got, c.want)
			}
		})
	}
}
