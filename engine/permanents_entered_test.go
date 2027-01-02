package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func permanentsFor(owner model.PlayerID, names ...string) []engine.Permanent {
	ps := make([]engine.Permanent, len(names))
	for i, name := range names {
		ps[i] = engine.Permanent{Card: name, Owner: owner, EnteredUnder: owner}
	}
	return ps
}

// TestRule111_1_TokensCountAmongThePermanentsThatEnteredThisTurn checks 111.1, 603.2: tokens that enter the battlefield count among the permanents that entered this turn,
// and an enters-triggered ability whose condition reads PermanentsEntered already counts the permanent that just entered.
func TestRule111_1_TokensCountAmongThePermanentsThatEnteredThisTurn(t *testing.T) {
	t.Parallel()

	var total, tokens, nontoken int
	var triggered bool
	probe := instant("Entry Probe", model.Do(func(ctx model.Ctx) {
		total = ctx.PermanentsEntered(model.ObjectFilter{})
		tokens = ctx.PermanentsEntered(model.ObjectFilter{Token: true})
		nontoken = ctx.PermanentsEntered(model.ObjectFilter{Nontoken: true})
	}))
	selfWatcher := testCreature("Self Watcher",
		model.Whenever(model.Enters(model.This()).If(func(v model.View, _ model.List[model.EnteredZone]) bool {
			return v.PermanentsEntered(model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Name == "Self Watcher" }}) >= 1
		}), model.Do(func(model.Ctx) { triggered = true })),
	)
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe, selfWatcher)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Whirler Rogue", "Entry Probe"}},
			{Life: 20},
		},
		Battlefield: permanentsFor(0, "Island", "Island", "Island", "Island"),
	})

	mustCastWith(t, g, 0, "Whirler Rogue", engine.CastChoices{})
	passAll(t, g) // Whirler Rogue resolves, putting its enters trigger on the stack
	passAll(t, g) // Whirler Rogue's trigger creates two Thopter tokens
	mustCastWith(t, g, 0, "Entry Probe", engine.CastChoices{})
	passAll(t, g)
	if total != 3 || tokens != 2 || nontoken != 1 {
		t.Errorf("PermanentsEntered total, tokens, nontoken = %d, %d, %d, want 3, 2, 1", total, tokens, nontoken)
	}

	mustCastWith(t, g, 0, "Self Watcher", engine.CastChoices{})
	passAll(t, g) // Self Watcher enters and puts its enters trigger on the stack
	if len(g.Stack()) != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: the enters trigger must already count Self Watcher", len(g.Stack()))
	}
	passAll(t, g)
	if !triggered {
		t.Errorf("Self Watcher's enters trigger did not resolve as triggered")
	}
}

// TestRule702_26d_PhasingInIsNotEnteringTheBattlefield checks 702.26d: a permanent that phases in during its controller's untap step does not count as having entered the battlefield.
func TestRule702_26d_PhasingInIsNotEnteringTheBattlefield(t *testing.T) {
	t.Parallel()

	var entered int
	probe := instant("Entry Probe", model.Do(func(ctx model.Ctx) {
		entered = ctx.PermanentsEntered(model.ObjectFilter{})
	}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Brokers Confluence", "Entry Probe"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: permanentsFor(0, "Grizzly Bears", "Plains", "Island", "Forest", "Forest", "Forest"),
	})
	bears := permanentNamed(g, 0, "Grizzly Bears")

	mustCastWith(t, g, 0, "Brokers Confluence", engine.CastChoices{
		Modes:   []int{1, 1, 1},
		Targets: [][]model.Target{{model.TargetObject(bears)}, {model.TargetObject(bears)}, {model.TargetObject(bears)}},
	})
	passAll(t, g)
	if onBattlefield(g, 0, "Grizzly Bears") {
		t.Fatalf("Grizzly Bears is still phased in after Brokers Confluence")
	}

	mustPassUntil(t, g, 5, model.StepPrecombatMain) // player 0's next turn, after Grizzly Bears phases in
	if !onBattlefield(g, 0, "Grizzly Bears") {
		t.Fatalf("Grizzly Bears did not phase back in on player 0's next turn")
	}
	mustCastWith(t, g, 0, "Entry Probe", engine.CastChoices{})
	passAll(t, g)
	if entered != 0 {
		t.Errorf("PermanentsEntered after phasing in = %d, want 0", entered)
	}
}

