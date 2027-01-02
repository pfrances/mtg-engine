package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule603_3_TriggeredAbilityGoesOnTheStackBeforePriority checks 603.2, 603.3, 700.4, 405.1: a creature put into a graveyard from the battlefield dies,
// which triggers the dies ability of Zulaport Cutthroat; the ability goes on the stack, without any card, the next time a player would receive priority.
func TestRule603_3_TriggeredAbilityGoesOnTheStackBeforePriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutCounters(g, zulaport, model.CounterKindMinusOneMinusOne, 1)

	mustPass(t, g, 0) // state-based actions: Zulaport Cutthroat dies as player 1 would receive priority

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
	if got, ok := engine.PriorityPlayer(g); !ok || got != 1 {
		t.Errorf("PriorityPlayer() = %d, %t, want 1, true", got, ok)
	}
}

// TestRule608_2n_TriggeredAbilityResolvesThenCeasesToExist checks 608.2, 608.2n, 117.4: once every player passes in succession, the triggered ability on top of the stack resolves,
// following its instructions (Zulaport Cutthroat: each opponent loses 1 life and its controller gains 1 life), then is removed from the stack and ceases to exist.
func TestRule608_2n_TriggeredAbilityResolvesThenCeasesToExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutCounters(g, zulaport, model.CounterKindMinusOneMinusOne, 1)
	mustPass(t, g, 0) // Zulaport Cutthroat dies, and its ability triggers

	passAll(t, g)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41", got)
	}
	for _, p := range []model.PlayerID{1, 2, 3} {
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
	engine.PutCounters(g, bears, model.CounterKindMinusOneMinusOne, 2)
	engine.PutCounters(g, zulaport, model.CounterKindMinusOneMinusOne, 1)

	mustPass(t, g, 0) // both creatures die simultaneously

	if got := len(g.Stack()); got != 2 {
		t.Fatalf("len(Stack()) = %d, want 2: Zulaport Cutthroat's ability triggers for both deaths", got)
	}
	passAll(t, g)
	passAll(t, g)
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
	engine.PutCounters(g, nonactive, model.CounterKindMinusOneMinusOne, 1)
	engine.PutCounters(g, active, model.CounterKindMinusOneMinusOne, 1)

	mustPass(t, g, 0) // both die simultaneously

	var sources []model.ObjectID
	for _, id := range g.Stack() {
		sources = append(sources, g.Source(id))
	}
	if want := []model.ObjectID{active, nonactive}; !slices.Equal(sources, want) {
		t.Errorf("sources of Stack() = %v, want %v: player 0's ability first, at the bottom", sources, want)
	}
}

// TestRule603_3b_GameClonedWhileOrderingTriggersWaitsForThatOrder checks 603.3b: a chooser that clones the game while a player orders their triggered abilities
// gets a game in which the abilities to be ordered wait to be put on the stack, whichever player is choosing, and making it puts them all there, in the order chosen.
func TestRule603_3b_GameClonedWhileOrderingTriggersWaitsForThatOrder(t *testing.T) {
	t.Parallel()

	var clones []*engine.Game
	cloning := true
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if cloning && c.Purpose.Action == model.ActionOrderTriggers {
			clones = append(clones, engine.Referee(v).Clone())
		}
		return nil
	}})
	var cutthroats []model.ObjectID
	for _, p := range []model.PlayerID{1, 1, 0, 0} {
		cutthroats = append(cutthroats, engine.PutOntoBattlefield(g, p, "Zulaport Cutthroat"))
	}
	engine.PutCounters(g, cutthroats[0], model.CounterKindMinusOneMinusOne, 1)
	engine.PutCounters(g, cutthroats[2], model.CounterKindMinusOneMinusOne, 1)

	mustPass(t, g, 0) // one of each player's dies; players 0 then 1 order their two abilities

	if len(clones) != 2 {
		t.Fatalf("triggered abilities ordered %d times, want 2", len(clones))
	}
	cloning = false
	for p, want := range [][]model.ObjectID{{cutthroats[3], cutthroats[2], cutthroats[0], cutthroats[1]}, {cutthroats[2], cutthroats[3], cutthroats[1], cutthroats[0]}} {
		c, _ := engine.Waiting(clones[p])
		waiting := clones[p].Triggered()
		for _, o := range c.Options {
			if !slices.ContainsFunc(waiting, func(a engine.TriggeredAbility) bool { return a.ID == o.Number && a.Source == o.Object }) {
				t.Errorf("Triggered() = %+v as player %d orders theirs, want it to hold %+v", waiting, p, o)
			}
		}
		mustChoose(t, clones[p], 1, 0)

		var sources []model.ObjectID
		for _, id := range clones[p].Stack() {
			sources = append(sources, clones[p].Source(id))
		}
		if !slices.Equal(sources, want) {
			t.Errorf("sources of Stack() in the clone taken as player %d ordered = %v, want %v", p, sources, want)
		}
	}
}

