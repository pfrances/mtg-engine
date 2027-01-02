package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule608_2i_PermanentsThatLeftAreCountedAsEachLastExistedOnTheBattlefield checks 608.2h, 608.2i, 111.7, 603.2:
// destroy, sacrifice, exile, return to hand and a token leaving (once, not again as it ceases to exist in the new zone) are all counted
// with each permanent's last known characteristics and controller on the battlefield; a leaves trigger already sees it;
// counts reset on the next turn and stay isolated in clones.
func TestRule608_2i_PermanentsThatLeftAreCountedAsEachLastExistedOnTheBattlefield(t *testing.T) {
	t.Parallel()

	var total, tokens, asFrog, asBear, under0, under1, buffed int
	var triggered bool
	probe := instant("Leave Probe", model.Do(func(ctx model.Ctx) {
		green := model.NewColors(model.ColorGreen)
		blue := model.NewColors(model.ColorBlue)
		total = ctx.PermanentsLeft(model.ObjectFilter{})
		tokens = ctx.PermanentsLeft(model.ObjectFilter{Token: true})
		asFrog = ctx.PermanentsLeft(model.ObjectFilter{Colors: blue, Subtypes: model.ListOf("Frog")})
		asBear = ctx.PermanentsLeft(model.ObjectFilter{Colors: green, Subtypes: model.ListOf("Bear")})
		under0 = ctx.PermanentsLeft(model.ObjectFilter{Controller: model.You()})
		under1 = ctx.PermanentsLeft(model.ObjectFilter{Controller: model.AnOpponent()})
		buffed = ctx.PermanentsLeft(model.ObjectFilter{Where: func(_ model.View, o model.Object) bool {
			return o.Name == "Hill Giant" && o.Power == 4 && o.Toughness == 4
		}})
	}))
	bounce := instant("Bounce One", model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, ids []model.ObjectID) {
		ctx.ReturnToHand(ids...)
	}))
	exile := instant("Exile One", model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, ids []model.ObjectID) {
		ctx.Exile(ids...)
	}))
	leaveWatcher := testCreature("Leave Watcher",
		model.Whenever(model.LeavesTheBattlefield(model.This()).If(func(v model.View, _ model.List[model.LeftZone]) bool {
			return v.PermanentsLeft(model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Name == "Leave Watcher" }}) >= 1
		}), model.Do(func(model.Ctx) { triggered = true })),
	)
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe, bounce, exile, leaveWatcher)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Whirler Rogue", "Embrace Oblivion", "Turn to Frog", "Rout"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: append(
			permanentsFor(0, "Glorious Anthem", "Grizzly Bears", "Hill Giant", "Leave Watcher", "Island", "Island", "Island", "Island", "Island", "Island", "Swamp", "Plains", "Plains", "Plains", "Plains", "Plains"),
			permanentsFor(1, "Island", "Island")...,
		),
	})

	// Put a second Grizzly Bears under 0 stolen by player 1's Control Magic so it leaves under player 1's control.
	stolen := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	cm := engine.PutOntoBattlefield(g, 1, "Control Magic")
	engine.Attach(g, cm, stolen)
	if !controls(g, 1, stolen) {
		t.Fatalf("player 1 does not control the stolen Grizzly Bears")
	}

	// Whirler Rogue creates 2 Thopter tokens.
	mustCastWith(t, g, 0, "Whirler Rogue", engine.CastChoices{})
	passAll(t, g)
	passAll(t, g)
	var thopter model.ObjectID
	for _, id := range g.Permanents(0) {
		if g.Name(id) == "Thopter Token" {
			thopter = id
			break
		}
	}
	if thopter == 0 {
		t.Fatalf("no Thopter Token created by Whirler Rogue")
	}

	// Destroy one Thopter token via Embrace Oblivion sacrificing player 0's own Grizzly Bears.
	bears := permanentNamed(g, 0, "Grizzly Bears")
	if err := g.CastSpell(0, inHand(t, g, 0, "Embrace Oblivion"), engine.CastChoices{
		Targets: oneEach(model.TargetObject(thopter)),
		Paid:    []model.ObjectID{bears},
	}); err != nil {
		t.Fatalf("CastSpell(0, Embrace Oblivion) returned unexpected error: %v", err)
	}
	passAll(t, g)
	engine.PerformStateBasedActions(g) // token ceases to exist in graveyard (704.5d); must NOT be counted again (111.7)

	// Bounce the other Thopter token and exile Leave Watcher.
	var thopter2 model.ObjectID
	for _, id := range g.Permanents(0) {
		if g.Name(id) == "Thopter Token" {
			thopter2 = id
			break
		}
	}
	mustCastWith(t, g, 0, "Bounce One", engine.CastChoices{Targets: oneEach(model.TargetObject(thopter2))})
	passAll(t, g)
	engine.PerformStateBasedActions(g)

	watcher := permanentNamed(g, 0, "Leave Watcher")
	mustCastWith(t, g, 0, "Exile One", engine.CastChoices{Targets: oneEach(model.TargetObject(watcher))})
	passAll(t, g) // Exile One resolves, Leave Watcher triggers and goes on stack
	passAll(t, g) // Leave Watcher trigger resolves
	if !triggered {
		t.Errorf("Leave Watcher's leaves trigger did not already count Leave Watcher in PermanentsLeft")
	}

	// Turn the stolen Grizzly Bears into a 1/1 blue Frog, then Rout (simultaneous wipe with Glorious Anthem on Hill Giant).
	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(stolen))})
	passAll(t, g)
	mustCastWith(t, g, 0, "Rout", engine.CastChoices{})
	passAll(t, g) // leaves: Whirler Rogue (under 0), Hill Giant (4/4 under 0, Glorious Anthem), stolen Frog (blue Frog under 1)

	// Clone isolation: exiling Glorious Anthem in a clone does not affect the original.
	clone := g.Clone()
	engine.ExilePermanent(clone, permanentNamed(clone, 0, "Glorious Anthem"))

	mustCastWith(t, g, 0, "Leave Probe", engine.CastChoices{})
	passAll(t, g)
	// Left so far in g:
	// - bears (green Bear, under 0, sacrificed)
	// - thopter (token, under 0, destroyed)
	// - thopter2 (token, under 0, bounced)
	// - watcher (under 0, exiled)
	// - Whirler Rogue (under 0, destroyed by Rout)
	// - Hill Giant (4/4 under 0, destroyed by Rout)
	// - stolen (blue Frog, under 1, destroyed by Rout)
	// - Control Magic (under 1, put into graveyard unattached by SBA 704.5m)
	if total != 8 || tokens != 2 || asFrog != 1 || asBear != 1 || under0 != 6 || under1 != 2 || buffed != 1 {
		t.Errorf("total=%d tokens=%d asFrog=%d asBear=%d under0=%d under1=%d buffed=%d, want 8 2 1 1 6 2 1",
			total, tokens, asFrog, asBear, under0, under1, buffed)
	}

	// Clone should see 9 (including the exiled Glorious Anthem).
	mustCastWith(t, clone, 0, "Leave Probe", engine.CastChoices{})
	passAll(t, clone)
	if total != 9 {
		t.Errorf("PermanentsLeft in clone after exiling Glorious Anthem = %d, want 9", total)
	}

	// Next turn resets the record.
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	mustCastWith(t, g, 1, "Leave Probe", engine.CastChoices{})
	passAll(t, g)
	if total != 0 {
		t.Errorf("PermanentsLeft on the next turn = %d, want 0", total)
	}
}

