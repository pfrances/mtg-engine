package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule603_3_TriggeredAbilityGoesOnTheStackBeforePriority checks 603.2, 603.3, 700.4, 405.1: a creature put into a graveyard from the battlefield dies,
// which triggers the dies ability of Zulaport Cutthroat; the ability goes on the stack, without any card, the next time a player would receive priority.
func TestRule603_3_TriggeredAbilityGoesOnTheStackBeforePriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutCounters(g, zulaport, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // state-based actions: Zulaport Cutthroat dies as player 1 would receive priority

	stack := g.Stack()
	if len(stack) != 1 {
		t.Fatalf("Stack() = %q, want Zulaport Cutthroat's triggered ability", names(g, stack))
	}
	if got := g.Source(stack[0]); got != zulaport {
		t.Errorf("Source(%d) = %d, want %d, the Zulaport Cutthroat that died", stack[0], got, zulaport)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Zulaport Cutthroat"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q: the ability on the stack is no card", got, want)
	}
	if got, ok := g.PriorityPlayer(); !ok || got != 1 {
		t.Errorf("PriorityPlayer() = %d, %t, want 1, true", got, ok)
	}
}

// TestRule608_2n_TriggeredAbilityResolvesThenCeasesToExist checks 608.2, 608.2n, 117.4: once every player passes in succession, the triggered ability on top of the stack resolves,
// following its instructions (Zulaport Cutthroat: each opponent loses 1 life and its controller gains 1 life), then is removed from the stack and ceases to exist.
func TestRule608_2n_TriggeredAbilityResolvesThenCeasesToExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutCounters(g, zulaport, engine.CounterKindMinusOneMinusOne, 1)
	g.PassPriority() // Zulaport Cutthroat dies, and its ability triggers

	passAll(g)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41", got)
	}
	for _, p := range []engine.PlayerID{1, 2, 3} {
		if got := g.Life(p); got != 39 {
			t.Errorf("Life(%d) = %d, want 39", p, got)
		}
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Zulaport Cutthroat"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q: the ability goes to no zone", got, want)
	}
}

// TestRule603_10a_DiesTriggersLookBackInTime checks 603.10a, 704.3: a dies ability looks back in time, so Zulaport Cutthroat, dying at the same time as Grizzly Bears
// in one state-based action event, triggers for both: it was on the battlefield immediately before they died.
func TestRule603_10a_DiesTriggersLookBackInTime(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, engine.CounterKindMinusOneMinusOne, 2)
	engine.PutCounters(g, zulaport, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // both creatures die simultaneously

	if got := len(g.Stack()); got != 2 {
		t.Fatalf("len(Stack()) = %d, want 2: Zulaport Cutthroat's ability triggers for both deaths", got)
	}
	passAll(g)
	passAll(g)
	if got := g.Life(1); got != 38 {
		t.Errorf("Life(1) after both abilities resolved = %d, want 38", got)
	}
}

