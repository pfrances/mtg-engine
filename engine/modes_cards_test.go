package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHeartlessAct checks Heartless Act, 700.2a, 601.2c: the creature it destroys has no counters on it, which is a mode that can't be chosen if there is none such;
// it removes the counters its caster chooses, at most three.
func TestHeartlessAct(t *testing.T) {
	t.Parallel()

	var options []engine.Option
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		options = c.Options
		return []int{0, 3, 4}
	}})
	bears := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	engine.PutCounters(g, bears, engine.CounterKindPlusOnePlusOne, 5)
	card, target := engine.PutInHand(g, 0, "Heartless Act")[0], oneEach(engine.TargetObject(bears))
	mana := []engine.Color{engine.ColorBlack, engine.ColorBlack}

	if modes := g.CastOptions(0, card, engine.CastChoices{}).Modes; len(modes) != 1 || modes[0].Mode != 1 || !slices.Equal(modes[0].Targets[0].Candidates, target[0]) {
		t.Errorf("modes that can be chosen = %+v, want the second one, the creature as its target", modes)
	}
	for _, c := range mana {
		engine.AddMana(g, 0, c)
	}
	if err := g.CastSpell(0, card, engine.CastChoices{Modes: []int{0}, Targets: target}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(destroying the creature with counters) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
	mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{1}, Targets: target})
	passAll(g)

	if got := g.Counters(bears, engine.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("+1/+1 counters = %d, want 2", got)
	}
	if len(options) != 5 {
		t.Errorf("options = %+v, want each of the 5 counters", options)
	}
}

// TestBrokersConfluence checks Brokers Confluence, 700.2d, 701.6a: three modes, the same one several times; an ability countered leaves the stack without having its effect,
// and the mode whose target is illegal does nothing while the others do (608.2b).
func TestBrokersConfluence(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rotpriest := engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.GivePoisonCounters(g, 3, 1)
	mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: oneEach(engine.TargetObject(rotpriest), engine.TargetObject(bears))}, engine.ColorGreen, engine.ColorGreen)
	stack := g.Stack()
	if len(stack) != 3 {
		t.Fatalf("Stack() = %q, want Infectious Bite and two abilities", names(g, stack))
	}
	mana := []engine.Color{engine.ColorGreen, engine.ColorWhite, engine.ColorBlue, engine.ColorBlue, engine.ColorBlue}
	options := g.CastOptions(0, engine.PutInHand(g, 0, "Brokers Confluence")[0], engine.CastChoices{})
	if got, want := options.Modes[2].Targets[0].Candidates, []engine.Target{engine.TargetObject(stack[1]), engine.TargetObject(stack[2])}; !slices.Equal(got, want) {
		t.Errorf("abilities that can be countered = %v, want %v", got, want)
	}
	options = g.CastOptions(0, engine.PutInHand(g, 0, "Counterspell")[0], engine.CastChoices{})
	if got, want := options.Modes[0].Targets[0].Candidates, []engine.Target{engine.TargetObject(stack[0])}; !slices.Equal(got, want) {
		t.Errorf("spells that can be countered = %v, want %v", got, want)
	}
	mustCastWith(t, g, 0, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 2, 2}, Targets: oneEach(engine.TargetObject(stack[1]), engine.TargetObject(stack[2]))}, mana...)
	confluence := g.Stack()[3]
	mustCastWith(t, g, 0, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, 2}, Targets: oneEach(engine.TargetObject(stack[2]))}, mana...)
	passAll(g)
	if got, want := g.Stack(), []engine.ObjectID{stack[0], stack[1], confluence}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %v, want %v: the ability is countered", got, want)
	}
	passAll(g) // one of its targets is gone

	if got, want := g.Stack(), stack[:1]; !slices.Equal(got, want) {
		t.Errorf("Stack() = %v, want %v", got, want)
	}
	if got := g.PoisonCounters(3); got != 4 {
		t.Errorf("PoisonCounters(3) = %d, want 4: proliferated three times", got)
	}
	if got := g.PoisonCounters(1); got != 0 {
		t.Errorf("PoisonCounters(1) = %d, want 0: the abilities were countered", got)
	}
}

