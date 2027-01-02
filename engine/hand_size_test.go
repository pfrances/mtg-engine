package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule402_2_GnatMiserReducesEachOpponentsMaximumHandSizeByOne checks 402.2, 514.1: the active player whose opponent controls Gnat Miser ("Each opponent's maximum hand size
// is reduced by one") discards down to six cards; with Gnat Miser of their own, they keep seven.
func TestRule402_2_GnatMiserReducesEachOpponentsMaximumHandSizeByOne(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		controller model.PlayerID
		want       int
	}{
		{name: "of_an_opponent", controller: 0, want: 6},
		{name: "of_the_active_player", controller: activePlayer, want: 7},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := cleanupGame(t, discardRecorder{asked: new([]choices.Choice)}, [2]int{3, 7})
			engine.PutOntoBattlefield(g, tc.controller, "Gnat Miser")
			endTurn(t, g)

			if got := len(g.Hand(activePlayer)); got != tc.want {
				t.Errorf("Hand(1) holds %d cards, want %d", got, tc.want)
			}
		})
	}
}

// TestRule107_1b_JinGitaxiasLeavesEachOpponentAMaximumHandSizeOfZero checks 402.2, 514.1, 107.1b: under Jin-Gitaxias, Core Augur of an opponent ("Each opponent's maximum hand size
// is reduced by seven"), the active player discards their whole hand of five cards, their maximum hand size being 0, not -2 (Jin-Gitaxias's ruling of 2017-11-17);
// with Gnat Miser of an opponent too it is -8 and still 0. The whole hand is discarded without a choice.
func TestRule107_1b_JinGitaxiasLeavesEachOpponentAMaximumHandSizeOfZero(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		permanents []string
	}{
		{name: "Jin_Gitaxias", permanents: []string{"Jin-Gitaxias, Core Augur"}},
		{name: "Jin_Gitaxias_and_Gnat_Miser", permanents: []string{"Jin-Gitaxias, Core Augur", "Gnat Miser"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			asked := new([]choices.Choice)
			g := cleanupGame(t, discardRecorder{asked: asked}, [2]int{3, 5})
			for _, name := range tc.permanents {
				engine.PutOntoBattlefield(g, 0, name)
			}
			hand := names(g, g.Hand(activePlayer))
			endTurn(t, g)

			if got := g.Hand(activePlayer); len(got) != 0 {
				t.Errorf("Hand(1) = %q, want none", names(g, got))
			}
			if got := names(g, g.Graveyard(activePlayer)); !slices.Equal(got, hand) {
				t.Errorf("Graveyard(1) = %q, want %q, the whole hand", got, hand)
			}
			if got := len(g.Hand(0)); got != 3 {
				t.Errorf("Hand(0) holds %d cards, want 3: Jin-Gitaxias's controller discards nothing on another player's turn", got)
			}
			if len(*asked) != 0 {
				t.Errorf("asked %d discards, want none: the whole hand is discarded", len(*asked))
			}
		})
	}
}

// TestRule603_2_JinGitaxiasDrawsSevenAtTheBeginningOfItsControllersEndStep checks 603.2, 513.1a: Jin-Gitaxias, Core Augur's "At the beginning of your end step, draw seven cards"
// has its controller draw seven in their end step, and then discard down to seven in their cleanup step, as it doesn't affect their own maximum hand size (Jin-Gitaxias's ruling of 2017-11-17).
func TestRule603_2_JinGitaxiasDrawsSevenAtTheBeginningOfItsControllersEndStep(t *testing.T) {
	t.Parallel()

	g := cleanupGame(t, discardRecorder{asked: new([]choices.Choice)}, [2]int{3, 3})
	engine.PutOnTopOfLibrary(g, activePlayer, "Plains", "Island", "Swamp", "Mountain", "Forest", "Plains", "Island")
	engine.PutOntoBattlefield(g, activePlayer, "Jin-Gitaxias, Core Augur")
	mustPassUntil(t, g, 2, model.StepEnd)
	passAll(t, g) // the trigger resolves

	if got := len(g.Hand(activePlayer)); got != 10 {
		t.Fatalf("Hand(1) holds %d cards in the end step, want 10", got)
	}
	endTurn(t, g)
	if got := len(g.Hand(activePlayer)); got != 7 {
		t.Errorf("Hand(1) holds %d cards after the cleanup step, want 7", got)
	}
}

// TestRule613_11_RulesAboutTheMaximumHandSizeApplyInTimestampOrder checks 613.11, 402.2: the rules about a player's maximum hand size apply in timestamp order, each to what
// the earlier ones made it, whoever controls them and whether a static ability or a resolution's effect has them. Each case is a card's ruling:
// Null Profusion's (Spellbook, for which Reliquary Tower stands in, then Null Profusion: two; the other way: no maximum), Gnat Miser's (with Null Profusion of the player in place of Cursed Rack), Praetor's Counsel's.
// The active player holds nine cards.
func TestRule613_11_RulesAboutTheMaximumHandSizeApplyInTimestampOrder(t *testing.T) {
	t.Parallel()

	put := func(p model.PlayerID, name string) func(*testing.T, *engine.Game) {
		return func(_ *testing.T, g *engine.Game) { engine.PutOntoBattlefield(g, p, name) }
	}
	tests := []struct {
		name   string
		first  func(*testing.T, *engine.Game)
		second func(*testing.T, *engine.Game)
		want   int
	}{
		{name: "Reliquary_Tower_then_Null_Profusion", first: put(activePlayer, "Reliquary Tower"), second: put(activePlayer, "Null Profusion"), want: 2},
		{name: "Null_Profusion_then_Reliquary_Tower", first: put(activePlayer, "Null Profusion"), second: put(activePlayer, "Reliquary Tower"), want: 9},
		{name: "Null_Profusion_then_Gnat_Miser_of_an_opponent", first: put(activePlayer, "Null Profusion"), second: put(0, "Gnat Miser"), want: 1},
		{name: "Gnat_Miser_of_an_opponent_then_Null_Profusion", first: put(0, "Gnat Miser"), second: put(activePlayer, "Null Profusion"), want: 2},
		{name: "Null_Profusion_then_Praetors_Counsel", first: put(activePlayer, "Null Profusion"), second: mustResolvePraetorsCounsel, want: 9},
		{name: "Praetors_Counsel_then_Null_Profusion", first: mustResolvePraetorsCounsel, second: put(activePlayer, "Null Profusion"), want: 2},
		{name: "Praetors_Counsel_then_Gnat_Miser_of_an_opponent", first: mustResolvePraetorsCounsel, second: put(0, "Gnat Miser"), want: 9},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := cleanupGame(t, discardRecorder{asked: new([]choices.Choice)}, [2]int{3, 9})
			tc.first(t, g)
			tc.second(t, g)
			endTurn(t, g)

			if got := len(g.Hand(activePlayer)); got != tc.want {
				t.Errorf("Hand(1) holds %d cards, want %d", got, tc.want)
			}
		})
	}
}