// TestRule603_3b_TriggeredAbilitiesGoOnTheStackInAPNAPOrder checks 603.3b, 101.4: the abilities that triggered since a player last received priority go on the stack
// in APNAP order: the active player puts theirs first, so the last player's resolve first.
func TestRule603_3b_TriggeredAbilitiesGoOnTheStackInAPNAPOrder(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	nonactive := engine.PutOntoBattlefield(g, 1, "Zulaport Cutthroat")
	active := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutCounters(g, nonactive, engine.CounterKindMinusOneMinusOne, 1)
	engine.PutCounters(g, active, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // both die simultaneously

	var sources []engine.ObjectID
	for _, id := range g.Stack() {
		sources = append(sources, g.Source(id))
	}
	if want := []engine.ObjectID{active, nonactive}; !slices.Equal(sources, want) {
		t.Errorf("sources of Stack() = %v, want %v: player 0's ability first, at the bottom", sources, want)
	}
}

// cloningChooser clones the game each time a player orders their triggered abilities, keeping the clones, and chooses everything as DefaultChooser does.
type cloningChooser struct {
	engine.DefaultChooser

	clones *[]*engine.Game
}

func (c cloningChooser) OrderTriggers(g *engine.Game, p engine.PlayerID, triggered []engine.TriggeredAbility) []engine.TriggeredAbility {
	*c.clones = append(*c.clones, g.Clone())
	return c.DefaultChooser.OrderTriggers(g, p, triggered)
}

// TestRule603_3b_GameClonedWhileOrderingTriggersKeepsThemWaiting checks 603.3b: a chooser that clones the game while a player orders their triggered abilities
// gets a game in which every ability that triggered still waits to be put on the stack, whichever player is choosing, so that playing the clone on puts them all there.
func TestRule603_3b_GameClonedWhileOrderingTriggersKeepsThemWaiting(t *testing.T) {
	t.Parallel()

	var clones []*engine.Game
	g := mustNewGameInMainPhaseWith(t, cloningChooser{clones: &clones})
	nonactive := engine.PutOntoBattlefield(g, 1, "Zulaport Cutthroat")
	active := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutCounters(g, nonactive, engine.CounterKindMinusOneMinusOne, 1)
	engine.PutCounters(g, active, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // both die simultaneously; players 0 then 1 order their ability

	if len(clones) != 2 {
		t.Fatalf("OrderTriggers called %d times, want 2", len(clones))
	}
	ordering := slices.Clone(clones) // playing a clone on orders triggers again, which adds clones
	for p, clone := range ordering {
		clone.PassPriority() // player 0 passes again in the clone, and the abilities go on the stack before player 1 receives priority

		var sources []engine.ObjectID
		for _, id := range clone.Stack() {
			sources = append(sources, clone.Source(id))
		}
		if want := []engine.ObjectID{active, nonactive}; !slices.Equal(sources, want) {
			t.Errorf("sources of Stack() in the clone taken as player %d ordered = %v, want %v", p, sources, want)
		}
	}
}

// reversingChooser puts the triggered abilities each player controls on the stack in the reverse of the order it is given them, and chooses everything else as DefaultChooser does.
type reversingChooser struct{ engine.DefaultChooser }

func (reversingChooser) OrderTriggers(_ *engine.Game, _ engine.PlayerID, triggered []engine.TriggeredAbility) []engine.TriggeredAbility {
	reversed := slices.Clone(triggered)
	slices.Reverse(reversed)
	return reversed
}

// TestRule603_3b_PlayerPutsTheirTriggeredAbilitiesInTheOrderTheyChoose checks 603.3b: each player puts the triggered abilities they control on the stack in any order they choose.
func TestRule603_3b_PlayerPutsTheirTriggeredAbilitiesInTheOrderTheyChoose(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chooser engine.Chooser
		want    []int // the sources of the abilities on the stack, from the bottom up, by their index among the two Zulaport Cutthroats
	}{
		{name: "default_by_event_then_source", chooser: engine.DefaultChooser{}, want: []int{0, 1, 0, 1}},
		{name: "reversed", chooser: reversingChooser{}, want: []int{1, 0, 1, 0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, tc.chooser)
			zulaports := []engine.ObjectID{engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat"), engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")}
			engine.PutCounters(g, zulaports[0], engine.CounterKindMinusOneMinusOne, 1)
			engine.PutCounters(g, zulaports[1], engine.CounterKindMinusOneMinusOne, 1)

			g.PassPriority() // both die simultaneously, and each one's ability triggers twice

			var sources []engine.ObjectID
			for _, id := range g.Stack() {
				sources = append(sources, g.Source(id))
			}
			var want []engine.ObjectID
			for _, i := range tc.want {
				want = append(want, zulaports[i])
			}
			if !slices.Equal(sources, want) {
				t.Errorf("sources of Stack() = %v, want %v", sources, want)
			}
		})
	}
}

