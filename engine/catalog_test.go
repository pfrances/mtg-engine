package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestPhyrexianArenaDrawsAndLosesLifeInItsControllersUpkeep checks Phyrexian Arena: at the beginning of its controller's upkeep (603.2b), they draw a card and lose 1 life;
// it doesn't trigger in another player's upkeep.
func TestPhyrexianArenaDrawsAndLosesLifeInItsControllersUpkeep(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)
	engine.PutOntoBattlefield(g, 0, "Phyrexian Arena")
	mustPassUntil(t, g, 5, model.StepUpkeep)
	hand := len(g.Hand(0))

	passAll(t, g) // the ability resolves

	if got := g.Life(0); got != 39 {
		t.Errorf("Life(0) = %d, want 39: the ability triggered in player 0's upkeep only", got)
	}
	if got, want := len(g.Hand(0)), hand+1; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d", got, want)
	}
}

// TestInfectiousBiteHasACreatureYouControlDealDamageAndPoisonsEachOpponent checks Infectious Bite: the targeted creature its caster controls, Glistener Elf,
// deals damage equal to its power to the targeted creature they don't control, Grizzly Bears, as -1/-1 counters since the Elf has infect (120.3d);
// then each opponent gets a poison counter.
func TestInfectiousBiteHasACreatureYouControlDealDamageAndPoisonsEachOpponent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: oneEach(model.TargetObject(elf), model.TargetObject(bears))}, model.ColorGreen, model.ColorGreen)
	passAll(t, g)

	if got := g.Counters(bears, model.CounterKindMinusOneMinusOne); got != 1 {
		t.Errorf("Counters(Grizzly Bears, -1/-1) = %d, want 1", got)
	}
	if got := g.Damage(elf); got != 0 {
		t.Errorf("Damage(Glistener Elf) = %d, want 0: it doesn't fight", got)
	}
	for p := range model.PlayerID(4) {
		want := 1
		if p == 0 {
			want = 0
		}
		if got := g.PoisonCounters(p); got != want {
			t.Errorf("PoisonCounters(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule608_2b_SpellWithOneOfTwoTargetsIllegalStillResolves checks 608.2b on Infectious Bite: once the creature it would damage has left the battlefield,
// one of its two targets is still legal, so it resolves, but deals no damage, which needs both; each opponent still gets a poison counter.
func TestRule608_2b_SpellWithOneOfTwoTargetsIllegalStillResolves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: oneEach(model.TargetObject(elf), model.TargetObject(bears))}, model.ColorGreen, model.ColorGreen)
	engine.ExilePermanent(g, bears)

	passAll(t, g)

	if got := g.PoisonCounters(1); got != 1 {
		t.Errorf("PoisonCounters(1) = %d, want 1", got)
	}
	if got := g.Damage(elf); got != 0 {
		t.Errorf("Damage(Glistener Elf) = %d, want 0", got)
	}
}

// TestAssassinsTrophyDestroysAndCompensatesWithABasicLand checks Assassin's Trophy: it destroys its target, a permanent an opponent controls,
// putting it into its owner's graveyard (701.8a); its controller then searches for a basic land card and puts it onto the battlefield untapped.
func TestAssassinsTrophyDestroysAndCompensatesWithABasicLand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")

	mustCastWith(t, g, 0, "Assassin's Trophy", engine.CastChoices{Targets: oneEach(model.TargetObject(ring))}, model.ColorBlack, model.ColorGreen)
	passAll(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	lands := g.Permanents(1)
	if got, want := names(g, lands), []string{"Island"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(1) = %q, want %q", got, want)
	}
	if tapped, _ := g.IsTapped(lands[0]); tapped {
		t.Errorf("IsTapped(Island) = true, want false")
	}
}

