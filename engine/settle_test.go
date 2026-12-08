package engine_test

// The game settles as each batch of events closes, after the triggered abilities it triggers are found: what a change of control makes at once (302.6, 506.4),
// the effects that lapse (611.2b), and what is left to a player who left the game (800.4c).

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// newSettleGame starts a game of n players in which player 1 controls a creature since the game began, and plays on to player 0's first precombat main phase.
func newSettleGame(t *testing.T, n int, creature string) (g *engine.Game, theirs engine.ObjectID) {
	t.Helper()

	cfg := testConfig(t, model.TreasureToken())
	cfg.Players = make([]engine.PlayerConfig, n)
	for p := range cfg.Players {
		cfg.Players[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g = mustNewGameFrom(t, cfg)
	theirs = engine.PutOntoBattlefield(g, 1, creature)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	return g, theirs
}

// TestRule302_6_ACreatureControlMagicTakesCantAttackThatTurn checks 302.6, 613.1b: player 1's Grizzly Bears, on the battlefield since the game began, come under player 0's control
// as Control Magic enters, an Aura whose static ability gives control; player 0 hasn't controlled them since their turn began, so they can't attack: nothing can, and the game declares no attackers.
func TestRule302_6_ACreatureControlMagicTakesCantAttackThatTurn(t *testing.T) {
	t.Parallel()

	g, bears := newSettleGame(t, 2, "Grizzly Bears")
	blue := engine.ColorBlue
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, blue, blue, blue, blue)
	passAll(g)
	if !controls(g, 0, bears) {
		t.Fatalf("Permanents(0) = %q, want Grizzly Bears under player 0", permanentNames(g, 0))
	}
	mustReachDeclareAttackers(t, g)

	if p, ok := g.DeclaringPlayer(); ok {
		t.Errorf("DeclaringPlayer() = %d, true, want the game to wait on no declaration: no creature of player 0 can attack, as the Bears came under their control this turn", p)
	}
}

// TestRule611_2b_ControlMagicOnKelloggEndsItsControlEffect checks 611.2b, 302.6: Kellogg's controller, player 0, gains control of player 1's Llanowar Elves for as long as they control
// Kellogg. Player 1's Control Magic enters enchanting Kellogg, so player 0 no longer controls it and the effect ends, as its Aura does, not as a later state-based action:
// the Elves are back with player 1, who has controlled them since this turn, not before player 0's turn began, so they are summoning sick.
func TestRule611_2b_ControlMagicOnKelloggEndsItsControlEffect(t *testing.T) {
	t.Parallel()

	g, elves := newSettleGame(t, 2, "Llanowar Elves")
	kellogg := engine.PutOntoBattlefield(g, 0, kelloggName)
	var treasures []engine.ObjectID
	for range 5 {
		treasures = append(treasures, engine.PutTokenOntoBattlefield(g, 0, treasureName))
	}
	mustStealWithKellogg(t, g, kellogg, treasures, elves)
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

// TestRule603_10a_LuminousPhantomStolenByKelloggTriggersForItsThiefAsKelloggDies checks 603.10a, 603.3a, 611.2b: player 0's Kellogg gains control of player 1's Luminous Phantom,
// "Whenever another creature you control leaves the battlefield, you gain 1 life". As Kellogg dies, the Phantom looks back at the battlefield immediately before the event,
// where player 0 controlled it and Kellogg, so player 0 gains 1 life; the effect that gave it lapses after, and the Phantom goes back to player 1.
func TestRule603_10a_LuminousPhantomStolenByKelloggTriggersForItsThiefAsKelloggDies(t *testing.T) {
	t.Parallel()

	g, _ := newSettleGame(t, 2, "Grizzly Bears")
	kellogg := engine.PutOntoBattlefield(g, 0, kelloggName)
	var treasures []engine.ObjectID
	for range 5 {
		treasures = append(treasures, engine.PutTokenOntoBattlefield(g, 0, treasureName))
	}
	phantom := engine.PutOntoBattlefield(g, 1, "Lunarch Veteran")
	if got := engine.TransformPermanent(g, phantom); len(got) != 1 {
		t.Fatalf("Transform(Lunarch Veteran) = %v, want it transformed to Luminous Phantom", got)
	}
	engine.PutInHand(g, 0, "Heartless Act")
	mustStealWithKellogg(t, g, kellogg, treasures, phantom)

	killWithHeartlessAct(t, g, kellogg)
	mustResolveStack(t, g)

	if !controls(g, 1, phantom) {
		t.Errorf("Permanents(1) = %q, want Luminous Phantom back with player 1", permanentNames(g, 1))
	}
	if got0, got1 := g.Life(0), g.Life(1); got0 != 41 || got1 != 40 {
		t.Errorf("Life(0), Life(1) = %d, %d, want 41, 40: the Phantom triggered for the player who controlled it as Kellogg left", got0, got1)
	}
}