// TestGrenzoHavocRaiser checks Grenzo, Havoc Raiser, 603.3c-d, 603.2c, 701.15a: each time it triggers, its controller chooses a mode, with a creature the player damaged controls as a target,
// and what chooses can tell each time from the others by what caused it.
func TestGrenzoHavocRaiser(t *testing.T) {
	t.Parallel()

	damaged := map[engine.PlayerID]bool{}
	candidates := map[engine.PlayerID][]engine.Option{}
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(g *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionOrderTriggers {
			return nil
		}
		to, _ := g.Causes(c.Object)[0].(model.DamageDealt)
		p, _ := to.To.Player()
		damaged[p] = true
		if c.Purpose.Action == model.ActionTarget {
			if want := "Goad target creature that player controls."; c.Text != want {
				t.Errorf("text of the mode whose target is chosen = %q, want %q", c.Text, want)
			}
			candidates[p] = c.Options
		}
		return nil
	}})
	grenzo, bears := engine.PutOntoBattlefield(g, 0, "Grenzo, Havoc Raiser"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	first, second := engine.PutOntoBattlefield(g, 1, "Hill Giant"), engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustAttackUnblocked(t, g, engine.Attack{Attacker: grenzo, Defender: 1}, engine.Attack{Attacker: bears, Defender: 2})
	engine.PutOnTopOfLibrary(g, 2, "Sol Ring")
	library := g.LibrarySize(2)
	mustDealCombatDamage(t, g)

	if len(damaged) != 1 || !damaged[1] {
		t.Errorf("players damaged by what caused the choices = %v, want player 1: player 2 controls no creature to goad", damaged)
	}
	if want := []engine.Option{{Kind: engine.OptionKindObject, Object: first}, {Kind: engine.OptionKindObject, Object: second}}; !slices.Equal(candidates[1], want) {
		t.Errorf("targets offered = %v, want %v", candidates[1], want)
	}
	passAll(g)
	passAll(g)
	if !g.IsGoaded(first) || g.IsGoaded(second) {
		t.Errorf("IsGoaded() = %t, %t, want true, false", g.IsGoaded(first), g.IsGoaded(second))
	}
	if got := library - g.LibrarySize(2); got != 1 || !slices.Equal(names(g, g.Exile()), []string{"Sol Ring"}) {
		t.Errorf("cards exiled from player 2's library = %d, in exile %q, want 1, the top one, Sol Ring", got, names(g, g.Exile()))
	}
	mustPassUntil(t, g, 5, engine.StepUpkeep)
	if g.IsGoaded(first) {
		t.Error("IsGoaded() on player 0's next turn = true, want false")
	}
}

// TestRule701_15a_AGoadOfAPlayerWhoLeftEndsWhenTheirTurnWouldHaveBegun checks 701.15a, 800.4k, 800.4m: in a game of three players, player 0's Grenzo, Havoc Raiser goads player 1's Hill Giant on turn 1.
// Player 0 leaves the game on turn 2. A goad lasts until the next turn of the player who goaded, which doesn't begin once they have left (800.4k), so, as 800.4m says of the durations that
// name that turn, by analogy, it lasts until that turn would have begun: the Giant is still goaded on turn 3, which is player 2's, and no longer on turn 4, which is player 1's.
func TestRule701_15a_AGoadOfAPlayerWhoLeftEndsWhenTheirTurnWouldHaveBegun(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	grenzo := engine.PutOntoBattlefield(g, 0, "Grenzo, Havoc Raiser")
	attackWithGrenzo(t, g, grenzo, 1)
	if !g.IsGoaded(giant) {
		t.Fatalf("IsGoaded(Hill Giant) = false after Grenzo's trigger resolved, want true")
	}
	mustPassUntil(t, g, 2, engine.StepUpkeep)

	engine.SetLife(g, 0, 0)
	g.PassPriority() // player 0 loses and leaves

	if !g.HasLost(0) {
		t.Fatal("HasLost(0) = false, want true")
	}
	mustPassUntil(t, g, 3, engine.StepUpkeep)
	if !g.IsGoaded(giant) {
		t.Errorf("IsGoaded(Hill Giant) on turn 3 = false, want true: the turn of player 0, who goaded it, hasn't been where it would have begun")
	}
	mustPassUntil(t, g, 4, engine.StepUpkeep)
	if g.IsGoaded(giant) {
		t.Errorf("IsGoaded(Hill Giant) on turn 4 = true, want false: player 0's turn would have begun")
	}
}