// TestAssassinsTrophyCantTargetYourOwnPermanent checks Assassin's Trophy's target restriction (115.1): a permanent an opponent controls.
func TestAssassinsTrophyCantTargetYourOwnPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := model.TargetObject(engine.PutOntoBattlefield(g, 0, "Sol Ring"))
	id := engine.PutInHand(g, 0, "Assassin's Trophy")[0]
	engine.AddMana(g, 0, model.ColorBlack)
	engine.AddMana(g, 0, model.ColorGreen)

	if err := g.CastSpell(0, id, engine.CastChoices{Targets: oneEach(ring)}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(0, Assassin's Trophy, its own Sol Ring) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
}

// TestAnguishedUnmakingExilesANonlandPermanentAndCostsLife checks Anguished Unmaking: cast for {1}{W}{B}, it exiles its target, a nonland permanent, then its caster loses 3 life;
// a land can't be its target (115.1).
func TestAnguishedUnmakingExilesANonlandPermanentAndCostsLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	island := engine.PutOntoBattlefield(g, 1, "Island")
	id := engine.PutInHand(g, 0, "Anguished Unmaking")[0]
	for _, c := range []model.Color{model.ColorColorless, model.ColorWhite, model.ColorBlack} {
		engine.AddMana(g, 0, c)
	}

	if err := g.CastSpell(0, id, engine.CastChoices{Targets: oneEach(model.TargetObject(island))}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(0, Anguished Unmaking, Island) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
	if err := g.CastSpell(0, id, engine.CastChoices{Targets: oneEach(model.TargetObject(ring))}); err != nil {
		t.Fatalf("CastSpell(0, Anguished Unmaking, Sol Ring) returned unexpected error: %v", err)
	}
	if got := manaInPool(g); got != (model.Mana{}) {
		t.Errorf("manaInPool(g) after casting with {C}{W}{B} = %v, want it empty: the cost is {1}{W}{B}", got)
	}
	passAll(t, g)

	if got, want := names(g, g.Exile()), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	if got := g.Life(0); got != 37 {
		t.Errorf("Life(0) = %d, want 37", got)
	}
}

// TestCorruptedResolveCountersOnlyAPoisonedPlayersSpell checks Corrupted Resolve, whose effect is custom: it counters its target spell only if that spell's controller
// is poisoned, having one or more poison counters (122.1f), and does nothing else.
func TestCorruptedResolveCountersOnlyAPoisonedPlayersSpell(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		poison    int // player 0's poison counters as they cast Sol Ring
		countered bool
	}{
		{name: "poisoned", poison: 1, countered: true},
		{name: "not_poisoned", poison: 0, countered: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.GivePoisonCounters(g, 0, tc.poison)
			ring := mustCastWith(t, g, 0, "Sol Ring", engine.CastChoices{}, model.ColorColorless)
			mustPass(t, g, 0)
			mustCastWith(t, g, 1, "Corrupted Resolve", engine.CastChoices{Targets: oneEach(model.TargetObject(ring))}, model.ColorBlue, model.ColorBlue)

			passAll(t, g) // Corrupted Resolve resolves

			if got := slices.Contains(names(g, g.Graveyard(0)), "Sol Ring"); got != tc.countered {
				t.Errorf("Sol Ring in Graveyard(0) = %t, want %t", got, tc.countered)
			}
			if got, want := g.PoisonCounters(0), tc.poison; got != want {
				t.Errorf("PoisonCounters(0) = %d, want %d: Corrupted Resolve doesn't proliferate", got, want)
			}
		})
	}
}

// TestIchorRatsPoisonsEachPlayerAsItEnters checks Ichor Rats: as it enters the battlefield, its "when it enters" ability triggers (603.6a),
// and every player, its controller included, gets a poison counter.
func TestIchorRatsPoisonsEachPlayerAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Ichor Rats") // already on the battlefield, so it doesn't trigger
	mustCastWithManaInPool(t, g, 0, "Ichor Rats", model.ColorBlack, model.ColorBlack, model.ColorBlack)

	passAll(t, g) // Ichor Rats resolves, and its ability triggers
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want Ichor Rats' ability alone", got)
	}
	passAll(t, g)

	for p := range model.PlayerID(4) {
		if got := g.PoisonCounters(p); got != 1 {
			t.Errorf("PoisonCounters(%d) = %d, want 1", p, got)
		}
	}
}

