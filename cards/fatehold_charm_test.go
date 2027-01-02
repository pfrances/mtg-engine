package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestFateholdCharmEmpowersOneJaceToken checks "Draw a card. Empower Jace 2." twice: the second puts its counters on the token of the first (701.71a), whose
// "[−3]: Draw a card." they then pay for.
func TestFateholdCharmEmpowersOneJaceToken(t *testing.T) {
	t.Parallel()

	battlefield := append(lands("Plains", 2), lands("Island", 2)...)
	g := mustGameChoosingAt(t, onTheNewest{}, mainPhase([]string{"Fatehold Charm", "Fatehold Charm"}, battlefield...))

	mustCastCharm(t, g, 0)
	mustCastCharm(t, g, 0)

	if got := countNamed(g, 0, "Jace Token"); got != 1 {
		t.Fatalf("player 0 controls %q, want one Jace token", names(g, g.Permanents(0)))
	}
	jace := mustPermanentNamed(t, g, 0, "Jace Token")
	if got := jace.Counters.Of(model.CounterKindLoyalty); got != 4 || len(g.Hand(0)) != 2 {
		t.Fatalf("the Jace token has %d loyalty and player 0 %d cards, want 4 and 2", got, len(g.Hand(0)))
	}

	mustActivateAndResolve(t, g, "Jace Token", 1)

	if got := mustPermanent(t, g, jace.ID).Counters.Of(model.CounterKindLoyalty); got != 1 || len(g.Hand(0)) != 3 {
		t.Errorf("after −3 the Jace token has %d loyalty and player 0 %d cards, want 1 and 3", got, len(g.Hand(0)))
	}
}

// TestFateholdCharmReturnsASpellOrACreature checks "Return target spell or creature to its owner's hand.".
func TestFateholdCharmReturnsASpellOrACreature(t *testing.T) {
	t.Parallel()

	battlefield := append(lands("Plains", 4), lands("Island", 4)...)
	battlefield = append(battlefield, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, mainPhase([]string{"Fatehold Charm", "Fatehold Charm", "Grizzly Bears"}, append(battlefield, lands("Forest", 2)...)...))

	mustCastCharm(t, g, 1, model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID))

	if got := names(g, g.Hand(1)); len(got) != 1 || got[0] != "Hill Giant" {
		t.Errorf("Hand(1) = %q, want the Hill Giant", got)
	}

	mustCast(t, g, "Grizzly Bears")
	mustCastCharm(t, g, 1, model.TargetObject(g.Stack()[0]))

	if got := countNamed(g, 0, "Grizzly Bears"); got != 0 {
		t.Errorf("player 0 controls Grizzly Bears, want the spell returned")
	}
	mustInHand(t, g, "Grizzly Bears")
}

// TestFateholdCharmPumpsYourCreatures checks "Creatures you control get +1/+2 until end of turn.".
func TestFateholdCharmPumpsYourCreatures(t *testing.T) {
	t.Parallel()

	battlefield := append(lands("Plains", 1), lands("Island", 1)...)
	battlefield = append(battlefield, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, mainPhase([]string{"Fatehold Charm"}, battlefield...))

	mustCastCharm(t, g, 2)

	bears, giant := mustPermanentNamed(t, g, 0, "Grizzly Bears"), mustPermanentNamed(t, g, 1, "Hill Giant")
	if bears.Power != 3 || bears.Toughness != 4 || giant.Power != 3 || giant.Toughness != 3 {
		t.Errorf("Grizzly Bears, Hill Giant = %d/%d, %d/%d, want 3/4 and 3/3", bears.Power, bears.Toughness, giant.Power, giant.Toughness)
	}
}