// TestRule701_15d_AGoadAgainByTheSamePlayerAddsNoEntry checks 701.15d, #123: a creature goaded by the same player again isn't goaded again, no effect. Grenzo, Havoc Raiser and a Grizzly Bears of player 0
// both deal combat damage to player 1, so Grenzo triggers twice (603.2c) and both triggers goad the same Hill Giant. The game stores one entry: a second one would end together with the first,
// so no answer of the game tells it from the first, and the store is the only vantage point on the claim.
func TestRule701_15d_AGoadAgainByTheSamePlayerAddsNoEntry(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	grenzo, bears := engine.PutOntoBattlefield(g, 0, "Grenzo, Havoc Raiser"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	mustAttackUnblocked(t, g, engine.Attack{Attacker: grenzo, Defender: 1}, engine.Attack{Attacker: bears, Defender: 1})
	mustDealCombatDamage(t, g)
	resolveStack(t, g)

	if got, want := engine.Goads(g, giant), []engine.PlayerID{0}; !slices.Equal(got, want) {
		t.Errorf("players who goaded the Hill Giant, one for each entry = %v, want %v", got, want)
	}
}

// TestADesignationWhoseHolderCeasedToExistIsDropped checks 400.7, #123: a goaded creature that changes zones is a new object, which isn't goaded, and the game keeps no designation of the one
// that ceased to exist. The store is the only vantage point on that claim: the old object is never asked about again. Player 0's Grenzo, Havoc Raiser goads player 1's Hill Giant, which returns
// to its owner's hand.
func TestADesignationWhoseHolderCeasedToExistIsDropped(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	attackWithGrenzo(t, g, engine.PutOntoBattlefield(g, 0, "Grenzo, Havoc Raiser"), 1)
	if got := engine.Goads(g, giant); !slices.Equal(got, []engine.PlayerID{0}) {
		t.Fatalf("players who goaded the Hill Giant = %v, want [0]", got)
	}

	engine.ReturnToHand(g, giant)

	if got := engine.Goads(g, giant); len(got) != 0 {
		t.Errorf("players who goaded the Hill Giant that left the battlefield = %v, want none: it has ceased to exist", got)
	}
}

// TestHullbreakerHorror checks Hullbreaker Horror, 702.8a, 113.6g, 603.3c: it has flash, can't be countered, and whenever its controller casts a spell
// returns a spell they don't control or a nonland permanent, or neither.
func TestHullbreakerHorror(t *testing.T) {
	t.Parallel()

	var pick [][]int
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(*engine.Game, engine.Choice) []int {
		chosen := pick[0]
		pick = pick[1:]
		return chosen
	}})
	mustCastWithFloatingMana(t, g, 0, "Grizzly Bears", engine.ColorGreen, engine.ColorGreen)
	g.PassPriority()
	mustCastWithFloatingMana(t, g, 1, "Hullbreaker Horror", slices.Repeat([]engine.Color{engine.ColorBlue}, 7)...) // flash
	horror := g.Stack()[1]
	mustCastWith(t, g, 1, "Counterspell", engine.CastChoices{Targets: oneEach(engine.TargetObject(horror))}, engine.ColorBlue, engine.ColorBlue)
	mustCastWith(t, g, 1, "Reject Imperfection", engine.CastChoices{Targets: oneEach(engine.TargetObject(horror))}, engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
	passAll(g)
	passAll(g)
	passAll(g)
	if got := permanentNames(g, 1); !slices.Equal(got, []string{"Hullbreaker Horror"}) {
		t.Fatalf("Permanents(1) = %q, want the Horror, which can't be countered", got)
	}

	g.PassPriority()
	pick = [][]int{{}}
	mustCastWithFloatingMana(t, g, 1, "Steady Progress", engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
	if got := len(g.Stack()); got != 2 {
		t.Errorf("len(Stack()) = %d, want 2: no mode chosen", got)
	}
	pick = [][]int{{0}} // the spell player 0 controls, the only one
	mustCastWithFloatingMana(t, g, 1, "Steady Progress", engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
	passAll(g)

	if got := names(g, g.Stack()); !slices.Equal(got, []string{"Steady Progress", "Steady Progress"}) {
		t.Errorf("Stack() = %q, want the Bears returned", got)
	}
	if got := names(g, g.Hand(0)); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Hand(0) = %q, want it to hold Grizzly Bears", got)
	}
}

// TestDiabolicEdict checks Diabolic Edict, 701.21a: the player targeted chooses the creature they sacrifice.
func TestDiabolicEdict(t *testing.T) {
	t.Parallel()

	var chooser engine.PlayerID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		chooser = c.Player
		return []int{1}
	}})
	engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 2, "Hill Giant")
	engine.PutOntoBattlefield(g, 2, "Sol Ring")
	mustCastWith(t, g, 0, "Diabolic Edict", engine.CastChoices{Targets: oneEach(engine.TargetPlayer(2))}, engine.ColorBlack, engine.ColorBlack)

	passAll(g)

	if got, want := permanentNames(g, 2), []string{"Grizzly Bears", "Sol Ring"}; !slices.Equal(got, want) || chooser != 2 {
		t.Errorf("Permanents(2) = %q, chosen by player %d, want %q, player 2", got, chooser, want)
	}
}