// TestEvolutionSageProliferatesWhenALandYouControlEnters checks Evolution Sage's landfall ability (603.6a): a land its controller controls entering triggers it,
// and it proliferates; neither Evolution Sage itself entering nor a land another player controls entering triggers it.
func TestEvolutionSageProliferatesWhenALandYouControlEnters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.GivePoisonCounters(g, 1, 1)
	mustCastWithManaInPool(t, g, 0, "Evolution Sage", model.ColorGreen, model.ColorGreen, model.ColorGreen)
	passAll(t, g) // Evolution Sage resolves
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Fatalf("Stack() after Evolution Sage entered = %q, want empty", got)
	}

	mustPlayIsland(t, g)
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) after playing an Island = %d, want 1", got)
	}
	passAll(t, g)

	if got := g.PoisonCounters(1); got != 2 {
		t.Fatalf("PoisonCounters(1) = %d, want 2", got)
	}

	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	mustCastWith(t, g, 0, "Assassin's Trophy", engine.CastChoices{Targets: oneEach(model.TargetObject(ring))}, model.ColorBlack, model.ColorGreen)
	passAll(t, g) // player 1 puts an Island onto the battlefield
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after a land player 1 controls entered = %q, want empty", got)
	}
}

// TestFluxChannelerProliferatesWhenItsControllerCastsANoncreatureSpell checks Flux Channeler: its controller casting a noncreature spell triggers it (601.2i, 603.2),
// so its ability goes on the stack above that spell; their casting a creature spell, or another player casting a noncreature spell, doesn't.
func TestFluxChannelerProliferatesWhenItsControllerCastsANoncreatureSpell(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Flux Channeler")

	mustCastWithManaInPool(t, g, 0, "Grizzly Bears", model.ColorGreen, model.ColorGreen)
	if got, want := names(g, g.Stack()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() after casting Grizzly Bears = %q, want %q", got, want)
	}
	passAll(t, g)
	mustCastWithManaInPool(t, g, 0, "Sol Ring", model.ColorColorless)
	if got, want := names(g, g.Stack()), []string{"Sol Ring", "Flux Channeler"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() after casting Sol Ring = %q, want %q", got, want)
	}
	mustPass(t, g, 0)
	mustCastWithManaInPool(t, g, 1, "Steady Progress", model.ColorBlue, model.ColorBlue, model.ColorBlue)
	if got, want := names(g, g.Stack()), []string{"Sol Ring", "Flux Channeler", "Steady Progress"}; !slices.Equal(got, want) {
		t.Errorf("Stack() after player 1 cast Steady Progress = %q, want %q", got, want)
	}
}

// TestInexorableTideProliferatesWhenItsControllerCastsAnySpell checks Inexorable Tide: its controller casting a spell, even a creature spell, triggers it (601.2i, 603.2).
func TestInexorableTideProliferatesWhenItsControllerCastsAnySpell(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Inexorable Tide")
	engine.GivePoisonCounters(g, 2, 1)

	mustCastWithManaInPool(t, g, 0, "Grizzly Bears", model.ColorGreen, model.ColorGreen)
	passAll(t, g) // the ability resolves

	if got := g.PoisonCounters(2); got != 2 {
		t.Errorf("PoisonCounters(2) = %d, want 2", got)
	}
}

// TestCollectiveUnconsciousDrawsACardForEachCreatureYouControl checks Collective Unconscious: its caster draws a card for each creature they control,
// counted as it resolves (608.2h): not the creatures other players control, nor their noncreature permanents.
func TestCollectiveUnconsciousDrawsACardForEachCreatureYouControl(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Llanowar Elves")
	engine.PutOntoBattlefield(g, 0, "Sol Ring")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	hand := len(g.Hand(0))

	mustCastWithManaInPool(t, g, 0, "Collective Unconscious", model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorGreen, model.ColorGreen)
	passAll(t, g)

	if got, want := len(g.Hand(0)), hand+2; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d", got, want)
	}
}

// TestCollectiveUnconsciousCostsFourAndTwoGreen checks Collective Unconscious' cost, {4}{G}{G} (601.2h): five mana don't pay for it, nor do six with one green, and {C}{C}{C}{C}{G}{G} pay for all of it.
func TestCollectiveUnconsciousCostsFourAndTwoGreen(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		mana []model.Color
	}{
		{"one mana short", []model.Color{model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorGreen}},
		{"one green", []model.Color{model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorGreen}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			id := engine.PutInHand(g, 0, "Collective Unconscious")[0]
			for _, c := range test.mana {
				engine.AddMana(g, 0, c)
			}
			if err := g.CastSpell(0, id, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
				t.Errorf("CastSpell(0, Collective Unconscious) with %v error = %v, want %v", test.mana, err, engine.ErrNotEnoughMana)
			}
		})
	}

	g := mustNewGameInMainPhase(t)
	mustCastWithManaInPool(t, g, 0, "Collective Unconscious", model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorGreen, model.ColorGreen)
	if got := manaInPool(g); got != (model.Mana{}) {
		t.Errorf("manaInPool(g) after casting with {C}{C}{C}{C}{G}{G} = %v, want it empty", got)
	}
}

