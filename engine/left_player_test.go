package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// The games here have a player leave who isn't in the last seat: the players after them in turn order are in the game all the same, and what is left of the one who left
// is what is asked about them, and nothing is done to them (800.4).

// mustLose has the player lose the game and leave it.
func mustLose(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	engine.SetLife(g, p, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(p) {
		t.Fatalf("HasLost(%d) at 0 life = false, want true", p)
	}
}

// mustNewGameWithoutPlayer1 starts a four-player game, moves it to player 0's first main phase and has player 1 leave it.
func mustNewGameWithoutPlayer1(t *testing.T) *engine.Game {
	t.Helper()

	g := mustNewGameInMainPhase(t)
	mustLose(t, g, 1)
	return g
}

// TestRule509_1a_TheLastSeatBlocksOnceAPlayerBeforeItLeft checks 509.1a, 802.4: with player 1 gone, player 3, attacked, still declares their blockers.
func TestRule509_1a_TheLastSeatBlocksOnceAPlayerBeforeItLeft(t *testing.T) {
	t.Parallel()

	g := mustNewGameWithoutPlayer1(t)
	attacker := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.PutOntoBattlefield(g, 3, "Grizzly Bears")
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 3})
	passRound(t, g)

	if p, ok := engine.DeclaringPlayer(g); !ok || p != 3 {
		t.Errorf("DeclaringPlayer() in step %v = %d, %t, want 3, true", g.Step(), p, ok)
	}
}

// TestRule903_9a_TheLastSeatReturnsItsCommanderOnceAPlayerBeforeItLeft checks 903.9a: with player 1 gone, player 3 is still asked whether to return their commander.
func TestRule903_9a_TheLastSeatReturnsItsCommanderOnceAPlayerBeforeItLeft(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	decks := commanderDecks(atraxa, atraxa, atraxa, atraxa)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, engine.Config{Chooser: picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionReturnToCommandZone {
			return nil
		}
		asked = append(asked, c.Player)
		return []int{0}
	}}}, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	commander := engine.PutCommanderOntoBattlefield(g, 3, 3)
	mustLose(t, g, 1)
	engine.PutIntoGraveyard(g, commander)
	engine.PerformStateBasedActions(g)

	if want := []model.PlayerID{3}; !slices.Equal(asked, want) {
		t.Errorf("players asked to return their commander = %v, want %v", asked, want)
	}
}

// TestRule704_5j_TheLastSeatKeepsOneLegendOnceAPlayerBeforeItLeft checks 704.5j: the legend rule still applies to player 3 once player 1 has left.
func TestRule704_5j_TheLastSeatKeepsOneLegendOnceAPlayerBeforeItLeft(t *testing.T) {
	t.Parallel()

	g := mustNewGameWithoutPlayer1(t)
	engine.PutOntoBattlefield(g, 3, "Kudo, King Among Bears")
	engine.PutOntoBattlefield(g, 3, "Kudo, King Among Bears")
	engine.PerformStateBasedActions(g)

	if got := len(g.Permanents(3)); got != 1 {
		t.Errorf("len(Permanents(3)) = %d, want 1", got)
	}
}

// TestRule704_5d_ATokenInTheLastSeatsHandCeasesOnceAPlayerBeforeItLeft checks 704.5d: a token returned to player 3's hand ceases to exist once player 1 has left.
func TestRule704_5d_ATokenInTheLastSeatsHandCeasesOnceAPlayerBeforeItLeft(t *testing.T) {
	t.Parallel()

	g := mustNewGameWithoutPlayer1(t)
	token := engine.PutTokenCopyOntoBattlefield(g, 3, "Grizzly Bears")
	engine.ReturnToHand(g, token)
	held := len(g.Hand(3))
	engine.PerformStateBasedActions(g)

	if got := len(g.Hand(3)); got != held-1 {
		t.Errorf("len(Hand(3)) after state-based actions = %d, want %d: the token ceases to exist", got, held-1)
	}
}

