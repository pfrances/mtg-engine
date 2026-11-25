package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// choosingChooser chooses what its function returns as a spell or ability resolves, and everything else as DefaultChooser does.
type choosingChooser struct {
	engine.DefaultChooser

	choose func(p engine.PlayerID, among []engine.ObjectID, mayChooseNone bool) engine.ObjectID
}

func (c choosingChooser) Choose(_ *engine.Game, p engine.PlayerID, _ engine.ObjectID, among []engine.ObjectID, mayChooseNone bool) engine.ObjectID {
	return c.choose(p, among, mayChooseNone)
}

// TestBreenaTheDemagogue checks Breena and 508.3e, 603.2c, 603.4: she triggers once for each opponent of her controller that a player attacks, whatever the number of creatures,
// who has more life than another of them; the attacking player draws a card, and her controller puts two +1/+1 counters on a creature they control, as they choose.
func TestBreenaTheDemagogue(t *testing.T) {
	t.Parallel()

	var chosen engine.ObjectID
	var asked []engine.PlayerID
	g := mustNewGameInMainPhaseWith(t, choosingChooser{choose: func(p engine.PlayerID, _ []engine.ObjectID, _ bool) engine.ObjectID {
		asked = append(asked, p)
		return chosen
	}})
	engine.PutOntoBattlefield(g, 1, "Breena, the Demagogue")
	chosen = engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.SetLife(g, 3, 30)
	var attacks []engine.Attack
	for _, defender := range []engine.PlayerID{1, 2, 2, 3} {
		attacks = append(attacks, engine.Attack{Attacker: engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), Defender: defender})
	}
	mustReachDeclareAttackers(t, g)
	hand := len(g.Hand(0))

	mustDeclareAttackers(t, g, attacks...)

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: only for player 2, who has more life than player 3", got)
	}
	passAll(g)
	if got := len(g.Hand(0)) - hand; got != 1 {
		t.Errorf("cards drawn by player 0 = %d, want 1", got)
	}
	if got := g.Power(chosen); got != 4 {
		t.Errorf("Power of the creature chosen = %d, want 4", got)
	}
	if want := []engine.PlayerID{1}; !slices.Equal(asked, want) {
		t.Errorf("players who chose = %v, want %v", asked, want)
	}
}

// TestBreenaTheDemagogueChecksHerConditionAgain checks Breena and 608.2a, 603.4: nothing happens if the opponent attacked no longer has more life than another
// as the ability resolves.
func TestBreenaTheDemagogueChecksHerConditionAgain(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	breena := engine.PutOntoBattlefield(g, 0, "Breena, the Demagogue")
	engine.SetLife(g, 3, 39)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: breena, Defender: 2})
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: her controller's attacks count too", got)
	}

	engine.SetLife(g, 2, 39)
	passAll(g)

	if got := g.Power(breena); got != 1 {
		t.Errorf("Power(Breena) = %d, want 1", got)
	}
}

// TestContaminantGrafterProliferates checks Contaminant Grafter and 603.2c: it triggers once for all the creatures its controller controls that deal combat damage at once,
// whichever players they deal it to.
func TestContaminantGrafterProliferates(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	grafter := engine.PutOntoBattlefield(g, 0, "Contaminant Grafter")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	mustAttackUnblocked(t, g, engine.Attack{Attacker: grafter, Defender: 1}, engine.Attack{Attacker: bears, Defender: 2})
	mustDealCombatDamage(t, g)

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	passAll(g)
	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2: toxic, then proliferate", got)
	}
}

// TestContaminantGrafterPutsALand checks Contaminant Grafter's corrupted ability and 608.2d, 603.4: at its controller's end step, if an opponent has three poison counters,
// they draw a card, then may put a land card from their hand onto the battlefield, and a choice of anything else is none.
func TestContaminantGrafterPutsALand(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		poison int
		choose func(among []engine.ObjectID) engine.ObjectID
		drawn  int
		lands  int
	}{
		"land": {poison: 3, choose: func(among []engine.ObjectID) engine.ObjectID { return among[0] }, drawn: 1, lands: 1},
		"none": {poison: 3, choose: func([]engine.ObjectID) engine.ObjectID { return 0 }, drawn: 1},
		"illegal": {poison: 3, choose: func(among []engine.ObjectID) engine.ObjectID {
			among[0] = 1
			return 1
		}, drawn: 1},
		"not poisoned": {poison: 2, choose: func(among []engine.ObjectID) engine.ObjectID { return among[0] }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, choosingChooser{choose: func(_ engine.PlayerID, among []engine.ObjectID, _ bool) engine.ObjectID { return test.choose(among) }})
			engine.PutOntoBattlefield(g, 0, "Contaminant Grafter")
			engine.PutInHand(g, 0, "Grizzly Bears")
			engine.GivePoisonCounters(g, 2, test.poison)
			hand := len(g.Hand(0))
			mustPassUntil(t, g, 1, engine.StepEnd)
			for len(g.Stack()) > 0 {
				passAll(g)
			}

			if got := len(g.Hand(0)) - hand + test.lands; got != test.drawn {
				t.Errorf("cards drawn = %d, want %d", got, test.drawn)
			}
			if got := len(g.Permanents(0)) - 1; got != test.lands {
				t.Errorf("lands = %d, want %d", got, test.lands)
			}
		})
	}
}