// TestContagionEngineWeakensEachCreatureOfTheTargetPlayerAsItEnters checks Contagion Engine's enters ability: a -1/-1 counter on each creature the targeted player controls,
// and none on another player's or on a noncreature permanent.
func TestContagionEngineWeakensEachCreatureOfTheTargetPlayerAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, picker{pick: func(engine.PlayerView, choices.Choice) []int { return []int{1} }})
	bears, giant := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Hill Giant")
	solRing := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	other := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustCastWithManaInPool(t, g, 0, "Contagion Engine", slices.Repeat([]model.Color{model.ColorColorless}, 6)...)

	passAll(t, g) // Contagion Engine resolves, and its ability triggers
	passAll(t, g) // the ability resolves

	for _, tc := range []struct {
		id   model.ObjectID
		want int
	}{{bears, 1}, {giant, 1}, {solRing, 0}, {other, 0}} {
		if got := g.Counters(tc.id, model.CounterKindMinusOneMinusOne); got != tc.want {
			t.Errorf("Counters(%s of player %d, -1/-1) = %d, want %d", g.Name(tc.id), mustController(g, tc.id), got, tc.want)
		}
	}
}

// mustController returns the controller of the object.
func mustController(g *engine.Game, id model.ObjectID) model.PlayerID {
	p, _ := g.Controller(id)
	return p
}

// TestContagionEngineDefaultChooserTargetsAnOpponent checks that DefaultChooser has Contagion Engine's enters ability target an opponent, not its own controller,
// whose creatures it would weaken otherwise.
func TestContagionEngineDefaultChooserTargetsAnOpponent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastWithManaInPool(t, g, 0, "Contagion Engine", slices.Repeat([]model.Color{model.ColorColorless}, 6)...)

	passAll(t, g) // Contagion Engine resolves, and its ability triggers
	passAll(t, g) // the ability resolves

	if got := g.Counters(mine, model.CounterKindMinusOneMinusOne); got != 0 {
		t.Errorf("Counters(Grizzly Bears of player 0, -1/-1) = %d, want 0", got)
	}
	if got := g.Counters(theirs, model.CounterKindMinusOneMinusOne); got != 1 {
		t.Errorf("Counters(Hill Giant of player 1, -1/-1) = %d, want 1", got)
	}
}

// TestBloatedContaminatorTramplesPoisonsAndProliferates checks Bloated Contaminator (4/4, trample, toxic 1): blocked by Grizzly Bears, it tramples over for 2 (702.19b),
// its combat damage gives the player a poison counter (702.164c), and its "whenever it deals combat damage to a player" ability proliferates, giving them a second one.
func TestBloatedContaminatorTramplesPoisonsAndProliferates(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	contaminator := engine.PutOntoBattlefield(g, 0, "Bloated Contaminator")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: contaminator, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: bears, Attacker: contaminator})

	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Life(1); got != 38 {
		t.Errorf("Life(1) = %d, want 38", got)
	}
	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2", got)
	}
}

// TestChromaticLanternTapsForAnyColor checks Chromatic Lantern's "{T}: Add one mana of any color" (605.1a, 106.1a).
func TestChromaticLanternTapsForAnyColor(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	lantern := engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")

	// Its mana ability follows the static ability that grants it, as printed.
	if err := g.TapForMana(0, lantern, engine.ManaChoice{Ability: 1, Color: model.ColorBlack}); err != nil {
		t.Fatalf("TapForMana(0, Chromatic Lantern, {Color: %v}) returned unexpected error: %v", model.ColorBlack, err)
	}

	if got := g.ManaInPool(0, model.ColorBlack); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1", model.ColorBlack, got)
	}
}

