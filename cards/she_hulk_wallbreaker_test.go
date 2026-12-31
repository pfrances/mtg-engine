package cards_test

import (
	"testing"

	"mtg-engine/model"
)

const sheHulk = "She-Hulk, Wallbreaker"

// TestSheHulkGivesTheOtherHeroesTrample checks "Trample" and "Other Heroes you control have trample.".
func TestSheHulkGivesTheOtherHeroesTrample(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Patriot, Shield Wielder"), sheHulk, "Patriot, Shield Wielder", "Grizzly Bears")...))

	wantStats(t, g, model.KeywordTrample,
		stats{0, sheHulk, 5, 5, true}, stats{0, "Patriot, Shield Wielder", 2, 2, true},
		stats{0, "Grizzly Bears", 2, 2, false}, stats{1, "Patriot, Shield Wielder", 2, 2, false})
}

// TestSheHulkCountersEachHeroOfYoursForItsBlockers checks "Whenever a Hero you control becomes blocked, put a +1/+1 counter on that Hero for each creature blocking
// it.".
func TestSheHulkCountersEachHeroOfYoursForItsBlockers(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Hill Giant", "Mother of Runes", "Llanowar Elves"), sheHulk, "Patriot, Shield Wielder", "Grizzly Bears")...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	hero := mustPermanentNamed(t, g, 0, "Patriot, Shield Wielder").ID
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	mustDeclareAttackers(t, g, model.Attack{Attacker: hero, Defender: 1}, model.Attack{Attacker: bears, Defender: 1})
	mustPassTo(t, g, 3, model.StepDeclareBlockers)
	mustDeclareBlockers(t, g,
		model.Block{Blocker: mustPermanentNamed(t, g, 1, "Hill Giant").ID, Attacker: hero},
		model.Block{Blocker: mustPermanentNamed(t, g, 1, "Mother of Runes").ID, Attacker: hero},
		model.Block{Blocker: mustPermanentNamed(t, g, 1, "Llanowar Elves").ID, Attacker: bears})
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Patriot, Shield Wielder").Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("counters on the Hero = %d, want 2", got)
	}
	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("counters on the Bears = %d, want 0", got)
	}
}

// TestSheHulkIgnoresAnOpponentsHeroBecomingBlocked checks "a Hero you control".
func TestSheHulkIgnoresAnOpponentsHeroBecomingBlocked(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(theirs("Patriot, Shield Wielder"), sheHulk, "Grizzly Bears")...)
	s.Active = 1
	g := mustGameAt(t, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	hero := mustPermanentNamed(t, g, 1, "Patriot, Shield Wielder").ID
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: hero, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, 3, model.StepDeclareBlockers)
	if err := g.DeclareBlockers(0, []model.Block{{Blocker: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, Attacker: hero}}); err != nil {
		t.Fatalf("DeclareBlockers(0) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 1, "Patriot, Shield Wielder").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("counters on the opponent's Hero = %d, want 0", got)
	}
}
