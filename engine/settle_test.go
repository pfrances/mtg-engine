package engine_test

// The game settles as each batch of events closes, after the triggered abilities it triggers are found: what a change of control makes at once (302.6, 506.4),
// the effects that lapse (611.2b), and what is left to a player who left the game (800.4c).

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// newSettleGame starts a game of two players in which player 1 controls a creature since the game began, and plays on to player 0's first precombat main phase.
func newSettleGame(t *testing.T, creature string) (g *engine.Game, theirs model.ObjectID) {
	t.Helper()

	cfg, decks := testConfig(t, model.TreasureToken())
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g = mustNewGameFrom(t, cfg, decks)
	theirs = engine.PutOntoBattlefield(g, 1, creature)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g, theirs
}

// TestRule302_6_ACreatureControlMagicTakesCantAttackThatTurn checks 302.6, 613.1b: player 1's Grizzly Bears, on the battlefield since the game began, come under player 0's control
// as Control Magic enters, an Aura whose static ability gives control; player 0 hasn't controlled them since their turn began, so they can't attack: nothing can, and the game declares no attackers.
func TestRule302_6_ACreatureControlMagicTakesCantAttackThatTurn(t *testing.T) {
	t.Parallel()

	g, bears := newSettleGame(t, "Grizzly Bears")
	blue := model.ColorBlue
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, blue, blue, blue, blue)
	passAll(g)
	if !controls(g, 0, bears) {
		t.Fatalf("Permanents(0) = %q, want Grizzly Bears under player 0", permanentNames(g, 0))
	}
	mustReachDeclareAttackers(t, g)

	if p, ok := engine.DeclaringPlayer(g); ok {
		t.Errorf("DeclaringPlayer() = %d, true, want the game to wait on no declaration: no creature of player 0 can attack, as the Bears came under their control this turn", p)
	}
}

// TestRule611_2b_ControlMagicOnKelloggEndsItsControlEffect checks 611.2b, 302.6: Kellogg's controller, player 0, gains control of player 1's Llanowar Elves for as long as they control
// Kellogg. Player 1's Control Magic enters enchanting Kellogg, so player 0 no longer controls it and the effect ends, as its Aura does, not as a later state-based action:
// the Elves are back with player 1, who has controlled them since this turn, not before player 0's turn began, so they are summoning sick.
func TestRule611_2b_ControlMagicOnKelloggEndsItsControlEffect(t *testing.T) {
	t.Parallel()

	g, elves := newSettleGame(t, "Llanowar Elves")
	kellogg := engine.PutOntoBattlefield(g, 0, kelloggName)
	var treasures []model.ObjectID
	for range 5 {
		treasures = append(treasures, engine.PutTokenOntoBattlefield(g, 0, treasureName))
	}
	mustGainControlWithKellogg(t, g, kellogg, treasures, elves)
	controlMagic := engine.PutOntoBattlefield(g, 1, "Control Magic")

	mustAttach(t, g, controlMagic, kellogg)

	if !controls(g, 1, kellogg) || !controls(g, 1, elves) {
		t.Fatalf("Permanents(1) = %q, want Kellogg, and the Elves back with player 1 as the effect ended", permanentNames(g, 1))
	}
	g.PassPriority() // player 1 receives priority
	if err := g.TapForMana(1, elves, engine.ManaChoice{}); !errors.Is(err, engine.ErrSummoningSick) {
		t.Errorf("TapForMana(1, Llanowar Elves) error = %v, want %v: they came back under player 1's control this turn", err, engine.ErrSummoningSick)
	}
}