// TestFateholdCharmEmpowersBesideAnOpponentsJaceToken checks "a Jace planeswalker token you control": the opponent's, of their own Charm, gets no counter.
func TestFateholdCharmEmpowersBesideAnOpponentsJaceToken(t *testing.T) {
	t.Parallel()

	battlefield := append(lands("Plains", 1), lands("Island", 1)...)
	battlefield = append(battlefield, engine.Permanent{Card: "Plains", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Island", Owner: 1, EnteredUnder: 1})
	s := mainPhase([]string{"Fatehold Charm"}, battlefield...)
	s.Active = 1
	s.Players[1].Hand = []string{"Fatehold Charm"}
	g := mustGameAt(t, s)
	if err := g.CastSpell(1, g.Hand(1)[0], charmChoices(0)); err != nil {
		t.Fatalf("CastSpell(1, Fatehold Charm) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPass(t, g, 1)

	mustCastCharm(t, g, 0)

	if got := countNamed(g, 0, "Jace Token"); got != 1 {
		t.Fatalf("player 0 controls %q, want a Jace token of their own", names(g, g.Permanents(0)))
	}
	if got := mustPermanentNamed(t, g, 1, "Jace Token").Counters.Of(model.CounterKindLoyalty); got != 2 {
		t.Errorf("the opponent's Jace token has %d loyalty, want 2", got)
	}
}

// TestFateholdCharmJaceTokenSurveils checks "[−1]: Surveil 1": the card goes to the graveyard, which scrying wouldn't have it do.
func TestFateholdCharmJaceTokenSurveils(t *testing.T) {
	t.Parallel()

	battlefield := append(lands("Plains", 1), lands("Island", 1)...)
	g := mustGameChoosingAt(t, surveilingAway{}, mainPhase([]string{"Fatehold Charm"}, battlefield...))
	mustCastCharm(t, g, 0)
	library := len(g.Library(0))

	mustActivateAndResolve(t, g, "Jace Token", 0)

	if len(g.Library(0)) != library-1 || len(g.Graveyard(0)) != 2 {
		t.Errorf("len(Library(0)), Graveyard(0) = %d, %q, want %d and the card surveilled with the Charm", len(g.Library(0)), names(g, g.Graveyard(0)), library-1)
	}
}

// TestFateholdCharmReturnsNoNoncreaturePermanent checks "target spell or creature".
func TestFateholdCharmReturnsNoNoncreaturePermanent(t *testing.T) {
	t.Parallel()

	battlefield := append(lands("Plains", 1), lands("Island", 1)...)
	g := mustGameAt(t, mainPhase([]string{"Fatehold Charm"}, battlefield...))
	plains := mustPermanentNamed(t, g, 0, "Plains").ID

	err := g.CastSpell(0, mustInHand(t, g, "Fatehold Charm"), charmChoices(1, model.TargetObject(plains)))

	if err == nil {
		t.Errorf("CastSpell(0, Fatehold Charm) targeting a Plains returned no error, want it refused")
	}
}

// charmChoices are the choices of a Fatehold Charm cast in the mode, with the targets.
func charmChoices(mode int, targets ...model.Target) engine.CastChoices {
	var cast engine.CastChoices
	cast.Modes = []int{mode}
	if len(targets) > 0 {
		cast.Targets = [][]model.Target{targets}
	}
	return cast
}

// surveilingAway is a Chooser that puts every card it surveils into the graveyard, and chooses as [engine.DefaultChooser] does otherwise.
type surveilingAway struct{}

func (surveilingAway) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionSurveil {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	chosen := make([]int, len(c.Options))
	for i := range chosen {
		chosen[i] = i
	}
	return chosen, true
}

// mustCastCharm has player 0 cast Fatehold Charm in the mode, with the targets, and everyone pass until the stack is empty.
func mustCastCharm(t *testing.T, g *engine.Game, mode int, targets ...model.Target) {
	t.Helper()

	if err := g.CastSpell(0, mustInHand(t, g, "Fatehold Charm"), charmChoices(mode, targets...)); err != nil {
		t.Fatalf("CastSpell(0, Fatehold Charm, mode %d) returned unexpected error: %v", mode, err)
	}
	mustResolveStack(t, g)
}

// onTheNewest is a Chooser that puts counters on the last of the permanents offered, the newest one, and chooses as [engine.DefaultChooser] does otherwise.
type onTheNewest struct{}

func (onTheNewest) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionPutCounters {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return []int{len(c.Options) - 1}, true
}
