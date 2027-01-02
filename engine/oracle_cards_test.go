package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestBreenaTheDemagogue checks Breena and 508.3e, 603.2c, 603.4: she triggers once for each opponent of her controller that a player attacks, whatever the number of creatures,
// who has more life than another of them; the attacking player draws a card, and her controller puts two +1/+1 counters on a creature they control, as they choose.
func TestBreenaTheDemagogue(t *testing.T) {
	t.Parallel()

	var chosen model.ObjectID
	var asked []model.PlayerID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		asked = append(asked, c.Player)
		return indexes(c, chosen)
	}})
	engine.PutOntoBattlefield(g, 1, "Breena, the Demagogue")
	chosen = engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.SetLife(g, 3, 30)
	var attacks []model.Attack
	for _, defender := range []model.PlayerID{1, 2, 2, 3} {
		attacks = append(attacks, model.Attack{Attacker: engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), Defender: defender})
	}
	mustReachDeclareAttackers(t, g)
	hand := len(g.Hand(0))

	mustDeclareAttackers(t, g, attacks...)

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: only for player 2, who has more life than player 3", got)
	}
	passAll(t, g)
	if got := len(g.Hand(0)) - hand; got != 1 {
		t.Errorf("cards drawn by player 0 = %d, want 1", got)
	}
	if got := g.Power(chosen); got != 4 {
		t.Errorf("Power of the creature chosen = %d, want 4", got)
	}
	if want := []model.PlayerID{1}; !slices.Equal(asked, want) {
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
	mustDeclareAttackers(t, g, model.Attack{Attacker: breena, Defender: 2})
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: her controller's attacks count too", got)
	}

	engine.SetLife(g, 2, 39)
	passAll(t, g)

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

	mustAttackUnblocked(t, g, model.Attack{Attacker: grafter, Defender: 1}, model.Attack{Attacker: bears, Defender: 2})
	mustDealCombatDamage(t, g)

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	passAll(t, g)
	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2: toxic, then proliferate", got)
	}
}

// TestContaminantGrafterPutsALand checks Contaminant Grafter's corrupted ability and 608.2d, 603.4: at its controller's end step, if an opponent has three poison counters,
// they draw a card, then may put a land card from their hand onto the battlefield, and changing the options they are given changes nothing.
func TestContaminantGrafterPutsALand(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		poison int
		choose func(c choices.Choice) []int
		drawn  int
		lands  int
	}{
		"land": {poison: 3, choose: func(choices.Choice) []int { return []int{0} }, drawn: 1, lands: 1},
		"none": {poison: 3, choose: func(choices.Choice) []int { return []int{} }, drawn: 1},
		"options changed": {poison: 3, choose: func(c choices.Choice) []int {
			c.Options[0].Object = 1
			return []int{0}
		}, drawn: 1, lands: 1},
		"not poisoned": {poison: 2, choose: func(choices.Choice) []int { return []int{0} }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int { return test.choose(c) }})
			engine.PutOntoBattlefield(g, 0, "Contaminant Grafter")
			engine.PutInHand(g, 0, "Grizzly Bears")
			engine.GivePoisonCounters(g, 2, test.poison)
			hand := len(g.Hand(0))
			mustPassUntil(t, g, 1, model.StepEnd)
			for len(g.Stack()) > 0 {
				passAll(t, g)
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
		"token":       {enter: func(g *engine.Game) { engine.PutTokenCopyOntoBattlefield(g, 0, "Grizzly Bears") }},
		"another one": {enter: func(g *engine.Game) { engine.ReturnFromExile(g, exiled(g, 0, "Metastatic Evangel")) }, want: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Metastatic Evangel")
			test.enter(g)
			mustPass(t, g, 0)

			if got := len(g.Stack()); got != test.want {
				t.Errorf("len(Stack()) = %d, want %d", got, test.want)
			}
		})
	}
}

// exiled exiles a card of the player's that is on the battlefield as the game began, and returns the object it becomes.
func exiled(g *engine.Game, p model.PlayerID, name string) model.ObjectID {
	engine.ExilePermanent(g, engine.PutOntoBattlefield(g, p, name))
	exile := g.Exile()
	return exile[len(exile)-1]
}

