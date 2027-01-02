package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// paragonChooser is a chooser who chooses at Nykthos Paragon's "you may" as may says, in order, then yes, and keeps how many times they were asked.
type paragonChooser struct {
	engine.DefaultChooser

	may   []bool
	asked *int
}

func (p paragonChooser) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, ok bool) {
	if c.Purpose.Action != model.ActionPutCounters {
		return p.DefaultChooser.Choose(v, c)
	}
	n := *p.asked
	*p.asked++
	if n < len(p.may) && !p.may[n] {
		return []int{}, true
	}
	return slices.Clone([]int{0}), true
}

// TestNykthosParagonPutsTheCountersOnceEachTurn checks "Whenever you gain life, you may put that many +1/+1 counters on each creature you control. Do this only
// once each turn.": once done, the ability doesn't trigger again that turn (603.2h), and does the next turn.
func TestNykthosParagonPutsTheCountersOnceEachTurn(t *testing.T) {
	t.Parallel()

	asked := 0
	g := mustGameChoosingAt(t, paragonChooser{asked: &asked}, mainPhase([]string{"Grizzly Bears", "Grizzly Bears", "Grizzly Bears"},
		slices.Concat(with(forests(6), "Nykthos Paragon", "Dazzling Angel"), opponents("Hill Giant"))...))

	mustCastAndResolve(t, g, "Grizzly Bears")
	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := powerToughness(t, g, "Dazzling Angel"); got != [2]int{3, 4} || asked != 1 {
		t.Fatalf("Dazzling Angel = %v after being asked %d times, want 3/4, asked once", got, asked)
	}
	if got := mustPermanentNamed(t, g, 1, "Hill Giant"); got.Counters.Of(model.CounterKindPlusOnePlusOne) != 0 {
		t.Errorf("the opponent's Hill Giant has counters %v, want none: each creature you control", got.Counters)
	}
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := powerToughness(t, g, "Dazzling Angel"); got != [2]int{4, 5} || asked != 2 {
		t.Errorf("Dazzling Angel = %v after being asked %d times, want 4/5 and asked again the next turn", got, asked)
	}
}

// TestNykthosParagonAsksAgainAfterDecliningIt checks "Do this only once each turn": declining isn't taking the action.
func TestNykthosParagonAsksAgainAfterDecliningIt(t *testing.T) {
	t.Parallel()

	asked := 0
	g := mustGameChoosingAt(t, paragonChooser{may: []bool{false}, asked: &asked}, mainPhase([]string{"Grizzly Bears", "Grizzly Bears"},
		with(forests(4), "Nykthos Paragon", "Dazzling Angel")...))

	mustCastAndResolve(t, g, "Grizzly Bears")
	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := powerToughness(t, g, "Dazzling Angel"); got != [2]int{3, 4} || asked != 2 {
		t.Errorf("Dazzling Angel = %v after being asked %d times, want 3/4, asked twice", got, asked)
	}
}

// TestNykthosParagonOffersNothingToASecondAbilityAlreadyOnTheStack checks two lifelink sources' gains at once (702.15e): both abilities are on the stack before
// either resolves, and the second offers nothing once the first has put the counters.
func TestNykthosParagonOffersNothingToASecondAbilityAlreadyOnTheStack(t *testing.T) {
	t.Parallel()

	asked := 0
	g := mustGameChoosingAt(t, paragonChooser{asked: &asked}, mainPhase(nil, permanentsNamed("Nykthos Paragon", "Vampire Nighthawk", "Vampire Nighthawk")...))
	attackers := g.Permanents(0)[1:]

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attackers[0], Defender: 1}, model.Attack{Attacker: attackers[1], Defender: 1})
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got := powerToughness(t, g, "Nykthos Paragon"); got != [2]int{6, 8} || asked != 1 {
		t.Errorf("Nykthos Paragon = %v after being asked %d times, want 6/8, asked once", got, asked)
	}
}

// TestNykthosParagonAsksANewController checks "Do this only once each turn": only its source's controller's action stops it from triggering (603.2h), and a new
// controller has not taken it.
func TestNykthosParagonAsksANewController(t *testing.T) {
	t.Parallel()

	start := mainPhase([]string{"Act of Treason", "Radiant Fountain"}, permanentsNamed("Mountain", "Mountain", "Mountain")...)
	start.Battlefield = append(start.Battlefield, opponents("Nykthos Paragon", "Plains", "Island")...)
	start.Players[1].Hand = []string{"Faithful Mending"}
	start.Players[1].Library = engine.NewLibrary("Forest", "Forest", "Forest", "Forest", "Forest")
	asked := 0
	g := mustGameChoosingAt(t, paragonChooser{asked: &asked}, start)
	mustPass(t, g, 0)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Faithful Mending) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	paragon := mustPermanentNamed(t, g, 1, "Nykthos Paragon").ID

	mustCast(t, g, "Act of Treason", model.TargetObject(paragon))
	mustResolveStack(t, g)
	mustPlayLandAndResolve(t, g)

	if got := mustObject(t, g, paragon).Power; got != 8 || asked != 2 {
		t.Errorf("Nykthos Paragon's power = %d after being asked %d times, want 8, each controller once", got, asked)
	}
}

// TestNykthosParagonStillRemembersTheActionOnceItHasLeft checks "Do this only once each turn" with two abilities on the stack and Nykthos Paragon destroyed: the
// second still offers nothing.
func TestNykthosParagonStillRemembersTheActionOnceItHasLeft(t *testing.T) {
	t.Parallel()

	asked := 0
	g := mustGameChoosingAt(t, paragonChooser{asked: &asked}, mainPhase([]string{"Destroy Evil"},
		permanentsNamed("Nykthos Paragon", "Vampire Nighthawk", "Vampire Nighthawk", "Plains", "Plains")...))
	paragon := mustPermanentNamed(t, g, 0, "Nykthos Paragon").ID
	attackers := g.Permanents(0)[1:3]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attackers[0], Defender: 1}, model.Attack{Attacker: attackers[1], Defender: 1})
	for range 10 {
		if len(g.Stack()) == 2 {
			break
		}
		mustPass(t, g, g.WaitsOn().Player)
	}

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{model.TargetObject(paragon)}}}); err != nil {
		t.Fatalf("CastSpell(0, Destroy Evil) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if len(g.Graveyard(0)) != 2 || asked != 1 || mustObject(t, g, attackers[0]).Power != 4 {
		t.Errorf("asked %d times, Vampire Nighthawk's power %d, graveyard of %d, want once, 4, and Paragon and Destroy Evil", asked, mustObject(t, g, attackers[0]).Power, len(g.Graveyard(0)))
	}
}