// TestRule608_2i_PermanentsThatEnteredAreCountedAsEachEntered checks 608.2i, 611.3c, 800.4i: a permanent that entered with Glorious Anthem still counts as a 3/3 green Bear
// under player 0 after player 1 steals it, turns it into a 1/1 blue Frog and exiles it; entries reset next turn; and entries under a player who left still count.
func TestRule608_2i_PermanentsThatEnteredAreCountedAsEachEntered(t *testing.T) {
	t.Parallel()

	var asEntered, asFrog, under0, under1, total int
	var putCard model.ObjectID
	var putUnder model.PlayerID
	probe := instant("Entry Probe", model.Do(func(ctx model.Ctx) {
		green := model.NewColors(model.ColorGreen)
		blue := model.NewColors(model.ColorBlue)
		asEntered = ctx.PermanentsEntered(model.ObjectFilter{
			Colors:   green,
			Subtypes: model.ListOf("Bear"),
			Where:    func(_ model.View, o model.Object) bool { return o.Power == 3 && o.Toughness == 3 },
		})
		asFrog = ctx.PermanentsEntered(model.ObjectFilter{
			Colors:   blue,
			Subtypes: model.ListOf("Frog"),
		})
		under0 = ctx.PermanentsEntered(model.ObjectFilter{Controller: model.You()})
		under1 = ctx.PermanentsEntered(model.ObjectFilter{Controller: model.AnOpponent()})
		total = ctx.PermanentsEntered(model.ObjectFilter{})
	}))
	putter := instant("Put Card", model.Do(func(ctx model.Ctx) {
		ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(putUnder)}, putCard)
	}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe, putter)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Grizzly Bears", "Entry Probe"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Hand: []string{"Turn to Frog"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: append(
			permanentsFor(0, "Glorious Anthem", "Forest", "Forest"),
			permanentsFor(1, "Island", "Island")...,
		),
	})

	mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{})
	passAll(t, g)
	bears := permanentNamed(g, 0, "Grizzly Bears")

	mustPassToPlayer(t, g, 1)
	mustCastWith(t, g, 1, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})
	passAll(t, g)
	engine.ExilePermanent(g, bears)

	// Also verify Control Magic after entry doesn't shift the recorded controller: put another Bears under 0 and steal it.
	mustPassToPlayer(t, g, 0)
	putCard, putUnder = engine.PutInHand(g, 0, "Grizzly Bears")[0], 0
	mustCastWith(t, g, 0, "Put Card", engine.CastChoices{})
	passAll(t, g)
	bears2 := permanentNamed(g, 0, "Grizzly Bears")
	putCard, putUnder = engine.PutInHand(g, 1, "Control Magic")[0], 1
	mustCastWith(t, g, 0, "Put Card", engine.CastChoices{})
	passAll(t, g)
	if !controls(g, 1, bears2) {
		t.Fatalf("player 1 does not control Grizzly Bears after Control Magic")
	}

	mustCastWith(t, g, 0, "Entry Probe", engine.CastChoices{})
	passAll(t, g)
	if asEntered != 2 || asFrog != 0 || under0 != 2 || under1 != 1 {
		t.Errorf("asEntered, asFrog, under0, under1 = %d, %d, %d, %d, want 2, 0, 2, 1 (Control Magic enters under player 1)", asEntered, asFrog, under0, under1)
	}

	// An entry under player 1 who then leaves the game is still counted (800.4i).
	putCard, putUnder = engine.PutInHand(g, 1, "Hill Giant")[0], 1
	mustCastWith(t, g, 0, "Put Card", engine.CastChoices{})
	passAll(t, g)
	mustLose(t, g, 1)
	engine.PutInHand(g, 0, "Entry Probe")
	mustCastWith(t, g, 0, "Entry Probe", engine.CastChoices{})
	passAll(t, g)
	if total != 4 {
		t.Errorf("PermanentsEntered after player 1 entered Hill Giant and left = %d, want 4", total)
	}

	// Next turn resets the record.
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	engine.PutInHand(g, 0, "Entry Probe")
	mustCastWith(t, g, 0, "Entry Probe", engine.CastChoices{})
	passAll(t, g)
	if total != 0 {
		t.Errorf("PermanentsEntered on the next turn = %d, want 0", total)
	}
}

// TestRule603_2_CastNthCountsEachPlayersOwnSpells checks 603.2, 601.2i: CastNth(APlayer(), 2, ...) counts the spells cast by that spell's controller,
// not the trigger controller's own spells.
func TestRule603_2_CastNthCountsEachPlayersOwnSpells(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Second Spell Watcher",
		model.WheneverThat(model.CastNth(model.APlayer(), 2, model.ObjectFilter{}), model.DoThat(func(ctx model.Ctx, es model.List[model.SpellCast]) {
			if e, ok := es.First(); ok {
				ctx.LoseLife(1, ctx.Object(e.Spell).Controller)
			}
		})),
	)
	ping := instant("Free Ping", model.Do(func(model.Ctx) {}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, watcher, ping)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: permanentsFor(0, "Second Spell Watcher"),
	})

	mustCastWith(t, g, 0, "Free Ping", engine.CastChoices{})
	passAll(t, g) // player 0's 1st spell: does not trigger
	if g.Life(0) != 20 || g.Life(1) != 20 {
		t.Fatalf("life after player 0's 1st spell = (%d, %d), want (20, 20)", g.Life(0), g.Life(1))
	}

	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Free Ping", engine.CastChoices{})
	passAll(t, g) // player 1's 1st spell: must not count player 0's spell
	if g.Life(0) != 20 || g.Life(1) != 20 {
		t.Fatalf("life after player 1's 1st spell = (%d, %d), want (20, 20)", g.Life(0), g.Life(1))
	}

	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Free Ping", engine.CastChoices{})
	passAll(t, g) // player 1's 2nd spell: triggers even though player 0 cast only 1
	passAll(t, g) // resolve trigger
	if g.Life(0) != 20 || g.Life(1) != 19 {
		t.Errorf("life = (%d, %d), want (20, 19)", g.Life(0), g.Life(1))
	}
}