// TestRule603_2c_CausesTellApartTheTimesAnAbilityTriggersAtOnce checks 603.2c, 603.10a: two Grizzly Bears die at once, so Zulaport Cutthroat's ability triggers twice,
// and each of the two waiting abilities names, as its causes, the death that triggered it.
func TestRule603_2c_CausesTellApartTheTimesAnAbilityTriggersAtOnce(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	one, two := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	engine.Simultaneously(g, func() {
		engine.PutIntoGraveyard(g, one)
		engine.PutIntoGraveyard(g, two)
	})

	var died []model.ObjectID
	for _, waiting := range g.Triggered() {
		for _, e := range waiting.Causes {
			left, ok := e.(model.LeftZone)
			if !ok {
				t.Fatalf("Causes() holds %+v, want the deaths", e)
			}
			died = append(died, left.Object)
		}
	}
	if want := []model.ObjectID{one, two}; !slices.Equal(died, want) {
		t.Errorf("objects of the causes of Triggered() = %v, want %v", died, want)
	}
}

// reversing puts the triggered abilities each player controls on the stack in the reverse of the order it is given them.
func reversing(_ engine.PlayerView, c choices.Choice) []int {
	if c.Purpose.Action != model.ActionOrderTriggers {
		return nil
	}
	chosen := make([]int, len(c.Options))
	for i := range chosen {
		chosen[i] = len(chosen) - 1 - i
	}
	return chosen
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
		{name: "reversed", chooser: picker{pick: reversing}, want: []int{1, 0, 1, 0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, tc.chooser)
			zulaports := []model.ObjectID{engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat"), engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")}
			engine.PutCounters(g, zulaports[0], model.CounterKindMinusOneMinusOne, 1)
			engine.PutCounters(g, zulaports[1], model.CounterKindMinusOneMinusOne, 1)

			mustPass(t, g, 0) // both die simultaneously, and each one's ability triggers twice

			var sources []model.ObjectID
			for _, id := range g.Stack() {
				sources = append(sources, g.Source(id))
			}
			var want []model.ObjectID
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
	engine.PutCounters(g, zulaport, model.CounterKindMinusOneMinusOne, 1)
	mustPass(t, g, 0) // Zulaport Cutthroat dies, and its ability, which player 1 controls, triggers
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	engine.SetLife(g, 1, 0)

	mustPass(t, g, 1) // player 1 loses as state-based actions are checked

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
	engine.PutCounters(g, zulaport, model.CounterKindMinusOneMinusOne, 1)
	engine.SetLife(g, 1, 0)

	mustPass(t, g, 0) // Zulaport Cutthroat dies as player 1 loses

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
	permanent := engine.PutOntoBattlefield(g, 0, atraxa)

	mustPassUntil(t, g, 1, model.StepEnd)

	var sources []model.ObjectID
	for _, id := range g.Stack() {
		sources = append(sources, g.Source(id))
	}
	if want := []model.ObjectID{permanent}; !slices.Equal(sources, want) {
		t.Errorf("sources of Stack() as player 0's end step begins = %v, want %v", sources, want)
	}

	mustPassUntil(t, g, 2, model.StepEnd)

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
	mustDeclareAttackers(t, g, model.Attack{Attacker: bird, Defender: 1})
	passAll(t, g) // declare attackers
	passAll(t, g) // declare blockers: nobody could block

	var sources []model.ObjectID
	for _, id := range g.Stack() {
		sources = append(sources, g.Source(id))
	}
	if want := []model.ObjectID{bird}; !slices.Equal(sources, want) {
		t.Fatalf("sources of Stack() after combat damage = %v, want %v", sources, want)
	}
	passAll(t, g) // the ability resolves
	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2", got)
	}
}