// TestEzuriDrawsACardWheneverItsControllerProliferates checks Ezuri, Stalker of Spheres's "Whenever you proliferate, draw a card" (701.34a, 603.2):
// its controller proliferating triggers it, even choosing nothing, so Steady Progress draws them two cards; another player proliferating doesn't.
func TestEzuriDrawsACardWheneverItsControllerProliferates(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Ezuri, Stalker of Spheres")
	hand := len(g.Hand(0))

	mustCastWithManaInPool(t, g, 0, "Steady Progress", model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g) // Steady Progress resolves
	passAll(t, g) // Ezuri's ability resolves

	if got, want := len(g.Hand(0)), hand+2; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d", got, want)
	}
	mustPass(t, g, 0)
	mustCastWithManaInPool(t, g, 1, "Steady Progress", model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g) // player 1's Steady Progress resolves
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() after player 1 proliferated = %q, want empty", got)
	}
}

// TestEzuriProliferatesTwiceIfItsControllerPaysAsItEnters checks Ezuri, Stalker of Spheres's "When Ezuri enters, you may pay {3}. If you do, proliferate twice." (118.12, 701.34a):
// its controller pays {3} with their lands as the ability resolves, so Grizzly Bears gets two more +1/+1 counters and Ezuri's other ability draws a card for each proliferating;
// a controller who declines doesn't proliferate.
func TestEzuriProliferatesTwiceIfItsControllerPaysAsItEnters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		pays     bool
		counters int
		drawn    int
	}{
		{name: "pays", pays: true, counters: 3, drawn: 2},
		{name: "declines", pays: false, counters: 1, drawn: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			asked := 0
			g := mustNewGameInMainPhaseWith(t, asksToPayMana(tc.pays, &asked))
			engine.PutOntoBattlefield(g, 0, "Island")
			for range 6 {
				engine.PutOntoBattlefield(g, 0, "Forest")
			}
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
			if err := g.CastSpell(0, engine.PutInHand(g, 0, "Ezuri, Stalker of Spheres")[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(0, Ezuri) returned unexpected error: %v", err)
			}
			hand := len(g.Hand(0))
			resolveStack(t, g) // Ezuri, its enters ability, then each draw

			if asked != 1 {
				t.Errorf("player 0 was asked to pay %d times, want 1", asked)
			}
			if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != tc.counters {
				t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want %d", got, tc.counters)
			}
			if got := len(g.Hand(0)) - hand; got != tc.drawn {
				t.Errorf("cards drawn = %d, want %d", got, tc.drawn)
			}
		})
	}
}

// TestDrownInIchorWeakensTargetCreatureThenProliferates checks Drown in Ichor: its target, Colossal Dreadmaw, 6/6 with a -1/-1 counter, gets -4/-4 until end of turn,
// then its caster proliferates, giving it a second -1/-1 counter: at 0/0, it dies (704.5f).
func TestDrownInIchorWeakensTargetCreatureThenProliferates(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	dreadmaw := engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	engine.PutCounters(g, dreadmaw, model.CounterKindMinusOneMinusOne, 1)

	mustCastWith(t, g, 0, "Drown in Ichor", engine.CastChoices{Targets: oneEach(model.TargetObject(dreadmaw))}, model.ColorBlack, model.ColorBlack)
	passAll(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{"Colossal Dreadmaw"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	if got, want := [2]int{g.Power(giant), g.Toughness(giant)}, [2]int{3, 3}; got != want {
		t.Errorf("Power, Toughness of Hill Giant, not targeted = %v, want %v", got, want)
	}
}

// TestToxicDelugeCostsXLifeAndGivesAllCreaturesMinusXMinusX checks Toxic Deluge: as an additional cost to cast it, its caster pays X life,
// the value they announce (601.2b, 118.8, 119.4); as it resolves, all creatures get -X/-X until end of turn, the caster's own included.
func TestToxicDelugeCostsXLifeAndGivesAllCreaturesMinusXMinusX(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	dreadmaw := engine.PutOntoBattlefield(g, 2, "Colossal Dreadmaw")

	mustCastWith(t, g, 0, "Toxic Deluge", engine.CastChoices{X: 3}, model.ColorBlack, model.ColorBlack, model.ColorBlack)
	if got := g.Life(0); got != 37 {
		t.Errorf("Life(0) once Toxic Deluge is cast with X=3 = %d, want 37", got)
	}
	passAll(t, g)

	if controls(g, 0, bears) || controls(g, 1, giant) {
		t.Errorf("Permanents(0), Permanents(1) = %q, %q, want neither Grizzly Bears nor Hill Giant, which got -3/-3", permanentNames(g, 0), permanentNames(g, 1))
	}
	if got, want := [2]int{g.Power(dreadmaw), g.Toughness(dreadmaw)}, [2]int{3, 3}; got != want {
		t.Errorf("Power, Toughness of Colossal Dreadmaw = %v, want %v", got, want)
	}
}

// TestToxicDelugeCantBeCastPayingMoreLifeThanItsCasterHas checks 119.4, 601.2h: a player can't announce for X more life than their life total to pay Toxic Deluge's
// additional cost, nor a negative X (107.1b); the casting is illegal, and the card stays in their hand.
func TestToxicDelugeCantBeCastPayingMoreLifeThanItsCasterHas(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		x    int
		want error
	}{
		{name: "more_than_life", x: 41, want: engine.ErrNotEnoughLife},
		{name: "negative", x: -1, want: engine.ErrIllegalX},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			deluge := engine.PutInHand(g, 0, "Toxic Deluge")[0]
			for range 3 {
				engine.AddMana(g, 0, model.ColorBlack)
			}

			if err := g.CastSpell(0, deluge, engine.CastChoices{X: tc.x}); !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, Toxic Deluge, X=%d) with 40 life error = %v, want %v", tc.x, err, tc.want)
			}
			if !slices.Contains(g.Hand(0), deluge) || g.Life(0) != 40 {
				t.Errorf("Hand(0), Life(0) = %q, %d, want Toxic Deluge still in hand and 40 life", names(g, g.Hand(0)), g.Life(0))
			}
		})
	}
}

