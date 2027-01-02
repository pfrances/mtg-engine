package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const negativeZonePortal = "Negative Zone Portal"

// TestNegativeZonePortalDrawsForACreatureCard checks "{2}, {T}: Exile target card from an opponent's graveyard. If it's a creature card, draw a card".
func TestNegativeZonePortalDrawsForACreatureCard(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		card  string
		drawn int
	}{
		"creature":    {card: "Grizzly Bears", drawn: 1},
		"noncreature": {card: "Opt"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustPortalGame(t, 1, nil, tc.card)
			mustActivateAndResolve(t, g, negativeZonePortal, 0, model.Target{Object: g.Graveyard(1)[0]})
			if got := len(g.Hand(0)); got != tc.drawn || len(g.Graveyard(1)) != 0 || len(g.Exile()) != 1 {
				t.Errorf("hand = %d, graveyard of player 1 = %d, exile = %d, want %d, 0, 1", got, len(g.Graveyard(1)), len(g.Exile()), tc.drawn)
			}
		})
	}
}

// TestNegativeZonePortalTargetsOnlyAnOpponentsGraveyard checks "from an opponent's graveyard".
func TestNegativeZonePortalTargetsOnlyAnOpponentsGraveyard(t *testing.T) {
	t.Parallel()

	g := mustPortalGame(t, 1, nil, "Grizzly Bears")
	assertCantActivate(t, g, negativeZonePortal, 0, engine.CastChoices{Targets: [][]model.Target{{{Object: g.Graveyard(0)[0]}}}})
}

// TestNegativeZonePortalFlipsACoinWithFourCreatureCards checks "At the beginning of your upkeep, if there are four or more creature cards exiled with this artifact,
// flip a coin." (603.4): three creature cards and another card aren't enough. You call the side (705.2), and the game's seed decides the flip (705.1), so that of the
// two calls one wins and the other loses: "If you lose the flip, sacrifice this artifact and return a card exiled with it at random to its owner's hand".
func TestNegativeZonePortalFlipsACoinWithFourCreatureCards(t *testing.T) {
	t.Parallel()

	three := []string{"Grizzly Bears", "Hill Giant", "Darksteel Myr", "Opt"}
	four := []string{"Grizzly Bears", "Hill Giant", "Darksteel Myr", "Llanowar Elves"}
	for _, tc := range []struct {
		name      string
		graveyard []string
		callers   []model.PlayerID // who is asked to call, in each game
		losses    int              // among the games of the two calls
	}{
		{name: "three_creature_cards", graveyard: three},
		{name: "four_creature_cards", graveyard: four, callers: []model.PlayerID{0}, losses: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			losses := 0
			for side := range 2 {
				var called []model.PlayerID
				g := mustPortalGame(t, 1, coinCaller{side: side, called: &called}, tc.graveyard...)
				mustExileWithThePortal(t, g)

				lost := !slices.Contains(names(g, g.Permanents(0)), negativeZonePortal)
				returned := len(tc.graveyard) - len(g.Exile())
				if lost {
					losses++
				}
				if lost != (returned == 1) {
					t.Errorf("side %d: sacrificed %v, cards returned %d, want one card returned if and only if it is sacrificed", side, lost, returned)
				}
				if !slices.Equal(called, tc.callers) {
					t.Errorf("side %d: players asked to call = %v, want %v", side, called, tc.callers)
				}
			}
			if losses != tc.losses {
				t.Errorf("losses among the two calls = %d, want %d", losses, tc.losses)
			}
		})
	}
}

// TestNegativeZonePortalCountsTheCardsExiledWithItAlone checks "exiled with this artifact": with three creature cards it exiled and one Swords to Plowshares did,
// no coin is flipped.
func TestNegativeZonePortalCountsTheCardsExiledWithItAlone(t *testing.T) {
	t.Parallel()

	var called []model.PlayerID
	s := portalStart("Grizzly Bears", "Hill Giant", "Darksteel Myr")
	s.Players[0].Hand = []string{"Swords to Plowshares"}
	s.Battlefield = append(s.Battlefield, append(permanentsNamed("Plains"), theirs("Llanowar Elves")...)...)
	g := mustGameConfiguredAt(t, engine.Config{Format: model.FormatNoCommander, Seed: 1, Chooser: coinCaller{called: &called}}, s)
	mustCast(t, g, "Swords to Plowshares", model.TargetObject(mustPermanentNamed(t, g, 1, "Llanowar Elves").ID))
	mustResolveStack(t, g)

	mustExileWithThePortal(t, g)

	if len(g.Exile()) != 4 || len(called) != 0 {
		t.Errorf("%d cards in exile and players asked to call = %v, want 4 and none", len(g.Exile()), called)
	}
}