// TestVeneratedRotpriestTriggersOnSpellsOnly checks Venerated Rotpriest, 109.1 and 109.2: it doesn't trigger as a creature becomes the target of an ability,
// nor as a creature spell does.
func TestVeneratedRotpriestTriggersOnSpellsOnly(t *testing.T) {
	t.Parallel()

	pointer := testCreature("Pointer", model.Whenever(model.Each(func(model.View, model.Proliferated) bool { return true }),
		model.On(model.TargetPermanent(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {})))
	cfg, decks := testConfig(t, pointer)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	engine.PutOntoBattlefield(g, 0, "Pointer")

	mustCastWithManaInPool(t, g, 0, "Steady Progress", model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g)
	if got, want := names(g, g.Stack()), []string{"Pointer"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %q, want %q, targeting the Rotpriest", got, want)
	}
	passAll(t, g)

	bears := mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, model.ColorGreen, model.ColorGreen)
	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Counterspell", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorBlue, model.ColorBlue)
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
	}), model.DoThat(

		func(ctx model.Ctx, _ model.LeftZone) { ctx.GainLife(1, ctx.You()) })))
	cfg, decks := testConfig(t, watcher)
	decks = append(decks, decks[0])
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Watcher")
	engine.PutOntoBattlefield(g, 2, "Watcher")
	mustCastWithManaInPool(t, g, 0, "Vraska's Fall", model.ColorBlack, model.ColorBlack, model.ColorBlack)

	passAll(t, g)

	if got := len(g.Stack()); got != 4 {
		t.Errorf("len(Stack()) = %d, want 4: each Watcher sees both die", got)
	}
	if got1, got2 := g.PoisonCounters(1), g.PoisonCounters(2); got1 != 1 || got2 != 1 {
		t.Errorf("PoisonCounters(1), PoisonCounters(2) = %d, %d, want 1, 1", got1, got2)
	}
}

// TestElegyAcolyteTriggersOnceForEachPlayerDealtDamage checks Elegy Acolyte and 603.2c: "whenever one or more creatures you control deal combat damage to a player"
// triggers once for each player dealt combat damage, for all the creatures that deal it to them at once.
func TestElegyAcolyteTriggersOnceForEachPlayerDealtDamage(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Elegy Acolyte")
	var attacks []model.Attack
	for _, defender := range []model.PlayerID{1, 1, 2} {
		attacks = append(attacks, model.Attack{Attacker: engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), Defender: defender})
	}
	hand, life := len(g.Hand(0)), g.Life(0)

	mustAttackUnblocked(t, g, attacks...)
	mustDealCombatDamage(t, g)

	if got := len(g.Stack()); got != 2 {
		t.Fatalf("len(Stack()) = %d, want 2: one for each player dealt damage", got)
	}
	passAll(t, g)
	passAll(t, g)
	if got := len(g.Hand(0)); got != hand+2 {
		t.Errorf("len(Hand(0)) = %d, want %d", got, hand+2)
	}
	if got := g.Life(0); got != life-2 {
		t.Errorf("Life(0) = %d, want %d", got, life-2)
	}
}

// TestVengefulTownsfolkTriggersOnceForAllTheCreaturesThatDie checks Vengeful Townsfolk and 603.2c, 603.10a: "whenever one or more other creatures you control die"
// triggers once for all those that die at once, as Zulaport Cutthroat's "whenever this creature or another creature you control dies" triggers for each of them,
// both looking back at what died with them.
func TestVengefulTownsfolkTriggersOnceForAllTheCreaturesThatDie(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	for _, name := range []string{"Vengeful Townsfolk", "Zulaport Cutthroat", "Grizzly Bears", "Grizzly Bears"} {
		engine.PutOntoBattlefield(g, 0, name)
	}
	engine.PutInHand(g, 0, "Rout")
	for range 5 {
		engine.AddMana(g, 0, model.ColorWhite)
	}

	mustCast(t, g, 0, "Rout")
	passAll(t, g)

	if got := len(g.Stack()); got != 5 {
		t.Errorf("len(Stack()) = %d, want 5: Vengeful Townsfolk once, Zulaport Cutthroat once for each of the four creatures", got)
	}
}

// TestLilianaTheLastHopeMinusTwoMillsTwoCardsAndMayReturnACreatureCardToHand checks Liliana, the Last Hope's −2 and 701.17a, 606.4: it mills two cards, and its controller may return a creature card
// of their graveyard to their hand, the Grizzly Bears it milled.
func TestLilianaTheLastHopeMinusTwoMillsTwoCardsAndMayReturnACreatureCardToHand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionReturnToHand {
			return nil
		}
		return indexes(c, v.Graveyard(0)...)[:1]
	}})
	engine.PutOnTopOfLibrary(g, 0, "Sol Ring", "Grizzly Bears")
	walker := putWalker(g, 0, "Liliana, the Last Hope", 3)
	library := g.LibrarySize(0)

	if err := g.ActivateAbility(0, walker, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Liliana, -2) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if got := library - g.LibrarySize(0); got != 2 {
		t.Errorf("cards milled from player 0's library = %d, want 2", got)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q: the Grizzly Bears went back to hand", got, want)
	}
	if !slices.Contains(names(g, g.Hand(0)), "Grizzly Bears") {
		t.Errorf("Hand(0) = %q, want the Grizzly Bears that was milled", names(g, g.Hand(0)))
	}
	if got := g.Counters(walker, model.CounterKindLoyalty); got != 1 {
		t.Errorf("loyalty counters on Liliana = %d, want 1", got)
	}
}