// TestRule800_4a_AbilitiesThePlayerControlsCeaseToExist checks 800.4a: when a player leaves the game, the objects on the stack they control that aren't cards cease to exist,
// such as the ability of a Zulaport Cutthroat they controlled without owning it.
func TestRule800_4a_AbilitiesThePlayerControlsCeaseToExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Zulaport Cutthroat")
	engine.PutCounters(g, zulaport, engine.CounterKindMinusOneMinusOne, 1)
	g.PassPriority() // Zulaport Cutthroat dies, and its ability, which player 1 controls, triggers
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	engine.SetLife(g, 1, 0)

	g.PassPriority() // player 1 loses as state-based actions are checked

	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40: the ability ceased to exist without resolving", got)
	}
}

// TestRule800_4a_AbilityTriggeringAsItsControllerLeavesCeasesToExist checks 800.4a, 603.3a, 704.3: Zulaport Cutthroat dies in the same state-based action event
// that has its controller lose, so its ability, which they would control, ceases to exist instead of going on the stack.
func TestRule800_4a_AbilityTriggeringAsItsControllerLeavesCeasesToExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Zulaport Cutthroat")
	engine.PutCounters(g, zulaport, engine.CounterKindMinusOneMinusOne, 1)
	engine.SetLife(g, 1, 0)

	g.PassPriority() // Zulaport Cutthroat dies as player 1 loses

	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
}

// TestRule603_2b_AtTheBeginningOfYourEndStepTriggers checks 603.2b: as its controller's end step begins, Atraxa's "at the beginning of your end step" ability triggers;
// it goes on the stack before the active player receives priority in that step (603.3), and doesn't trigger as another player's end step begins.
func TestRule603_2b_AtTheBeginningOfYourEndStepTriggers(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	perm := engine.PutOntoBattlefield(g, 0, atraxa)

	mustPassUntil(t, g, 1, engine.StepEnd)

	var sources []engine.ObjectID
	for _, id := range g.Stack() {
		sources = append(sources, g.Source(id))
	}
	if want := []engine.ObjectID{perm}; !slices.Equal(sources, want) {
		t.Errorf("sources of Stack() as player 0's end step begins = %v, want %v", sources, want)
	}

	mustPassUntil(t, g, 2, engine.StepEnd)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() as player 1's end step begins = %q, want empty", got)
	}
}

// TestRule603_2_CombatDamageToAPlayerTriggers checks 603.2, 510.2: Thrummingbird's "whenever it deals combat damage to a player" ability triggers as it deals its combat damage,
// and proliferates as it resolves, giving the player it hit another poison counter.
func TestRule603_2_CombatDamageToAPlayerTriggers(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bird := engine.PutOntoBattlefield(g, 0, "Thrummingbird")
	engine.GivePoisonCounters(g, 1, 1)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bird, Defender: 1})
	passAll(g) // declare attackers
	passAll(g) // declare blockers: nobody could block

	var sources []engine.ObjectID
	for _, id := range g.Stack() {
		sources = append(sources, g.Source(id))
	}
	if want := []engine.ObjectID{bird}; !slices.Equal(sources, want) {
		t.Fatalf("sources of Stack() after combat damage = %v, want %v", sources, want)
	}
	passAll(g) // the ability resolves
	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2", got)
	}
}

// lastTargetChooser chooses the last legal target it is offered for each target of a triggered ability, recording what it was offered,
// and chooses everything else as DefaultChooser does.
type lastTargetChooser struct {
	engine.DefaultChooser

	offered *[][][]engine.Target
}

func (c lastTargetChooser) Targets(_ *engine.Game, _ engine.PlayerID, _ engine.ObjectID, candidates [][]engine.Target) []engine.Target {
	*c.offered = append(*c.offered, candidates)
	var chosen []engine.Target
	for _, legal := range candidates {
		chosen = append(chosen, legal[len(legal)-1])
	}
	return chosen
}