// TestNegativeZonePortalCostsTwoManaAndItsTap checks "{2}, {T}": one mana doesn't activate it, and neither does four once it is tapped.
func TestNegativeZonePortalCostsTwoManaAndItsTap(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		islands   int
		activated int // times before
	}{
		{name: "one_mana", islands: 1},
		{name: "tapped", islands: 4, activated: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := portalStart("Grizzly Bears", "Hill Giant")
			s.Battlefield = append(permanentsNamed(negativeZonePortal), lands("Island", tc.islands)...)
			g := mustGameAt(t, s)
			for range tc.activated {
				mustActivateAndResolve(t, g, negativeZonePortal, 0, model.Target{Object: g.Graveyard(1)[0]})
			}

			assertCantActivate(t, g, negativeZonePortal, 0, engine.CastChoices{Targets: [][]model.Target{{{Object: g.Graveyard(1)[0]}}}})
		})
	}
}

// TestNegativeZonePortalReturnsACardAtRandom checks "return a card exiled with it at random to its owner's hand": which card depends on the seed.
func TestNegativeZonePortalReturnsACardAtRandom(t *testing.T) {
	t.Parallel()

	four := []string{"Grizzly Bears", "Hill Giant", "Darksteel Myr", "Llanowar Elves"}
	returned := map[string]bool{}
	for seed := range uint64(12) {
		var called []model.PlayerID
		g := mustPortalGame(t, seed, coinCaller{called: &called}, four...)
		mustExileWithThePortal(t, g)
		for _, name := range names(g, g.Hand(1)) {
			if slices.Contains(four, name) {
				returned[name] = true
			}
		}
	}
	if len(returned) < 2 {
		t.Errorf("cards returned over 12 seeds = %v, want several different ones", returned)
	}
}

// portalStart is a game in which player 0 has the Portal, and what has them use it once each turn, and player 1 has the cards in their graveyard.
func portalStart(graveyard ...string) engine.Start {
	island := make([]string, 20)
	for i := range island {
		island[i] = "Island"
	}
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary(island...), Graveyard: []string{"Hill Giant"}},
			{Life: 20, Library: engine.NewLibrary(island...), Graveyard: graveyard},
		},
		Battlefield: permanentsNamed(negativeZonePortal, "Sol Ring", "Unwinding Clock"),
	}
}

// mustPortalGame starts the game of [portalStart] with the seed and the chooser.
func mustPortalGame(t *testing.T, seed uint64, chooser engine.Chooser, graveyard ...string) *engine.Game {
	t.Helper()

	return mustGameConfiguredAt(t, engine.Config{Format: model.FormatNoCommander, Seed: seed, Chooser: chooser}, portalStart(graveyard...))
}

// mustExileWithThePortal has player 0 use the Portal on each card of player 1's graveyard, one each turn, then go on to the end of their next upkeep.
func mustExileWithThePortal(t *testing.T, g *engine.Game) {
	t.Helper()

	for _, card := range g.Graveyard(1) {
		if g.ActivePlayer() != 0 {
			g.PassPriority() // player 0 gets priority after the active player
		}
		mustActivateAndResolve(t, g, negativeZonePortal, 0, model.Target{Object: card})
		mustPassTo(t, g, g.Turn()+1, model.StepUpkeep)
	}
	for g.ActivePlayer() != 0 {
		mustPassTo(t, g, g.Turn()+1, model.StepUpkeep)
	}
	mustResolveStack(t, g)
}

// coinCaller calls the side of the number, 0 being heads, and records who was asked to call.
type coinCaller struct {
	side   int
	called *[]model.PlayerID
}

func (c coinCaller) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action != model.ActionCallCoinFlip {
		return engine.DefaultChooser{}.Choose(v, choice)
	}
	*c.called = append(*c.called, choice.Player)
	return []int{c.side}, true
}