// TestRule109_5_YourMaximumHandSizeIsThatOfTheControllerOfThePermanent checks 109.5, 402.2: once player 0 controls the active player's Null Profusion through Confiscate, "Your maximum hand size is two"
// is about player 0, and the active player, who holds nine cards, discards down to seven.
func TestRule109_5_YourMaximumHandSizeIsThatOfTheControllerOfThePermanent(t *testing.T) {
	t.Parallel()

	g := cleanupGame(t, discardRecorder{asked: new([]choices.Choice)}, [2]int{3, 9})
	profusion := engine.PutOntoBattlefield(g, activePlayer, "Null Profusion")
	mustAttach(t, g, engine.PutOntoBattlefield(g, 0, "Confiscate"), profusion)
	endTurn(t, g)

	if got := len(g.Hand(activePlayer)); got != 7 {
		t.Errorf("Hand(1) holds %d cards, want 7", got)
	}
}

// TestRule613_7a_AGrantedRuleAboutTheMaximumHandSizeHasTheTimestampOfItsGrant checks 613.7a, 613.11: an effect grants Grizzly Bears "You have no maximum hand size" after Null Profusion
// has entered, so the granted ability's rule applies after Null Profusion's "Your maximum hand size is two", though the Bears entered before it, and the active player keeps the nine cards they hold.
// No card of the catalog grants an ability with a rule whose order matters, so the enchantment that grants it is of the test's own.
func TestRule613_7a_AGrantedRuleAboutTheMaximumHandSizeHasTheTimestampOfItsGrant(t *testing.T) {
	t.Parallel()

	g := cleanupGame(t, discardRecorder{asked: new([]choices.Choice)}, [2]int{3, 9})
	engine.PutOntoBattlefield(g, activePlayer, "Grizzly Bears")
	engine.PutOntoBattlefield(g, activePlayer, "Null Profusion")
	noMaximum := model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{Players: model.You()}}}}}
	engine.PutCardOntoBattlefield(g, activePlayer, model.Permanent(model.CopiableValues{
		Name: "Test Standard", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
			Mods:    []model.Mod{model.GrantAbility{Ability: noMaximum}},
		}}},
	}))
	endTurn(t, g)

	if got := len(g.Hand(activePlayer)); got != 9 {
		t.Errorf("Hand(1) holds %d cards, want 9", got)
	}
}

// TestRule608_2n_PraetorsCounselReturnsTheGraveyardToTheHandAndExilesItself checks 608.2n, 400.7: Praetor's Counsel returns every card of its controller's graveyard to their hand,
// and is exiled rather than put into the graveyard as it finishes resolving; the other player's graveyard stays as it is.
func TestRule608_2n_PraetorsCounselReturnsTheGraveyardToTheHandAndExilesItself(t *testing.T) {
	t.Parallel()

	g := cleanupGame(t, discardRecorder{asked: new([]choices.Choice)}, [2]int{0, 0})
	engine.PutInGraveyard(g, activePlayer, "Grizzly Bears")
	engine.PutInGraveyard(g, activePlayer, "Island")
	engine.PutInGraveyard(g, 0, "Swamp")
	held := names(g, g.Hand(activePlayer)) // the card drawn in the draw step
	mustResolvePraetorsCounsel(t, g)

	if got, want := names(g, g.Hand(activePlayer)), slices.Concat(held, []string{"Grizzly Bears", "Island"}); !slices.Equal(got, want) {
		t.Errorf("Hand(1) = %q, want %q", got, want)
	}
	if got := names(g, g.Graveyard(activePlayer)); len(got) != 0 {
		t.Errorf("Graveyard(1) = %q, want none: the cards returned, and Praetor's Counsel was exiled", got)
	}
	if got, want := names(g, g.Exile()), []string{"Praetor's Counsel"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Swamp"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// mustResolvePraetorsCounsel casts Praetor's Counsel for the active player of a cleanup game and resolves it ("Return all cards from your graveyard to your hand. Exile Praetor's Counsel.
// You have no maximum hand size for the rest of the game.").
func mustResolvePraetorsCounsel(t *testing.T, g *engine.Game) {
	t.Helper()

	mustCastWith(t, g, activePlayer, "Praetor's Counsel", engine.CastChoices{}, model.ColorGreen, model.ColorGreen, model.ColorGreen,
		model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless)
	passAll(t, g)
	if len(g.Stack()) != 0 {
		t.Fatalf("Stack() = %v after every player passed, want Praetor's Counsel resolved", g.Stack())
	}
}