// TestRule603_3d_TriggeredAbilityTargetsWhatItsControllerChooses checks 603.3d, 601.2c, 603.2e: a creature Venerated Rotpriest's controller controls becoming the target of a spell
// triggers its ability, whose controller chooses its target, an opponent, as it is put on the stack; as it resolves, that opponent gets a poison counter.
func TestRule603_3d_TriggeredAbilityTargetsWhatItsControllerChooses(t *testing.T) {
	t.Parallel()

	var offered [][][]engine.Target
	g := mustNewGameInMainPhaseWith(t, lastTargetChooser{offered: &offered})
	rotpriest := engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(rotpriest), engine.TargetObject(bears)}}, engine.ColorGreen, engine.ColorGreen)

	stack := g.Stack()
	if len(stack) != 2 || g.Source(stack[1]) != rotpriest {
		t.Fatalf("Stack() = %q, want Infectious Bite under Venerated Rotpriest's ability: only the creature player 0 controls triggers it", names(g, stack))
	}
	opponents := []engine.Target{engine.TargetPlayer(1), engine.TargetPlayer(2), engine.TargetPlayer(3)}
	if len(offered) != 1 || len(offered[0]) != 1 || !slices.Equal(offered[0][0], opponents) {
		t.Errorf("Targets offered %v, want [[%v]]", offered, opponents)
	}
	if got, want := g.Targets(stack[1]), []engine.Target{engine.TargetPlayer(3)}; !slices.Equal(got, want) {
		t.Errorf("Targets(the ability) = %v, want %v", got, want)
	}
	passAll(g) // the ability resolves
	if got := g.PoisonCounters(3); got != 1 {
		t.Errorf("PoisonCounters(3) = %d, want 1", got)
	}
	if got := g.PoisonCounters(1); got != 0 {
		t.Errorf("PoisonCounters(1) = %d, want 0", got)
	}
}

// TestRule109_2_CreatureSpellBecomingATargetIsntACreature checks 109.2, 603.2: a creature spell on the stack isn't a creature, a permanent,
// so its becoming the target of Counterspell doesn't trigger Venerated Rotpriest's "whenever a creature you control becomes the target of a spell".
func TestRule109_2_CreatureSpellBecomingATargetIsntACreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	bears := mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, engine.ColorGreen, engine.ColorGreen)
	g.PassPriority()

	mustCastWith(t, g, 1, "Counterspell", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(bears)}}, engine.ColorBlue, engine.ColorBlue)

	if got, want := names(g, g.Stack()), []string{"Grizzly Bears", "Counterspell"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
}

// fixedTargetsChooser chooses the targets it holds for each triggered ability, whatever it is offered, and chooses everything else as DefaultChooser does.
type fixedTargetsChooser struct {
	engine.DefaultChooser

	targets []engine.Target
}

func (c fixedTargetsChooser) Targets(*engine.Game, engine.PlayerID, engine.ObjectID, [][]engine.Target) []engine.Target {
	return c.targets
}

// TestRule603_3d_TriggeredAbilityWithIllegalChosenTargetsIsRemoved checks 603.3d: the engine checks the targets a Chooser returns for a triggered ability,
// and removes from the stack an ability for which they aren't legal, as for one for which no legal choice exists: Venerated Rotpriest's ability can't target its own controller,
// nor have two targets.
func TestRule603_3d_TriggeredAbilityWithIllegalChosenTargetsIsRemoved(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		targets []engine.Target
	}{
		{name: "not_an_opponent", targets: []engine.Target{engine.TargetPlayer(0)}},
		{name: "too_many", targets: []engine.Target{engine.TargetPlayer(1), engine.TargetPlayer(2)}},
		{name: "none", targets: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, fixedTargetsChooser{targets: tc.targets})
			rotpriest := engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

			mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(rotpriest), engine.TargetObject(bears)}}, engine.ColorGreen, engine.ColorGreen)

			if got, want := names(g, g.Stack()), []string{"Infectious Bite"}; !slices.Equal(got, want) {
				t.Errorf("Stack() with targets %v chosen = %q, want %q", tc.targets, got, want)
			}
		})
	}
}
