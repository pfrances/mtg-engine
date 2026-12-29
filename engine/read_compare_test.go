package engine_test

import (
	"reflect"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSnapshotsAnswerAsTheReadsTheyReplace checks the fields of engine.Object and engine.Player against the reads of engine.Game they replace (#265),
// on every object the game has had and every player, in a game with a permanent attached, one with counters and damage, an ability and a modal spell on the stack,
// objects that have ceased to exist, permanents phased out and a player who has left with one of them.
// Four reads answer otherwise than the field, each about a phased-out permanent or an object that has ceased to exist:
//   - AttachedTo is 0 for both, which are attached to nothing (702.26b), where the field keeps the last host;
//   - IsPhasedOut is false for a permanent that left the game phased out (702.26k), where the field keeps true;
//   - IsTapped has no answer off the battlefield, a phased-out permanent included, where the field keeps the status;
//   - Controller reads a phased-out permanent apart from the player it phases in under (702.26d), whom the field names.
func TestSnapshotsAnswerAsTheReadsTheyReplace(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	drana := engine.PutOntoBattlefield(g, 0, "Drana, Kalastria Bloodchief")
	engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	birds := engine.PutOntoBattlefield(g, 0, "Birds of Paradise")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	for _, host := range []model.ObjectID{bears, giant} {
		mustAttach(t, g, engine.PutOntoBattlefield(g, 0, "Control Magic"), host)
	}
	engine.PutCounters(g, giant, model.CounterKindPlusOnePlusOne, 2)
	engine.MarkDamage(g, giant, 1)
	engine.SetLife(g, 1, 13)
	engine.GivePoisonCounters(g, 1, 1)
	engine.AddMana(g, 2, model.ColorRed)
	mustCompareSnapshots(t, g)

	if err := g.TapForMana(0, birds, engine.ManaChoice{Color: model.ColorBlack}); err != nil {
		t.Fatalf("TapForMana(0, Birds of Paradise, black) returned unexpected error: %v", err)
	}
	engine.AddMana(g, 0, model.ColorBlack)
	engine.AddMana(g, 0, model.ColorColorless)
	if err := g.ActivateAbility(0, drana, dranasAbility, engine.CastChoices{X: 1, Targets: oneEach(model.TargetObject(birds))}); err != nil {
		t.Fatalf("ActivateAbility(0, Drana, X 1 at Birds of Paradise) returned unexpected error: %v", err)
	}
	mustCompareSnapshots(t, g)
	passAll(g) // the ability resolves, the Birds die and the Cutthroat's ability goes on the stack
	mustCompareSnapshots(t, g)
	resolveStack(t, g)

	mustPhaseOut(t, g, bears)
	mustPhaseOut(t, g, giant)
	mustCompareSnapshots(t, g)
	mustCastWith(t, g, 0, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, 0}},
		model.ColorColorless, model.ColorColorless, model.ColorGreen, model.ColorWhite, model.ColorBlue)
	mustCompareSnapshots(t, g)
	resolveStack(t, g)
	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}
	mustCompareSnapshots(t, g)
}

// mustCompareSnapshots compares the snapshot of every object the game has had, and of every player, with the reads they replace.
func mustCompareSnapshots(t *testing.T, g *engine.Game) {
	t.Helper()

	id := model.ObjectID(1)
	for o, ok := g.Object(id); ok; o, ok = g.Object(id) {
		compareObject(t, g, o)
		id++
	}
	for p := range model.PlayerID(g.PlayerCount()) {
		comparePlayer(t, g, mustPlayer(t, g, p))
	}
}

// compareObject compares the snapshot of an object with the reads of the game that answer about it, with the exceptions [TestSnapshotsAnswerAsTheReadsTheyReplace] tells.
func compareObject(t *testing.T, g *engine.Game, o engine.Object) {
	t.Helper()

	attachedTo := o.AttachedTo
	if o.PhasedOut || o.CeasedToExist {
		attachedTo = 0
	}
	onBattlefield := o.Zone == model.ZoneBattlefield && !o.PhasedOut && !o.CeasedToExist
	controller, _ := g.Controller(o.ID)
	if o.PhasedOut && !o.CeasedToExist {
		controller = o.Controller
	}
	countersSame := true
	for kind := range model.CounterKind(100) { // every kind there is, and more
		countersSame = countersSame && o.Counters.Of(kind) == g.Counters(o.ID, kind)
	}
	tapped, ok := g.IsTapped(o.ID)
	for field, same := range map[string]bool{
		"Name":       o.Name == g.Name(o.ID),
		"Power":      o.Power == g.Power(o.ID),
		"Toughness":  o.Toughness == g.Toughness(o.ID),
		"Damage":     o.Damage == g.Damage(o.ID),
		"Controller": o.Controller == controller,
		"AttachedTo": g.AttachedTo(o.ID) == attachedTo,
		"PhasedOut":  g.IsPhasedOut(o.ID) == (o.PhasedOut && !o.CeasedToExist),
		"Tapped":     ok == onBattlefield && tapped == (o.Tapped && onBattlefield),
		"Source":     o.Source == g.Source(o.ID),
		"Modes":      slices.Equal(o.Modes, g.Modes(o.ID)),
		"Targets":    slices.Equal(o.Targets, g.Targets(o.ID)),
		"Causes":     reflect.DeepEqual(o.Causes, g.Causes(o.ID)),
		"Counters":   countersSame,
	} {
		if !same {
			t.Errorf("Object(%d, %s): %s differs from the read it replaces (phased out %t, ceased to exist %t)", o.ID, o.Name, field, o.PhasedOut, o.CeasedToExist)
		}
	}
}

// comparePlayer compares the snapshot of a player with the reads of the game that answer about them.
func comparePlayer(t *testing.T, g *engine.Game, p engine.Player) {
	t.Helper()

	var pool model.Mana
	for c := range pool {
		pool[c] = g.ManaInPool(p.ID, model.Color(c))
	}
	if p.Life != g.Life(p.ID) || p.Lost != g.HasLost(p.ID) || p.ManaPool != pool || p.Counters.Of(model.CounterKindPoison) != g.PoisonCounters(p.ID) {
		t.Errorf("Player(%d) = %+v, want life %d, lost %t, pool %v, %d poison counters", p.ID, p, g.Life(p.ID), g.HasLost(p.ID), pool, g.PoisonCounters(p.ID))
	}
}