// TestRule603_3d_TriggeredAbilityTargetsWhatItsControllerChooses checks 603.3d, 601.2c, 603.2e: a creature Venerated Rotpriest's controller controls becoming the target of a spell
// triggers its ability, whose controller chooses its target, an opponent, as it is put on the stack; as it resolves, that opponent gets a poison counter.
func TestRule603_3d_TriggeredAbilityTargetsWhatItsControllerChooses(t *testing.T) {
	t.Parallel()

	var offered []choices.Option
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		offered = c.Options
		return []int{len(c.Options) - 1}
	}})
	rotpriest := engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: oneEach(model.TargetObject(rotpriest), model.TargetObject(bears))}, model.ColorGreen, model.ColorGreen)

	stack := g.Stack()
	if len(stack) != 2 || g.Source(stack[1]) != rotpriest {
		t.Fatalf("Stack() = %q, want Infectious Bite under Venerated Rotpriest's ability: only the creature player 0 controls triggers it", names(g, stack))
	}
	opponents := []choices.Option{{Kind: choices.OptionKindPlayer, Player: 1}, {Kind: choices.OptionKindPlayer, Player: 2}, {Kind: choices.OptionKindPlayer, Player: 3}}
	if !slices.Equal(offered, opponents) {
		t.Errorf("targets offered %+v, want %+v", offered, opponents)
	}
	if got, want := g.Targets(stack[1]), []model.Target{model.TargetPlayer(3)}; !slices.Equal(got, want) {
		t.Errorf("Targets(the ability) = %v, want %v", got, want)
	}
	passAll(t, g) // the ability resolves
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
	bears := mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, model.ColorGreen, model.ColorGreen)
	mustPass(t, g, 0)

	mustCastWith(t, g, 1, "Counterspell", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorBlue, model.ColorBlue)

	if got, want := names(g, g.Stack()), []string{"Grizzly Bears", "Counterspell"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
}

// TestRule603_3d_IllegalChoiceOfTargetsIsntOne checks 603.3d, 601.2c: the engine checks the targets a Chooser returns for a triggered ability, and has [engine.DefaultChooser] choose
// if they aren't legal, since the choice isn't optional.
func TestRule603_3d_IllegalChoiceOfTargetsIsntOne(t *testing.T) {
	t.Parallel()

	for name, chosen := range map[string][]int{"not_an_option": {3}, "negative": {-1}, "too_many": {0, 1}, "none": {}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, picker{pick: func(engine.PlayerView, choices.Choice) []int { return chosen }})
			rotpriest := engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

			mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: oneEach(model.TargetObject(rotpriest), model.TargetObject(bears))}, model.ColorGreen, model.ColorGreen)

			stack := g.Stack()
			if got, want := g.Targets(stack[len(stack)-1]), []model.Target{model.TargetPlayer(1)}; !slices.Equal(got, want) {
				t.Errorf("Targets(the ability) with %v chosen = %v, want %v", chosen, got, want)
			}
		})
	}
}

