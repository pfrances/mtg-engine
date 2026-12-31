package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestChallengerTrollLimitsTheBlockersOfYourBigCreatures checks "Each creature you control with power 4 or greater can't be blocked by more than one creature"
// (509.1b): a creature with power 2 isn't covered, and Boggart Brute with a +1/+1 counter, whose menace needs two blockers, can't be blocked at all.
func TestChallengerTrollLimitsTheBlockersOfYourBigCreatures(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		attacker string
		counters model.Counters
		blockers int
		legal    bool
	}{
		{name: "one_blocker", attacker: "Colossal Dreadmaw", blockers: 1, legal: true},
		{name: "two_blockers", attacker: "Colossal Dreadmaw", blockers: 2, legal: false},
		{name: "two_blockers_on_a_small_creature", attacker: "Grizzly Bears", blockers: 2, legal: true},
		{name: "one_blocker_on_a_big_menace", attacker: "Boggart Brute", counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1), blockers: 1, legal: false},
		{name: "two_blockers_on_a_big_menace", attacker: "Boggart Brute", counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1), blockers: 2, legal: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			battlefield := append(permanentsNamed("Challenger Troll", tc.attacker), opponents("Grizzly Bears", "Grizzly Bears")...)
			battlefield[1].Counters = tc.counters
			g := mustGameAt(t, mainPhase(nil, battlefield...))
			attacker := g.Permanents(0)[1]
			mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			mustPassTo(t, g, g.Turn(), model.StepDeclareBlockers)
			var blocks []model.Block
			for _, id := range g.Permanents(1)[:tc.blockers] {
				blocks = append(blocks, model.Block{Blocker: id, Attacker: attacker})
			}

			err := g.DeclareBlockers(1, blocks)

			if (err == nil) != tc.legal {
				t.Errorf("DeclareBlockers(1, %+v) error = %v, want legal = %t", blocks, err, tc.legal)
			}
		})
	}
}

// TestChallengerTrollOffersNoBlockOfABigMenaceCreature checks "can't be blocked by more than one creature" on a creature that needs two blockers (509.1b, 702.111b):
// no legal declaration blocks it, so no block of it is offered.
func TestChallengerTrollOffersNoBlockOfABigMenaceCreature(t *testing.T) {
	t.Parallel()

	battlefield := append(permanentsNamed("Challenger Troll", "Boggart Brute"), opponents("Grizzly Bears", "Grizzly Bears")...)
	battlefield[1].Counters = model.CountersOf(model.CounterKindPlusOnePlusOne, 1)
	g := mustGameAt(t, mainPhase(nil, battlefield...))
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: g.Permanents(0)[1], Defender: 1})
	mustPassTo(t, g, g.Turn(), model.StepDeclareBlockers)

	if got := g.BlockOptions(1); len(got) != 0 {
		t.Errorf("BlockOptions(1) = %+v, want none", got)
	}
}

// TestChallengerTrollLeavesTheOpponentsCreaturesBlockableByMany checks "each creature you control": the opponent's Colossal Dreadmaw may be double blocked.
func TestChallengerTrollLeavesTheOpponentsCreaturesBlockableByMany(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, append(permanentsNamed("Challenger Troll", "Grizzly Bears"), opponents("Colossal Dreadmaw")...)...)
	s.Active = 1
	g := mustGameAt(t, s)
	attacker := g.Permanents(1)[0]
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: attacker, Defender: 0})
	mustPassTo(t, g, g.Turn(), model.StepDeclareBlockers)
	blocks := []model.Block{{Blocker: g.Permanents(0)[0], Attacker: attacker}, {Blocker: g.Permanents(0)[1], Attacker: attacker}}

	if err := g.DeclareBlockers(0, blocks); err != nil {
		t.Errorf("DeclareBlockers(0, %+v) returned unexpected error: %v", blocks, err)
	}
}