// TestRule701_34a_TheLastSeatIsProliferatedOnceAPlayerBeforeItLeft checks 701.34a, 800.4a: proliferating offers the players still in the game who have a counter,
// player 3 among them, and not player 1, who left with theirs.
func TestRule701_34a_TheLastSeatIsProliferatedOnceAPlayerBeforeItLeft(t *testing.T) {
	t.Parallel()

	var offered []model.PlayerID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionProliferate {
			for _, o := range c.Options {
				offered = append(offered, o.Player)
			}
		}
		return nil
	}})
	engine.GivePoisonCounters(g, 1, 10)
	engine.GivePoisonCounters(g, 3, 1)
	engine.PerformStateBasedActions(g)
	mustCastWith(t, g, 0, "Tezzeret's Gambit", engine.CastChoices{}, U, U, U, U)
	resolveStack(t, g)

	if want := []model.PlayerID{3}; !slices.Equal(offered, want) {
		t.Errorf("players offered by proliferate = %v, want %v", offered, want)
	}
}

// TestRule601_2c_TheLastSeatIsATargetOnceAPlayerBeforeItLeft checks 601.2c, 800.4a: the players a spell can target include player 3 once player 1 has left, and not player 1.
func TestRule601_2c_TheLastSeatIsATargetOnceAPlayerBeforeItLeft(t *testing.T) {
	t.Parallel()

	g := mustNewGameWithoutPlayer1(t)

	got := mustPlayerCandidates(t, g, 0)

	if want := []model.PlayerID{0, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("players that can be targeted = %v, want %v", got, want)
	}
}

// TestRule113_6m_TheLastSeatsAbilityFunctionsInTheGraveyardOnceAPlayerBeforeItLeft checks 113.6m, 701.34a: Voidwing Hybrid, whose ability returns it from its owner's graveyard,
// still triggers in player 3's once player 1 has left.
func TestRule113_6m_TheLastSeatsAbilityFunctionsInTheGraveyardOnceAPlayerBeforeItLeft(t *testing.T) {
	t.Parallel()

	g := mustNewGameWithoutPlayer1(t)
	engine.PutInGraveyard(g, 3, "Voidwing Hybrid")
	for _, p := range []model.PlayerID{0, 2, 3} {
		engine.PutOnTopOfLibrary(g, p, "Island", "Island", "Island")
	}
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	mustCastWith(t, g, 3, "Tezzeret's Gambit", engine.CastChoices{}, U, U, U, U)
	resolveStack(t, g)

	if got := names(g, g.Hand(3)); !slices.Contains(got, "Voidwing Hybrid") {
		t.Errorf("Hand(3) = %q, want Voidwing Hybrid, returned by its ability", got)
	}
}