// TestRule734_1_ARefusedCastForgetsWhatItsManaAbilitiesTriggered checks 601.2e, 734.1: player 0 taps Sol Ring as they cast Chromatic Lantern, which triggers player 1's Treasure Nabber,
// then stop before the cost is paid. The cast is reversed, and no ability triggers as a result of it.
func TestRule734_1_ARefusedCastForgetsWhatItsManaAbilitiesTriggered(t *testing.T) {
	t.Parallel()

	var ring model.ObjectID
	g := mustNewGameInMainPhaseWith(t, tapsOnly(&ring))
	ring = engine.PutOntoBattlefield(g, 0, "Sol Ring")
	engine.PutOntoBattlefield(g, 0, "Mountain")
	engine.PutOntoBattlefield(g, 1, "Treasure Nabber")
	lantern := engine.PutInHand(g, 0, "Chromatic Lantern")[0]

	if err := g.CastSpell(0, lantern, engine.CastChoices{}); err == nil {
		t.Fatal("CastSpell with {2} of {3} paid returned no error")
	}

	if got := g.Triggered(); len(got) != 0 {
		t.Errorf("Triggered() = %+v, want none: the Sol Ring was never tapped", got)
	}
	if isTapped(g, ring) {
		t.Error("the Sol Ring is tapped, want it untapped")
	}
}

// TestRule734_1_ARefusedCastKeepsWhatTriggeredBeforeIt checks 601.2e, 608.2g, 734.1: a resolving spell destroys Zulaport Cutthroat, whose ability then waits (603.3),
// and has its controller cast Blank, which Thalia makes cost {1} that they don't pay. Only the refused cast is reversed: the ability still waits, and goes on the stack.
func TestRule734_1_ARefusedCastKeepsWhatTriggeredBeforeIt(t *testing.T) {
	t.Parallel()

	var none model.ObjectID
	outer := instant("Outer", model.Do(func(ctx model.Ctx) {
		ctx.Destroy(ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Where: func(_ model.View, o model.Object) bool { return o.Name == "Zulaport Cutthroat" }})...)
		for _, id := range ctx.Hand(ctx.You(), model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant)}) {
			ctx.MayCastWithoutPaying(id, model.AtLeast(0))
		}
	}))
	blank := instant("Blank", model.Do(func(model.Ctx) {}))
	g := mustNewMainPhaseWith(t, tapsOnly(&none), outer, blank)
	mustCastWith(t, g, 0, "Outer", engine.CastChoices{})
	engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")
	engine.PutOntoBattlefield(g, 0, "Mountain")
	engine.PutInHand(g, 0, "Blank")

	passAll(t, g)

	if got, want := names(g, g.Stack()), []string{"Zulaport Cutthroat"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q: the ability that triggered before the refused cast", got, want)
	}
}

// tapsOnly is the chooser of a player who, as they pay, activates the mana ability of the permanent and no other, and chooses everything else as DefaultChooser does.
// The permanent is read as the choice is made, as the game it is put into starts after the chooser is made.
func tapsOnly(permanent *model.ObjectID) engine.Chooser {
	return picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana {
			return nil
		}
		if i := indexes(c, *permanent)[0]; i >= 0 {
			return []int{i}
		}
		return []int{}
	}}
}