// TestRejectImperfection checks Reject Imperfection, 202.3e, 608.2h: it proliferates if the mana value of the spell it countered was 3 or less, X included.
func TestRejectImperfection(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ x, poison int }{"3": {3, 2}, "4": {4, 1}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewMainPhaseWith(t, nil, model.Instant(model.CopiableValues{Name: "Blaze", ManaCost: model.ManaCost{X: 1},
				Abilities: []model.Ability{
					model.SpellAbility{Effect: model.Do(func(model.Ctx) {})},
				},
			}))
			engine.GivePoisonCounters(g, 1, 1)
			mustCastWith(t, g, 0, "Blaze", engine.CastChoices{X: test.x}, slices.Repeat([]engine.Color{engine.ColorRed}, test.x)...)
			mustCastWith(t, g, 0, "Reject Imperfection", engine.CastChoices{Targets: oneEach(engine.TargetObject(g.Stack()[0]))}, engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)

			passAll(g)

			if got := g.PoisonCounters(1); got != test.poison || len(g.Stack()) != 0 {
				t.Errorf("PoisonCounters(1) = %d, len(Stack()) = %d, want %d, 0", got, len(g.Stack()), test.poison)
			}
		})
	}
}

// TestSinkIntoStupor checks Sink into Stupor, 115.1: its one target is a spell or a nonland permanent, either one an opponent controls.
func TestSinkIntoStupor(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Island")
	theirs := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mySpell := mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, engine.ColorGreen, engine.ColorGreen)
	g.PassPriority()
	theirSpell := mustCastWith(t, g, 1, "Steady Progress", engine.CastChoices{}, engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
	for range 3 {
		g.PassPriority()
	}

	options := g.CastOptions(0, engine.PutInHand(g, 0, "Sink into Stupor")[0], engine.CastChoices{})
	want := []engine.Target{engine.TargetObject(theirs), engine.TargetObject(theirSpell)}
	if got := options.Modes[0].Targets[0].Candidates; !slices.Equal(got, want) {
		t.Errorf("candidates = %v, want %v, without %v", got, want, []engine.ObjectID{mine, mySpell})
	}
	for _, id := range []engine.ObjectID{theirs, theirSpell} {
		mustCastWith(t, g, 0, "Sink into Stupor", engine.CastChoices{Targets: oneEach(engine.TargetObject(id))}, engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
		passAll(g)
	}
	if got := names(g, g.Hand(1)); !slices.Contains(got, "Hill Giant") || !slices.Contains(got, "Steady Progress") {
		t.Errorf("Hand(1) = %q, want it to hold Hill Giant and Steady Progress", got)
	}
}

// TestReactorRaid checks 608.2d, 118.12: Reactor Raid's controller may sacrifice one artifact or creature they control, and draws two cards if they do;
// one who controls neither isn't asked, and draws none.
func TestReactorRaid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		controls   []string
		declines   bool
		wantAsked  bool
		wantDrawn  int
		wantRemain []string
	}{
		{name: "creature_sacrificed", controls: []string{"Grizzly Bears"}, wantAsked: true, wantDrawn: 2},
		{name: "artifact_sacrificed", controls: []string{"Sol Ring"}, wantAsked: true, wantDrawn: 2},
		{name: "one_of_two_sacrificed", controls: []string{"Grizzly Bears", "Sol Ring"}, wantAsked: true, wantDrawn: 2, wantRemain: []string{"Sol Ring"}},
		{name: "declined", controls: []string{"Grizzly Bears"}, declines: true, wantAsked: true, wantRemain: []string{"Grizzly Bears"}},
		{name: "nothing_to_sacrifice", controls: []string{"Glorious Anthem"}, wantRemain: []string{"Glorious Anthem"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			asked := false
			g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
				if len(c.Options) != 1 || c.Options[0].Kind != engine.OptionKindDo {
					return nil
				}
				asked = true
				if tc.declines {
					return []int{}
				}
				return []int{0}
			}})
			for _, name := range tc.controls {
				engine.PutOntoBattlefield(g, 0, name)
			}
			engine.PutOntoBattlefield(g, 1, "Hill Giant") // which player 0 can't sacrifice
			library := g.LibrarySize(0)
			mustCastWith(t, g, 0, "Midgar, City of Mako", engine.CastChoices{Way: engine.CastWay{Form: model.FormAdventure}}, engine.ColorBlack, engine.ColorBlack, engine.ColorBlack)
			mustResolveStack(t, g)

			if asked != tc.wantAsked {
				t.Errorf("player 0 was asked whether to sacrifice = %t, want %t", asked, tc.wantAsked)
			}
			if got := library - g.LibrarySize(0); got != tc.wantDrawn {
				t.Errorf("cards drawn = %d, want %d", got, tc.wantDrawn)
			}
			if got := permanentNames(g, 0); !slices.Equal(got, tc.wantRemain) {
				t.Errorf("permanents of player 0 = %q, want %q", got, tc.wantRemain)
			}
		})
	}
}