// TestRule800_4a_AResolutionDoesNothingToAPlayerWhoLeft checks 800.4a, 702.15b: of what a resolution of player 0's does to player 1, who left, or with the lifelinker they took with them,
// only the damage to a player still in the game happens. Player 0's Watcher would gain them 100 life for a scry or a surveil.
func TestRule800_4a_AResolutionDoesNothingToAPlayerWhoLeft(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		do   func(ctx model.Ctx, lifelinker model.ObjectID)
		want []int // the life players 0, 1 and 2 lose
	}{
		{name: "scry", do: func(ctx model.Ctx, _ model.ObjectID) { ctx.Scry(1, 1) }, want: []int{0, 0, 0}},
		{name: "surveil", do: func(ctx model.Ctx, _ model.ObjectID) { ctx.Surveil(1, 1) }, want: []int{0, 0, 0}},
		{name: "damage_to_them", do: func(ctx model.Ctx, lifelinker model.ObjectID) { ctx.Damage(lifelinker, 1, model.RecipientPlayer(1)) }, want: []int{0, 0, 0}},
		{name: "lifelink", do: func(ctx model.Ctx, lifelinker model.ObjectID) { ctx.Damage(lifelinker, 1, model.RecipientPlayer(2)) }, want: []int{0, 0, 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var lifelinker model.ObjectID
			g := mustNewGameToProbePlayer1(t, func(ctx model.Ctx) { tc.do(ctx, lifelinker) })
			lifelinker = engine.PutOntoBattlefield(g, 1, "Linker")
			mustLose(t, g, 1)
			before := []int{g.Life(0), g.Life(1), g.Life(2)}

			mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
			resolveStack(t, g)

			if got := []int{before[0] - g.Life(0), before[1] - g.Life(1), before[2] - g.Life(2)}; !slices.Equal(got, tc.want) {
				t.Errorf("life players 0, 1 and 2 lost = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestRule800_4a_AResolutionSeesThatAPlayerWhoLeftIsNotInTheGame checks 800.4a: a card's effect is told that player 1, who left, isn't in the game.
func TestRule800_4a_AResolutionSeesThatAPlayerWhoLeftIsNotInTheGame(t *testing.T) {
	t.Parallel()

	var inGame bool
	g := mustNewGameToProbePlayer1(t, func(ctx model.Ctx) { inGame = ctx.InGame(1) })
	mustLose(t, g, 1)

	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	resolveStack(t, g)

	if inGame {
		t.Errorf("InGame(1) of a player who left = true, want false")
	}
}

// TestRule800_4b_ACardPutOntoTheBattlefieldUnderAPlayerWhoLeftStaysWhereItIs checks 800.4b: a card a resolution would put onto the battlefield under player 1's control,
// who left, stays in the graveyard it is in.
func TestRule800_4b_ACardPutOntoTheBattlefieldUnderAPlayerWhoLeftStaysWhereItIs(t *testing.T) {
	t.Parallel()

	var card model.ObjectID
	g := mustNewGameToProbePlayer1(t, func(ctx model.Ctx) { ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(1)}, card) })
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	card = g.Graveyard(0)[0]
	mustLose(t, g, 1)

	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	resolveStack(t, g)

	if got := g.Graveyard(0); !slices.Contains(got, card) {
		t.Errorf("Graveyard(0) = %v, want it to still hold the card %d", got, card)
	}
}

// TestRule800_4i_TheSpellsAPlayerWhoLeftCastAreStillCounted checks 800.4i: a card's effect still finds the spell player 1 cast before they left.
func TestRule800_4i_TheSpellsAPlayerWhoLeftCastAreStillCounted(t *testing.T) {
	t.Parallel()

	var cast, castBy1 int
	g := mustNewGameToProbePlayer1(t, func(ctx model.Ctx) {
		cast = ctx.SpellsCast(model.ObjectFilter{})
		castBy1 = ctx.SpellsCast(model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Controller == 1 }})
	})
	mustPassToPlayer(t, g, 1)
	mustCastWith(t, g, 1, "Opt", engine.CastChoices{}, U)
	resolveStack(t, g)
	mustLose(t, g, 1)

	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	resolveStack(t, g)

	if cast != 2 || castBy1 != 1 {
		t.Errorf("SpellsCast of a player who left = %d (total, Opt and Probe), %d (by player 1), want 2, 1", cast, castBy1)
	}
}

// mustNewGameToProbePlayer1 starts a four-player game and moves it to player 0's first main phase, with Probe, an instant of that effect, in its catalog, Linker, a creature
// with lifelink, and player 0's Watcher, which gains them 100 life for each scry and surveil.
func mustNewGameToProbePlayer1(t *testing.T, effect func(ctx model.Ctx)) *engine.Game {
	t.Helper()

	watcher := testCreature("Watcher",
		model.WheneverThat(model.Each(func(model.View, model.Scried) bool { return true }), model.DoThat(func(ctx model.Ctx, _ model.Scried) { ctx.GainLife(100, ctx.You()) })),
		model.WheneverThat(model.Each(func(model.View, model.Surveilled) bool { return true }), model.DoThat(func(ctx model.Ctx, _ model.Surveilled) { ctx.GainLife(100, ctx.You()) })),
	)
	linker := model.Permanent(model.CopiableValues{Name: "Linker", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Keywords: model.NewKeywordSet(model.KeywordLifelink)})
	cfg, decks := testConfig(t, instant("Probe", model.Do(effect)), watcher, linker)
	decks = append(decks, decks[0], decks[0])
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Watcher")
	return g
}

// TestPublicReadsTellWhatAPlayerWhoLeftHad checks that the reads of the public API answer for any player the game has, one who left included.
func TestPublicReadsTellWhatAPlayerWhoLeftHad(t *testing.T) {
	t.Parallel()

	g := mustNewGameWithoutPlayer1(t)
	engine.AddMana(g, 1, model.ColorBlue)
	engine.GivePoisonCounters(g, 1, 2)

	if mana, poison := g.ManaInPool(1, model.ColorBlue), g.PoisonCounters(1); mana != 1 || poison != 2 {
		t.Errorf("ManaInPool(1, blue), PoisonCounters(1) = %d, %d, want 1, 2", mana, poison)
	}
}

// TestRule104_2a_TheLastSeatWinsOnceThePlayersBeforeItLeft checks 104.2a, 800.4a: of three players, the last one still in the game wins, whichever seat is theirs.
func TestRule104_2a_TheLastSeatWinsOnceThePlayersBeforeItLeft(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	mustLose(t, g, 0)
	mustLose(t, g, 1)

	if err := g.PassPriority(2); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("PassPriority(2) error = %v, want %v", err, engine.ErrGameOver)
	}
	if p, ok := g.Winner(); !ok || p != 2 {
		t.Errorf("Winner() = %d, %t, want 2, true", p, ok)
	}
}