// TestRule603_10a_LuminousPhantomUnderKelloggsControlTriggersForItsControllerAsKelloggDies checks 603.10a, 603.3a, 611.2b: player 0's Kellogg gains control of player 1's Luminous Phantom,
// "Whenever another creature you control leaves the battlefield, you gain 1 life". As Kellogg dies, the Phantom looks back at the battlefield immediately before the event,
// where player 0 controlled it and Kellogg, so player 0 gains 1 life; the effect that gave it lapses after, and the Phantom goes back to player 1.
func TestRule603_10a_LuminousPhantomUnderKelloggsControlTriggersForItsControllerAsKelloggDies(t *testing.T) {
	t.Parallel()

	g, _ := newSettleGame(t, "Grizzly Bears")
	kellogg := engine.PutOntoBattlefield(g, 0, kelloggName)
	var treasures []model.ObjectID
	for range 5 {
		treasures = append(treasures, engine.PutTokenOntoBattlefield(g, 0, treasureName))
	}
	phantom := engine.PutOntoBattlefield(g, 1, "Lunarch Veteran")
	if got := engine.TransformPermanent(g, phantom); len(got) != 1 {
		t.Fatalf("Transform(Lunarch Veteran) = %v, want it transformed to Luminous Phantom", got)
	}
	engine.PutInHand(g, 0, "Heartless Act")
	mustGainControlWithKellogg(t, g, kellogg, treasures, phantom)

	destroyWithHeartlessAct(t, g, kellogg)
	mustResolveStack(t, g)

	if !controls(g, 1, phantom) {
		t.Errorf("Permanents(1) = %q, want Luminous Phantom back with player 1", permanentNames(g, 1))
	}
	if got0, got1 := g.Life(0), g.Life(1); got0 != 41 || got1 != 40 {
		t.Errorf("Life(0), Life(1) = %d, %d, want 41, 40: the Phantom triggered for the player who controlled it as Kellogg left", got0, got1)
	}
}

// TestRule611_2b_AnEffectEndsBeforeTheChangeOfControlItLeavesBehindIsNoted checks 611.2b, 302.6: player 1's effect gives them player 0's Grizzly Bears for as long as there is
// a Hill Giant, and Control Magic, newer, gives the Bears back to player 0. Control Magic and the Hill Giant leave at the same time: the effect has ended as the game notes who
// controls the Bears, so player 0 has controlled them all along and can attack with them.
func TestRule611_2b_AnEffectEndsBeforeTheChangeOfControlItLeavesBehindIsNoted(t *testing.T) {
	t.Parallel()

	g, giant := newSettleGame(t, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.Create(g, bears, 1, model.ForAsLongAs(func(v model.View) bool {
		return len(v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})) > 1
	}), model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.GainControl{}}})
	magic := engine.PutOntoBattlefield(g, 0, "Control Magic")
	mustAttach(t, g, magic, bears)
	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	engine.Simultaneously(g, func() {
		engine.PutIntoGraveyard(g, magic)
		engine.PutIntoGraveyard(g, giant)
	})

	mustReachDeclareAttackers(t, g)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Errorf("DeclareAttackers(Grizzly Bears) returned unexpected error: %v", err)
	}
}

// TestRule603_10a_AnEquipmentSeesTheCreatureExiledAsAPlayerWhoLeftKeepsItLeave checks 603.10a, 701.3d, 800.4c: player 0's Grizzly Bears entered under player 2, who has left,
// and player 1 controls them until end of turn. As that effect ends they are exiled, and the Equipment on them, which triggers as the equipped creature leaves the battlefield,
// looks back and triggers before it becomes unattached.
func TestRule603_10a_AnEquipmentSeesTheCreatureExiledAsAPlayerWhoLeftKeepsItLeave(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	bears := engine.PutOntoBattlefieldOwnedBy(g, 0, 2, "Grizzly Bears")
	engine.Create(g, bears, 1, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.GainControl{}}})
	equipped := model.A(model.ObjectFilter{AttachedToSource: true})
	watcher := engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
		Name: "Departure Watcher", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf(model.SubtypeEquipment),
		Abilities: []model.Ability{model.Whenever(model.LeavesTheBattlefield(equipped), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
	}))
	mustAttach(t, g, watcher, bears)
	engine.SetLife(g, 2, 0)
	g.PassPriority() // player 2 loses and leaves
	before := g.Life(0)

	mustPassUntil(t, g, 2, model.StepUpkeep) // the effect ended in the cleanup step of turn 1

	if got := g.Life(0); got != before+1 {
		t.Errorf("Life(0) = %d, want %d: the Equipment saw the creature it was attached to leave", got, before+1)
	}
	if got := names(g, g.Exile()); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Exile() = %q, want Grizzly Bears, exiled as their controller has left the game", got)
	}
	if got := g.AttachedTo(watcher); got != 0 {
		t.Errorf("AttachedTo(Departure Watcher) = %d, want 0: the creature it was attached to left", got)
	}
}