// TestRule702_26d_PhasingOutIsNotLeavingTheBattlefieldAndNorIsAPhasedOutPermanentLeavingTheGame checks 702.26d, 702.26k, 800.4a, 800.4i:
// phasing out does not count as leaving the battlefield; when a player leaves the game, their phased-in permanent counts as leaving
// the battlefield while their phased-out permanent does not.
func TestRule702_26d_PhasingOutIsNotLeavingTheBattlefieldAndNorIsAPhasedOutPermanentLeavingTheGame(t *testing.T) {
	t.Parallel()

	var left int
	probe := instant("Leave Probe", model.Do(func(ctx model.Ctx) {
		left = ctx.PermanentsLeft(model.ObjectFilter{})
	}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Brokers Confluence"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: append(
			permanentsFor(0, "Plains", "Island", "Forest", "Forest", "Forest"),
			permanentsFor(1, "Grizzly Bears", "Hill Giant")...,
		),
	})
	bears := permanentNamed(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Brokers Confluence", engine.CastChoices{
		Modes:   []int{1, 1, 1},
		Targets: [][]model.Target{{model.TargetObject(bears)}, {model.TargetObject(bears)}, {model.TargetObject(bears)}},
	})
	passAll(t, g)
	if onBattlefield(g, 1, "Grizzly Bears") {
		t.Fatalf("Grizzly Bears is still phased in after Brokers Confluence")
	}
	mustCastWith(t, g, 0, "Leave Probe", engine.CastChoices{})
	passAll(t, g)
	if left != 0 {
		t.Errorf("PermanentsLeft after phasing out = %d, want 0", left)
	}

	// Player 1 loses: Hill Giant (phased in) leaves the battlefield; Grizzly Bears (phased out) does not (702.26k).
	mustLose(t, g, 1)
	mustCastWith(t, g, 0, "Leave Probe", engine.CastChoices{})
	passAll(t, g)
	if left != 1 {
		t.Errorf("PermanentsLeft after player 1 left with 1 phased-in and 1 phased-out permanent = %d, want 1", left)
	}
}

// TestRule611_3a_AStaticAbilityReadingPermanentsLeftAppliesAtOnce checks 611.3a: a static ability reading PermanentsLeft applies
// immediately when a matching permanent leaves the battlefield and ends when the next turn begins.
func TestRule611_3a_AStaticAbilityReadingPermanentsLeftAppliesAtOnce(t *testing.T) {
	t.Parallel()

	booster := model.Permanent(model.CopiableValues{
		Name: "Leave Booster", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{
					This: true,
					Where: func(v model.View, _ model.Object) bool {
						return v.PermanentsLeft(model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeLand)}) > 0
					},
				}},
				Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
			}},
		},
	})
	exile := instant("Exile One", model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, ids []model.ObjectID) {
		ctx.Exile(ids...)
	}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, booster, exile)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: permanentsFor(0, "Leave Booster", "Grizzly Bears"),
	})
	b := permanentNamed(g, 0, "Leave Booster")
	if o, _ := g.Object(b); o.Power != 1 {
		t.Fatalf("Leave Booster power before anything left = %d, want 1", o.Power)
	}

	bears := permanentNamed(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Exile One", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})
	passAll(t, g)
	if o, _ := g.Object(b); o.Power != 3 {
		t.Errorf("Leave Booster power after Grizzly Bears left = %d, want 3", o.Power)
	}

	mustPassUntil(t, g, 4, model.StepUpkeep)
	if o, _ := g.Object(b); o.Power != 1 {
		t.Errorf("Leave Booster power on the next turn = %d, want 1", o.Power)
	}
}