// TestRule800_4m_TheSecondOfTwoAdjacentPlayersWhoLeftHasTheirEffectsEndWhenTheirTurnWouldHaveBegun checks 800.4m, 611.2a: player 2's Liliana, the Last Hope gives player 3's
// Hill Giant -2/-1 until player 2's next turn. Players 1 and 2 leave, and both of their turns would have begun between player 0's and player 3's: the Giant is 3/3 again then.
func TestRule800_4m_TheSecondOfTwoAdjacentPlayersWhoLeftHasTheirEffectsEndWhenTheirTurnWouldHaveBegun(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	giant := engine.PutOntoBattlefield(g, 3, "Hill Giant")
	walker := putWalker(g, 2, "Liliana, the Last Hope", 3)
	if err := g.ActivateAbility(2, walker, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(giant))}); err != nil {
		t.Fatalf("ActivateAbility(2, Liliana, +1) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	mustPassUntil(t, g, 4, model.StepUpkeep)
	mustLose(t, g, 1)
	mustLose(t, g, 2)

	mustPassUntil(t, g, 5, model.StepUpkeep)
	wantPower(t, g, giant, 1, 2, "the Hill Giant on turn 5, the turn of player 0")
	mustPassUntil(t, g, 6, model.StepUpkeep)
	wantPower(t, g, giant, 3, 3, "the Hill Giant on turn 6, past where the turn of player 2 would have begun")
}

// TestRule603_3b_TheActivePlayerPutsTheirTriggersOnTheStackFirst checks 603.3b, 101.4: the abilities that trigger as a spell of player 1's resolves on their turn go on the stack
// from player 1, the active player, on, though player 0 was the last to pass.
func TestRule603_3b_TheActivePlayerPutsTheirTriggersOnTheStackFirst(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Watcher",
		model.WheneverThat(model.Each(func(model.View, model.Scried) bool { return true }), model.DoThat(func(ctx model.Ctx, _ model.Scried) { ctx.GainLife(1, ctx.You()) })))
	cfg, decks := testConfig(t, watcher)
	decks = append(decks, decks[0], decks[0])
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Watcher")
	engine.PutOntoBattlefield(g, 1, "Watcher")
	mustCastWith(t, g, 1, "Opt", engine.CastChoices{}, U)
	passAll(t, g)

	var controllers []model.PlayerID
	for _, id := range g.Stack() {
		p, _ := g.Controller(id)
		controllers = append(controllers, p)
	}
	if want := []model.PlayerID{1, 0}; !slices.Equal(controllers, want) {
		t.Errorf("controllers of the triggers, from the bottom of the stack = %v, want %v", controllers, want)
	}
}

