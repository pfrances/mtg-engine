package engine_test

// The choices of the replacement effects of one event that affects objects of several players, made in APNAP order (616.1, 101.4).

import (
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// commanderOnBattlefield is a commander put onto the battlefield: its owner's, under its controller's control.
type commanderOnBattlefield struct{ owner, controller model.PlayerID }

// TestRule616_1_TheOwnersOfReturnedCommandersChooseInAPNAPOrder checks 616.1, 101.4, 903.9b: player 1, the active player of a game of three, casts Evacuation,
// which returns every creature to its owner's hand at once. The owner of each commander chooses whether it goes to the command zone instead, and those choices,
// made at the same time, are made in APNAP order of the players who make them (1, 2, then 0): neither in the order the commanders entered the battlefield
// nor in the order of their controllers, the owner of a commander another player controls choosing for it.
func TestRule616_1_TheOwnersOfReturnedCommandersChooseInAPNAPOrder(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		commanders []commanderOnBattlefield // in the order they enter the battlefield
		want       []model.PlayerID
	}{
		{
			name:       "own_commanders",
			commanders: []commanderOnBattlefield{{owner: 0, controller: 0}, {owner: 2, controller: 2}, {owner: 1, controller: 1}},
			want:       []model.PlayerID{1, 2, 0},
		},
		{
			name:       "commander_another_player_controls",
			commanders: []commanderOnBattlefield{{owner: 0, controller: 0}, {owner: 2, controller: 0}},
			want:       []model.PlayerID{2, 0},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []model.PlayerID
			commanders := []string{atraxa, "Kudo, King Among Bears", "Tobias Andrion"} // different names, which the legend rule leaves under one player's control (704.5j)
			decks := commanderDecks(commanders...)
			for p := range decks {
				decks[p].Library = []string{"Island", "Island", "Island"}
			}
			cfg := engine.Config{Chooser: picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action != model.ActionReturnToCommandZone {
					return nil
				}
				asked = append(asked, c.Player)
				return []int{0}
			}}}
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 2, model.StepPrecombatMain)
			for _, c := range tc.commanders {
				engine.PutCommanderOntoBattlefield(g, c.owner, c.controller)
			}

			mustCastWith(t, g, 1, "Evacuation", engine.CastChoices{}, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
			passAll(t, g)

			if !slices.Equal(asked, tc.want) {
				t.Errorf("players asked to put their commander into the command zone = %v, want %v", asked, tc.want)
			}
			for _, c := range tc.commanders {
				if got, want := names(g, g.CommandZone(c.owner)), commanders[c.owner:c.owner+1]; !slices.Equal(got, want) {
					t.Errorf("CommandZone(%d) = %q, want %q", c.owner, got, want)
				}
			}
		})
	}
}

// TestRule616_1_TheControllersOfProliferatedCreaturesOrderTheirReplacementsInAPNAPOrder checks 616.1, 101.4, 701.34a: player 1, the active player, proliferates
// with Steady Progress, putting a +1/+1 counter on a creature of each player at once. Two replacement effects apply to each: Vorinclex's (player 0's, halving the counters
// an opponent puts) and the Conclave Mentor of the creature's controller. Each controller orders those of their creature, player 1 before player 0,
// though player 0's creature entered the battlefield first.
func TestRule616_1_TheControllersOfProliferatedCreaturesOrderTheirReplacementsInAPNAPOrder(t *testing.T) {
	t.Parallel()

	type ask struct {
		player model.PlayerID
		object model.ObjectID
	}
	var asked []ask
	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionApplyReplacement {
			asked = append(asked, ask{c.Player, c.Object})
			return []int{0}
		}
		if c.Purpose.Action != model.ActionProliferate {
			return nil
		}
		all := make([]int, len(c.Options))
		for i := range all {
			all[i] = i
		}
		return all
	}}
	g := mustNewGameInMainPhaseWith(t, chooser)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, vorinclex)
	theirs := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, theirs, model.CounterKindPlusOnePlusOne, 1)
	engine.PutOntoBattlefield(g, 0, "Conclave Mentor")
	ours := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutCounters(g, ours, model.CounterKindPlusOnePlusOne, 1)
	engine.PutOntoBattlefield(g, 1, "Conclave Mentor")

	mustCastWith(t, g, 1, "Steady Progress", engine.CastChoices{}, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g)

	if want := []ask{{1, ours}, {0, theirs}}; !slices.Equal(asked, want) {
		t.Errorf("counter replacements ordered (player, creature) = %v, want %v", asked, want)
	}
}