// TestMetastaticEvangelProliferates checks Metastatic Evangel, 109.2 and 111.1: it triggers as another creature card its controller controls enters,
// and not as it enters itself, nor as a token, a noncreature or another player's creature does.
func TestMetastaticEvangelProliferates(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		enter func(g *engine.Game)
		want  int
	}{
		"creature": {enter: func(g *engine.Game) {
			engine.ReturnFromExile(g, exiled(g, 0, "Grizzly Bears"))
		}, want: 1},
		"opponent's":  {enter: func(g *engine.Game) { engine.ReturnFromExile(g, exiled(g, 1, "Grizzly Bears")) }},
		"noncreature": {enter: func(g *engine.Game) { engine.ReturnFromExile(g, exiled(g, 0, "Sol Ring")) }},
		"token":       {enter: func(g *engine.Game) { engine.PutTokenOntoBattlefield(g, 0, "Grizzly Bears") }},
		"another one": {enter: func(g *engine.Game) { engine.ReturnFromExile(g, exiled(g, 0, "Metastatic Evangel")) }, want: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Metastatic Evangel")
			test.enter(g)
			g.PassPriority()

			if got := len(g.Stack()); got != test.want {
				t.Errorf("len(Stack()) = %d, want %d", got, test.want)
			}
		})
	}
}

// exiled exiles a card of the player's that is on the battlefield as the game began, and returns the object it becomes.
func exiled(g *engine.Game, p engine.PlayerID, name string) engine.ObjectID {
	engine.ExilePermanent(g, engine.PutOntoBattlefield(g, p, name))
	exile := g.Exile()
	return exile[len(exile)-1]
}

// TestVeneratedRotpriestTriggersOnSpellsOnly checks Venerated Rotpriest, 109.1 and 109.2: it doesn't trigger as a creature becomes the target of an ability,
// nor as a creature spell does.
func TestVeneratedRotpriestTriggersOnSpellsOnly(t *testing.T) {
	t.Parallel()

	pointer := testCreature("Pointer", model.WheneverThat(model.Each(func(_ model.View, e model.Proliferated) bool { return true }),
		func(model.Ctx, model.Proliferated) {}).Targeting(model.TargetSpec{Kind: model.TargetKindPermanent}))
	cfg := testConfig(t, pointer)
	g := mustNewGameFrom(t, cfg)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	engine.PutOntoBattlefield(g, 0, "Pointer")

	mustCastWithFloatingMana(t, g, 0, "Steady Progress", engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
	passAll(g)
	if got, want := names(g, g.Stack()), []string{"Pointer"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %q, want %q, targeting the Rotpriest", got, want)
	}
	passAll(g)

	bears := mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, engine.ColorGreen, engine.ColorGreen)
	g.PassPriority()
	mustCastWith(t, g, 1, "Counterspell", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(bears)}}, engine.ColorBlue, engine.ColorBlue)
	if got, want := names(g, g.Stack()), []string{"Grizzly Bears", "Counterspell"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
}

// TestVraskasFallSacrificesAtOnceThenPoisons checks Vraska's Fall and 608.2e, 603.10a: the creatures chosen are sacrificed at once,
// so that each with an ability that triggers when a creature dies sees the others die; only then do the opponents get their poison counters.
func TestVraskasFallSacrificesAtOnceThenPoisons(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Watcher", model.WheneverThat(model.Each(func(v model.View, e model.LeftZone) bool {
		return e.Dies() && v.PoisonCounters(v.You()) == 0
	}), func(ctx model.Ctx, _ model.LeftZone) { ctx.GainLife(1, ctx.You()) }))
	cfg := testConfig(t, watcher)
	cfg.Players = append(cfg.Players, cfg.Players[0])
	g := mustNewGameFrom(t, cfg)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Watcher")
	engine.PutOntoBattlefield(g, 2, "Watcher")
	mustCastWithFloatingMana(t, g, 0, "Vraska's Fall", engine.ColorBlack, engine.ColorBlack, engine.ColorBlack)

	passAll(g)

	if got := len(g.Stack()); got != 4 {
		t.Errorf("len(Stack()) = %d, want 4: each Watcher sees both die", got)
	}
	if got1, got2 := g.PoisonCounters(1), g.PoisonCounters(2); got1 != 1 || got2 != 1 {
		t.Errorf("PoisonCounters(1), PoisonCounters(2) = %d, %d, want 1, 1", got1, got2)
	}
}

// TestNornsDecreeAsksWhoIsBeingAttackedAgain checks Norn's Decree, 603.4, 506.4, 508.6: as its ability resolves, it asks again whether a player being attacked is poisoned,
// and no player is once the creature that attacked them has been removed from combat, or once they have left the game.
func TestNornsDecreeAsksWhoIsBeingAttackedAgain(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		respond func(g *engine.Game, poisonedsAttacker, other engine.ObjectID)
		want    int
	}{
		"no response":                     {respond: func(*engine.Game, engine.ObjectID, engine.ObjectID) {}, want: 1},
		"attacker of the other exiled":    {respond: func(g *engine.Game, _, other engine.ObjectID) { engine.ExilePermanent(g, other) }, want: 1},
		"attacker of the poisoned exiled": {respond: func(g *engine.Game, attacker, _ engine.ObjectID) { engine.ExilePermanent(g, attacker) }},
		"poisoned player left":            {respond: func(g *engine.Game, _, _ engine.ObjectID) { engine.SetLife(g, 2, 0) }},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 1, "Norn's Decree")
			attacker, other := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.GivePoisonCounters(g, 2, 1)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: attacker, Defender: 2}, engine.Attack{Attacker: other, Defender: 3})
			if got := len(g.Stack()); got != 1 {
				t.Fatalf("len(Stack()) = %d, want 1", got)
			}
			hand := len(g.Hand(0))

			tc.respond(g, attacker, other)
			for len(g.Stack()) > 0 {
				passRound(g)
			}

			if got := len(g.Hand(0)) - hand; got != tc.want {
				t.Errorf("cards drawn by player 0 = %d, want %d", got, tc.want)
			}
		})
	}
}