// TestRule601_2b_LifeComesFirstForAPlayerWhoCantPayItOnceTheyAnnouncedIt checks 601.2b, 119.8: under Platinum Emperion, a player who announced life for the first {B/P}
// of Dismember can't pay the cost whatever they announce for the second, so life is offered first, as when mana can't pay it.
func TestRule601_2b_LifeComesFirstForAPlayerWhoCantPayItOnceTheyAnnouncedIt(t *testing.T) {
	t.Parallel()

	var first []choices.OptionKind
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionPayPhyrexian {
			return nil
		}
		first = append(first, c.Options[0].Kind)
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindNumber })}
	}})
	engine.PutOntoBattlefield(g, 0, "Platinum Emperion")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	spell := engine.PutInHand(g, 0, "Dismember")[0]
	for _, c := range []model.Color{B, B, B} {
		engine.AddMana(g, 0, c)
	}

	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); !errors.Is(err, engine.ErrNotEnoughLife) {
		t.Errorf("CastSpell(0, Dismember) announcing life under Platinum Emperion error = %v, want %v", err, engine.ErrNotEnoughLife)
	}
	if want := []choices.OptionKind{choices.OptionKindMana, choices.OptionKindNumber}; !slices.Equal(first, want) {
		t.Errorf("first option of each announcement = %v, want %v", first, want)
	}
}

// TestRule119_4_APlayerPaysLifeFromTheirOwnTotalInAnothersTurn checks 119.4, 601.2b, 107.4f: player 1 casts Dismember in player 0's turn with {B} and one other mana, at 50 life
// while player 0 is at 1: the second {B/P} is announced and paid as 2 of player 1's life.
func TestRule119_4_APlayerPaysLifeFromTheirOwnTotalInAnothersTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.SetLife(g, 0, 1)
	engine.SetLife(g, 1, 50)
	mustPassToPlayer(t, g, 1)
	spell := engine.PutInHand(g, 1, "Dismember")[0]
	engine.AddMana(g, 1, model.ColorBlack)
	engine.AddMana(g, 1, model.ColorColorless)

	if err := g.CastSpell(1, spell, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); err != nil {
		t.Fatalf("CastSpell(1, Dismember) returned unexpected error: %v", err)
	}

	if paid, active := g.Life(1), g.Life(0); paid != 48 || active != 1 {
		t.Errorf("Life(1), Life(0) = %d, %d, want 48, 1", paid, active)
	}
}

// mustHaveActOfTreasonTakeTheBearsOfAPlayerWhoThenLeaves starts a game of three players in which player 0 casts player 1's Grizzly Bears through Hostage Taker, player 2 takes
// them with Act of Treason in their turn, and player 0, under whom the Bears entered, loses and leaves: player 2 controls them until the turn ends. setUp puts onto the battlefield
// what else the game needs.
func mustHaveActOfTreasonTakeTheBearsOfAPlayerWhoThenLeaves(t *testing.T, setUp func(g *engine.Game)) (g *engine.Game, bears model.ObjectID) {
	t.Helper()

	g = mustNewGameOfThreePlayersInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	setUp(g)
	mustCastWith(t, g, 0, "Hostage Taker", engine.CastChoices{}, model.ColorColorless, model.ColorColorless, model.ColorBlue, model.ColorBlack)
	resolveStack(t, g)
	mustCastID(t, g, 0, g.Exile()[0], engine.CastChoices{}, model.ColorGreen, model.ColorColorless)
	resolveStack(t, g)
	bears = permanentNamed(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 3, model.StepPrecombatMain) // player 2's turn
	castActOfTreason(t, g, 2, bears)
	resolveStack(t, g)
	mustLose(t, g, 0)
	if !controls(g, 2, bears) {
		t.Fatalf("Permanents(2) = %q, want the Grizzly Bears under Act of Treason", permanentNames(g, 2))
	}
	return g, bears
}