// TestRule603_12_AReflexiveAbilityHasTheSourceAndControllerOfTheAbilityThatCreatedIt checks 603.12, 603.7e: player 1's creature enters during player 0's turn,
// and its triggered ability creates a reflexive one, whose source is the creature, not the ability that resolved, and whose controller is player 1.
// As it waits, it is none of the creature's abilities and tells its trigger condition.
func TestRule603_12_AReflexiveAbilityHasTheSourceAndControllerOfTheAbilityThatCreatedIt(t *testing.T) {
	t.Parallel()

	reflecting := model.Permanent(model.CopiableValues{
		Name: "Reflecting Guest", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Keywords: model.NewKeywordSet(model.KeywordFlash),
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), doAndWhenYouDo(func(ctx model.Ctx, whenYouDo func(model.Ctx)) {
			whenYouDo(ctx)
			ctx.May(ctx.You(), model.Purpose{}) // a choice made while the reflexive ability waits
		}, model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))},
	})
	var waiting []engine.TriggeredAbility
	g := mustNewMainPhaseWith(t, picker{pick: func(v engine.PlayerView, _ choices.Choice) []int {
		if got := v.Triggered(); len(got) > 0 {
			waiting = got
		}
		return nil
	}}, reflecting)
	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Reflecting Guest", engine.CastChoices{})
	passAll(t, g) // the spell resolves, and its enters ability goes on the stack
	passAll(t, g) // which creates the reflexive one

	if len(waiting) != 1 || waiting[0].Ability != -1 || waiting[0].Condition != "when you do" {
		t.Errorf("Triggered() = %+v as it waited, want one, with Ability -1 and Condition %q", waiting, "when you do")
	}
	stack := g.Stack()
	if len(stack) != 1 {
		t.Fatalf("Stack() = %q, want the reflexive ability", names(g, stack))
	}
	if got, want := g.Source(stack[0]), permanentNamed(g, 1, "Reflecting Guest"); got != want {
		t.Errorf("Source(%d) = %d, want %d, the creature", stack[0], got, want)
	}
	if p, ok := g.Controller(stack[0]); !ok || p != 1 {
		t.Errorf("Controller(%d) = %d, %t, want 1, true", stack[0], p, ok)
	}
}

// TestAReflexiveTriggeringThatIsNoneTriggersNothing checks that the zero [model.ReflexiveTriggering], which a card's code can give though only [model.Reflexive] makes one,
// triggers nothing (603.12).
func TestAReflexiveTriggeringThatIsNoneTriggersNothing(t *testing.T) {
	t.Parallel()

	g := mustNewMainPhaseWith(t, nil, instant("Spell", model.Do(func(ctx model.Ctx) { ctx.Trigger(model.ReflexiveTriggering{}) })))
	mustCastWith(t, g, 0, "Spell", engine.CastChoices{})

	passAll(t, g)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
}

// TestADelayedTriggeredAbilityThatIsNoneIsNotCreated checks that a game that doesn't check its cards' data leaves out a delayed triggered ability that isn't one, here for an impossible paragraph,
// instead of putting it on the stack when its event happens (603.7, #248).
func TestADelayedTriggeredAbilityThatIsNoneIsNotCreated(t *testing.T) {
	t.Parallel()

	gain := model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })
	none := model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), gain).Paragraph(0)
	cfg, decks := testConfig(t, instant("Spell", model.Do(func(ctx model.Ctx) { ctx.CreateDelayedTrigger(none) })))
	cfg.Checks = engine.Checks{Replay: true, Report: func(err error) { t.Error(err) }}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	mustCastWith(t, g, 0, "Spell", engine.CastChoices{})
	passAll(t, g)

	mustPassUntil(t, g, 1, model.StepEnd)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
}

// TestRule603_7b_ADelayedTriggeredAbilityTriggersOnceForEventsThatHappenAtOnce checks 603.7b: two creatures die at once after a delayed triggered ability
// on a creature dying is created, and it triggers once. Its controller would choose which death causes it, which the engine doesn't ask yet (#173).
func TestRule603_7b_ADelayedTriggeredAbilityTriggersOnceForEventsThatHappenAtOnce(t *testing.T) {
	t.Parallel()

	gain := model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })
	watch := model.Whenever(model.Dies(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), gain)
	g := mustNewMainPhaseWith(t, nil, instant("Spell", model.Do(func(ctx model.Ctx) { ctx.CreateDelayedTrigger(watch) })))
	one, two := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Spell", engine.CastChoices{})
	passAll(t, g)

	engine.Simultaneously(g, func() {
		engine.PutIntoGraveyard(g, one)
		engine.PutIntoGraveyard(g, two)
	})

	if got := g.Triggered(); len(got) != 1 || got[0].Ability != -1 {
		t.Errorf("Triggered() = %+v, want the delayed triggered ability once, with Ability -1: it is no ability of its source", got)
	}
}