// TestPhyresisOutbreakWeakensEachOpponentsCreaturesByTheirPoisonCounters checks Phyresis Outbreak: each opponent gets a poison counter,
// then each creature an opponent controls gets -1/-1 until end of turn for each poison counter its controller has, then: 3, 1 and 5 here.
// Its caster's creature is unaffected.
func TestPhyresisOutbreakWeakensEachOpponentsCreaturesByTheirPoisonCounters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	otherGiant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	dreadmaw := engine.PutOntoBattlefield(g, 3, "Colossal Dreadmaw")
	engine.GivePoisonCounters(g, 1, 2)
	engine.GivePoisonCounters(g, 3, 4)

	mustCastWithManaInPool(t, g, 0, "Phyresis Outbreak", model.ColorBlack, model.ColorBlack, model.ColorBlack)
	passAll(t, g)

	if controls(g, 1, giant) {
		t.Errorf("Permanents(1) = %q, want no Hill Giant, which got -3/-3", permanentNames(g, 1))
	}
	creatures := []struct {
		name string
		id   model.ObjectID
		want [2]int
	}{
		{name: "player 0's Grizzly Bears", id: bears, want: [2]int{2, 2}},
		{name: "player 2's Hill Giant", id: otherGiant, want: [2]int{2, 2}},
		{name: "player 3's Colossal Dreadmaw", id: dreadmaw, want: [2]int{1, 1}},
	}
	for _, c := range creatures {
		if got := [2]int{g.Power(c.id), g.Toughness(c.id)}; got != c.want {
			t.Errorf("Power, Toughness of %s = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestRule113_2c_EveryTriggeredAbilityOfTheCatalogIsItsOracleParagraph checks 113.2c, 108.1: each face of the catalog's cards with triggered abilities has its Oracle text,
// so each of those abilities is a paragraph of it, the text its controller is shown.
func TestRule113_2c_EveryTriggeredAbilityOfTheCatalogIsItsOracleParagraph(t *testing.T) {
	t.Parallel()

	for _, card := range packageCards() {
		faces := []model.CopiableValues{card.Front()}
		for _, f := range card.Forms() {
			faces = append(faces, f.Values)
		}
		for _, face := range faces {
			for i, a := range face.Abilities {
				if a, ok := a.(model.TriggeredAbility); ok && a.String() == "" {
					t.Errorf("%s: triggered ability %d has no text: the face lacks its Oracle text", face.Name, i)
				}
			}
		}
	}
}

// TestRule611_2c_ToxicDelugeDoesntShrinkACreatureThatEntersAfterward checks 611.2c, 613.4c: the creatures Toxic Deluge gives -X/-X are those on the battlefield as it resolves,
// whoever controls them, and the set doesn't change: a creature that enters afterward is neither shrunk nor killed.
func TestRule611_2c_ToxicDelugeDoesntShrinkACreatureThatEntersAfterward(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastWith(t, g, 0, "Toxic Deluge", engine.CastChoices{X: 1}, model.ColorBlack, model.ColorBlack, model.ColorBlack)
	passAll(t, g)
	later := engine.PutOntoBattlefield(g, 2, "Hill Giant")

	if got, want := [2]int{g.Power(giant), g.Toughness(giant)}, [2]int{2, 2}; got != want {
		t.Errorf("Power, Toughness of the Hill Giant that was there = %v, want %v", got, want)
	}
	if got, want := [2]int{g.Power(later), g.Toughness(later)}, [2]int{3, 3}; got != want {
		t.Errorf("Power, Toughness of the Hill Giant that entered afterward = %v, want %v", got, want)
	}
}

// TestCatalogSaysWhatAPartlyWiredCardMisses checks (issue 178) that the catalog says what of a card's Oracle text the engine doesn't play, as the card says it:
// a card marked partly wired says it, a card that isn't misses nothing, and neither does a card the catalog doesn't hold.
func TestCatalogSaysWhatAPartlyWiredCardMisses(t *testing.T) {
	t.Parallel()

	partly := model.PartlyWired(model.Permanent(model.CopiableValues{Name: "Partly Wired Bears", Types: model.NewTypeSet(model.CardTypeCreature)}), "its second ability")
	catalog := mustCatalog(t, partly)
	if got := catalog.Missing("Partly Wired Bears"); !slices.Equal(got, []string{"its second ability"}) {
		t.Errorf("Missing(Partly Wired Bears) = %q, want its second ability", got)
	}
	for _, name := range []string{"Grizzly Bears", "Not a Card"} {
		if got := catalog.Missing(name); got != nil {
			t.Errorf("Missing(%s) = %q, want nil", name, got)
		}
	}
}

// TestCatalogWithAddsCardsToANewCatalog checks that the catalog with returns holds its cards and those given, what a partly wired one misses included,
// and that the catalog it was called on holds what it did.
func TestCatalogWithAddsCardsToANewCatalog(t *testing.T) {
	t.Parallel()

	partly := func(name string) *model.OracleCard {
		return model.PartlyWired(testCreature(name), "its second ability")
	}
	base, err := engine.NewCatalog(partly("Base Creature"))
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}

	got, err := engine.ExtendCatalog(base, partly("Added Creature"))
	if err != nil {
		t.Fatalf("with() returned unexpected error: %v", err)
	}

	for _, tc := range []struct {
		catalog *engine.Catalog
		name    string
		want    bool
	}{
		{catalog: got, name: "Base Creature", want: true},
		{catalog: got, name: "Added Creature", want: true},
		{catalog: base, name: "Base Creature", want: true},
		{catalog: base, name: "Added Creature", want: false},
	} {
		if _, ok := tc.catalog.Card(tc.name); ok != tc.want {
			t.Errorf("Card(%s) (base: %t) = %t, want %t", tc.name, tc.catalog == base, ok, tc.want)
		}
		if missing := tc.catalog.Missing(tc.name); (len(missing) > 0) != tc.want {
			t.Errorf("Missing(%s) (base: %t) = %q, want some: %t", tc.name, tc.catalog == base, missing, tc.want)
		}
	}
}

// TestCatalogWithRefusesAsNewCatalogDoes checks that with refuses a card the rules don't know, a name the catalog it was called on already holds
// and a triggered ability functioning in a hand or library (603.2f).
func TestCatalogWithRefusesAsNewCatalogDoes(t *testing.T) {
	t.Parallel()

	base, err := engine.NewCatalog(testCreature("Base Creature"))
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	inHand := model.WheneverThat(model.Each(func(model.View, model.StepBegan) bool { return true }), model.DoThat(func(model.Ctx, model.StepBegan) {})).FunctioningIn(model.ZoneHand)
	for name, card := range map[string]*model.OracleCard{
		"no effect":                testCreature("Test Creature", model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(nil))),
		"same name":                testCreature("Base Creature"),
		"ability functions hidden": testCreature("Test Creature", inHand),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := engine.ExtendCatalog(base, card); err == nil {
				t.Error("with() returned no error, want one")
			}
		})
	}
}