// TestRule800_4c_LuminousPhantomSeesItsControllersCreatureExiledAsTheEffectThatGaveItEnds checks 800.4b, 800.4c, 603.10a: Act of Treason ends in the cleanup step, and the
// Grizzly Bears, which would change to the control of the player who left, don't: they are exiled from player 2's control, so player 2's Luminous Phantom,
// "Whenever another creature you control leaves the battlefield, you gain 1 life", sees a creature of player 2 leave.
func TestRule800_4c_LuminousPhantomSeesItsControllersCreatureExiledAsTheEffectThatGaveItEnds(t *testing.T) {
	t.Parallel()

	g, _ := mustHaveActOfTreasonTakeTheBearsOfAPlayerWhoThenLeaves(t, func(g *engine.Game) {
		engine.TransformPermanent(g, engine.PutOntoBattlefield(g, 2, "Lunarch Veteran"))
	})
	before := g.Life(2)

	mustPassUntil(t, g, 4, model.StepUpkeep)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Fatalf("Exile() = %q, want the Grizzly Bears exiled", got)
	}
	if got := g.Life(2); got != before+1 {
		t.Errorf("Life(2) = %d, want %d: the Phantom saw a creature of its controller leave", got, before+1)
	}
}

// TestRule800_4b_ACreatureExiledAsAnEffectEndsIsAsItsControllerHadIt checks 800.4b, 800.4c, 608.2h: the Grizzly Bears are exiled from player 2's control as Act of Treason
// ends, so they are last known as player 2's, with what player 2's Glorious Anthem, "Creatures you control get +1/+1", gives them.
func TestRule800_4b_ACreatureExiledAsAnEffectEndsIsAsItsControllerHadIt(t *testing.T) {
	t.Parallel()

	g, bears := mustHaveActOfTreasonTakeTheBearsOfAPlayerWhoThenLeaves(t, func(g *engine.Game) {
		engine.PutOntoBattlefield(g, 2, "Glorious Anthem")
	})

	mustPassUntil(t, g, 4, model.StepUpkeep)

	if o := mustObject(t, g, bears); o.Controller != 2 || o.Power != 3 {
		t.Errorf("Object(the Grizzly Bears as they were) = controller %d, power %d, want 2, 3", o.Controller, o.Power)
	}
}

// TestRule800_4c_AnAuraAndTheCreatureItGaveAreBothExiledAsTheEffectThatGaveThemEnds checks 800.4b, 800.4c: player 1's Control Magic and Grizzly Bears entered under player 0,
// who moved the Aura onto the Bears with Aura Graft, and player 2's Confiscate gave player 2 the Aura, and so the Bears. Player 0 leaves, and player 2 moves Confiscate off the
// Aura: the Aura, which entered before the Bears, stays player 2's until it is exiled, but the Bears are exiled with it, as nothing else gives them to a player in the game.
func TestRule800_4c_AnAuraAndTheCreatureItGaveAreBothExiledAsTheEffectThatGaveThemEnds(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	aura := engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Control Magic")
	mustAttach(t, g, aura, giant)
	engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Grizzly Bears")
	castAuraGraft(t, g, 0, aura) // onto the Bears, the only other creature
	mustResolveStack(t, g)
	confiscate := engine.PutOntoBattlefield(g, 2, "Confiscate")
	mustAttach(t, g, confiscate, aura)
	mustLoseAsTheyPass(t, g, 0)
	mustPassUntil(t, g, 3, model.StepPrecombatMain) // player 2's turn

	castAuraGraft(t, g, 2, confiscate) // off the Aura
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Control Magic", "Grizzly Bears"}) {
		t.Errorf("Exile() = %q, want Control Magic and Grizzly Bears", got)
	}
}

// TestRule800_4c_ACreatureGivenToAnotherPlayerAfterItsDefaultControllerLeftIsNotExiled checks 800.4c, 613.1b, 613.7: player 1's Grizzly Bears entered under player 0, and player 2's
// Control Magic takes them. Player 0 leaves; player 1's Control Magic then takes them from player 2. No effect ended and player 1 is in the game, so the Bears are not exiled.
func TestRule800_4c_ACreatureGivenToAnotherPlayerAfterItsDefaultControllerLeftIsNotExiled(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	bears := engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Grizzly Bears")
	mustAttach(t, g, engine.PutOntoBattlefield(g, 2, "Control Magic"), bears)
	mustLose(t, g, 0)

	mustAttach(t, g, engine.PutOntoBattlefield(g, 1, "Control Magic"), bears)

	if !controls(g, 1, bears) {
		t.Errorf("Permanents(1) = %q, Exile() = %q, want the Grizzly Bears with player 1", permanentNames(g, 1), names(g, g.Exile()))
	}
}
