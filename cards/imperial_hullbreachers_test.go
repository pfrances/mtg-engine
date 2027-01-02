package cards_test

import (
	"strconv"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// hullbreachersStart is player 0's main phase, with Imperial Hullbreachers in hand, 7 Plains and Llanowar Elves, facing an opponent with a Plains and Swords to Plowshares.
func hullbreachersStart() engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Imperial Hullbreachers"}}, {Life: 20, Hand: []string{"Swords to Plowshares"}}},
		Battlefield: []engine.Permanent{{Card: "Llanowar Elves"}, {Card: "Plains", Owner: 1, EnteredUnder: 1}},
	}
	for range 7 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains"})
	}
	return s
}

// hullbreachers returns the permanents of player 0 named Imperial Hullbreachers.
func hullbreachers(g *engine.Game) (ids []model.ObjectID) {
	for _, id := range g.Permanents(0) {
		if nameOf(g, id) == "Imperial Hullbreachers" {
			ids = append(ids, id)
		}
	}
	return ids
}

func TestImperialHullbreachers_Squad(t *testing.T) {
	t.Parallel()

	for _, times := range []int{0, 1, 2} {
		t.Run(strconv.Itoa(times), func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, hullbreachersStart())
			card := mustInHand(t, g, "Imperial Hullbreachers")
			if err := g.CastSpell(0, card, engine.CastChoices{Times: []int{times}}); err != nil {
				t.Fatalf("CastSpell(Imperial Hullbreachers, %d times) returned unexpected error: %v", times, err)
			}
			if got := tappedPermanents(g); got != 3+2*times {
				t.Errorf("casting it with squad paid %d times tapped %d Plains, want %d", times, got, 3+2*times)
			}
			mustResolveStack(t, g)

			// The tokens have no squad cost paid (707.2), so they create none of their own.
			got := hullbreachers(g)
			if len(got) != 1+times {
				t.Fatalf("with squad paid %d times there are %d Imperial Hullbreachers, want %d", times, len(got), 1+times)
			}
			for _, id := range got[1:] {
				token, ok := g.Object(id)
				if !ok || !token.Token || !token.Keywords.Has(model.KeywordFlying) {
					t.Errorf("Object(%v) = %+v, want a token with flying", id, token)
				}
			}
		})
	}
}

// TestImperialHullbreachers_SquadWithoutSource checks that the tokens are copies of the creature as it last existed if it left before its trigger resolved (608.2h).
func TestImperialHullbreachers_SquadWithoutSource(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, hullbreachersStart())
	card := mustInHand(t, g, "Imperial Hullbreachers")
	if err := g.CastSpell(0, card, engine.CastChoices{Times: []int{2}}); err != nil {
		t.Fatalf("CastSpell(Imperial Hullbreachers, 2 times) returned unexpected error: %v", err)
	}
	passRound(t, g) // resolves the creature spell, leaving its trigger on the stack
	source := hullbreachers(g)[0]
	mustPass(t, g, 0)
	swords := g.Hand(1)[0]
	if err := g.CastSpell(1, swords, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(source)}}}); err != nil {
		t.Fatalf("CastSpell(Swords to Plowshares) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := len(hullbreachers(g)); got != 2 {
		t.Errorf("there are %d Imperial Hullbreachers, want the 2 tokens", got)
	}
}

func TestImperialHullbreachers_BattleCry(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Imperial Hullbreachers"}, {Card: "Llanowar Elves"}, {Card: "Merfolk of the Pearl Trident"}},
	})
	source, elves, merfolk := g.Permanents(0)[0], g.Permanents(0)[1], g.Permanents(0)[2]
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: source, Defender: 1}, {Attacker: elves, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	for _, tc := range []struct {
		id               model.ObjectID
		power, toughness int
	}{
		{source, 2, 2},  // each other attacking creature
		{elves, 2, 1},   // +1/+0
		{merfolk, 1, 1}, // isn't attacking
	} {
		o, ok := g.Object(tc.id)
		if !ok || o.Power != tc.power || o.Toughness != tc.toughness {
			t.Errorf("%s is %d/%d, want %d/%d", o.Name, o.Power, o.Toughness, tc.power, tc.toughness)
		}
	}
}