// TestRule616_1_TheControllersOfDyingCreaturesOrderTheirReplacementsInAPNAPOrder checks 616.1, 101.4, 700.4: in a game of three, player 1, the active player,
// casts Scorching Dragonfire twice at the Hill Giant of player 0 and twice at the one of player 2, each grown to 7/7 by four +1/+1 counters: each Giant survives
// with two effects that exile it instead if it would die this turn. Then both die at once, destroyed by Rout or put into their graveyards by the state-based action
// that Toxic Deluge makes them toughness 0 for (704.5f). Each controller chooses which of the two effects applies to their own Giant, player 2 before player 0,
// though player 0's Giant entered the battlefield first.
func TestRule616_1_TheControllersOfDyingCreaturesOrderTheirReplacementsInAPNAPOrder(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		cast func(t *testing.T, g *engine.Game)
	}{
		{name: "rout", cast: func(t *testing.T, g *engine.Game) {
			t.Helper()
			mustCastWith(t, g, 1, "Rout", engine.CastChoices{}, model.ColorColorless, model.ColorColorless, model.ColorColorless, W, W)
		}},
		{name: "toxic_deluge", cast: func(t *testing.T, g *engine.Game) {
			t.Helper()
			mana := slices.Repeat([]model.Color{model.ColorColorless}, 9)
			mustCastWith(t, g, 1, "Toxic Deluge", engine.CastChoices{X: 7}, append(mana, B)...)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []choices.Choice
			g := newThreePlayerGame(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action != model.ActionApplyReplacement {
					return nil
				}
				asked = append(asked, c)
				return []int{0}
			}})
			mustPassUntil(t, g, 2, model.StepPrecombatMain)
			giants := []model.ObjectID{engine.PutOntoBattlefield(g, 0, "Hill Giant"), engine.PutOntoBattlefield(g, 2, "Hill Giant")}
			for _, giant := range giants {
				engine.PutCounters(g, giant, model.CounterKindPlusOnePlusOne, 4)
				for range 2 {
					mustCastWith(t, g, 1, "Scorching Dragonfire", engine.CastChoices{Targets: oneEach(model.TargetObject(giant))}, model.ColorColorless, R)
					resolveStack(t, g)
				}
			}

			tc.cast(t, g)
			resolveStack(t, g)

			var got []model.PlayerID
			for _, c := range asked {
				got = append(got, c.Player)
			}
			if want := []model.PlayerID{2, 0}; !slices.Equal(got, want) {
				t.Errorf("players who chose the replacement to apply to their Giant = %v, want %v", got, want)
			}
			if got := names(g, g.Exile()); !slices.Equal(got, []string{"Hill Giant", "Hill Giant"}) {
				t.Errorf("Exile() = %q, want both Hill Giants", got)
			}
		})
	}
}

// TestRule616_1_TheControllersOfEnteringPermanentsMakeAllTheirChoicesInAPNAPOrder checks 616.1, 616.2, 101.4, 614.1c, 122.6: in a game of three, player 1, the active
// player, casts Open the Vaults, which returns a Darksteel Myr of player 0 and one of player 2 to the battlefield at once. Each of them controls two Master Biomancers,
// two effects modifying how their Myr enters, and Conclave Mentor and Vorinclex, two modifying the counters it enters with: all choices of the replacement of its entering.
// Player 2 makes both of theirs before player 0 makes any.
func TestRule616_1_TheControllersOfEnteringPermanentsMakeAllTheirChoicesInAPNAPOrder(t *testing.T) {
	t.Parallel()

	type ask struct {
		player   model.PlayerID
		counters bool // a choice among the effects modifying the counters it enters with, not how it enters
	}
	var asked []ask
	g := newThreePlayerGame(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionApplyReplacement {
			return nil
		}
		asked = append(asked, ask{c.Player, strings.Contains(c.Options[0].Text, "would put") || strings.Contains(c.Options[0].Text, "would be put")})
		return []int{0}
	}})
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	for _, p := range []model.PlayerID{0, 2} {
		engine.PutOntoBattlefield(g, p, "Master Biomancer")
		engine.PutOntoBattlefield(g, p, "Master Biomancer")
		engine.PutOntoBattlefield(g, p, "Conclave Mentor")
		engine.PutOntoBattlefield(g, p, vorinclex)
		engine.PutInGraveyard(g, p, "Darksteel Myr")
	}

	mustCastWith(t, g, 1, "Open the Vaults", engine.CastChoices{}, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless, W, W)
	resolveStack(t, g)

	if want := []ask{{2, false}, {2, true}, {2, true}, {0, false}, {0, true}, {0, true}}; !slices.Equal(asked, want) {
		t.Errorf("replacement choices (player, about counters) = %v, want %v", asked, want)
	}
}
