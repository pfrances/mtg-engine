package engine_test

// PROTOTYPE (explore/cast-pipeline): each scenario puts one card that permits or prohibits casting into a game, and checks what Game.Actions offers
// player 0 for the card it is about, through the five stages. Run it with
//
//	go test ./engine -run TestPrototypePipeline -v
//
// Each line reads: the zone, the cost it is cast for, its total cost, then the permission's source if it isn't the rules, and the values of X if it has X.

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

var zoneNames = map[model.Zone]string{
	model.ZoneHand: "hand", model.ZoneGraveyard: "graveyard", model.ZoneExile: "exile", model.ZoneLibrary: "library", model.ZoneCommand: "command",
}

// castLines returns what Actions offers player p for casting the cards of that name, one line for each way.
func castLines(g *engine.Game, p engine.PlayerID, name string) []string {
	var lines []string
	for _, a := range g.Actions(p) {
		if a.Kind != engine.ActionCast || g.Name(a.Object) != name {
			continue
		}
		cost := a.Way.Cost
		if cost == "" {
			cost = "mana cost"
		}
		line := fmt.Sprintf("%s, %s: %s", zoneNames[a.Way.From], cost, formatCost(a.Cost))
		if a.Via.Source() != 0 {
			line += " via " + g.Name(a.Via.Source())
		}
		if len(a.Optional) > 0 {
			line += fmt.Sprintf(" optional %v", a.Optional)
		}
		if !a.Payable {
			line += " (can't pay)"
		}
		lines = append(lines, line)
	}
	return lines
}

func checkLines(t *testing.T, g *engine.Game, name string, want ...string) {
	t.Helper()
	got := castLines(g, 0, name)
	t.Logf("%-22s %s", name+":", strings.Join(got, " | "))
	if len(got) == 0 {
		t.Logf("%-22s (can't be cast)", "")
	}
	if !slices.Equal(got, want) {
		t.Errorf("cast %s:\n got  %q\n want %q", name, got, want)
	}
}

func mustCastID(t *testing.T, g *engine.Game, p engine.PlayerID, id engine.ObjectID, choices engine.CastChoices, colors ...engine.Color) {
	t.Helper()
	for _, c := range colors {
		engine.AddMana(g, p, c)
	}
	if err := g.CastSpell(p, id, choices); err != nil {
		t.Fatalf("CastSpell(%s): %v", g.Name(id), err)
	}
}

// priorityTo has players pass until player p has priority, in the same step.
func priorityTo(t *testing.T, g *engine.Game, p engine.PlayerID) {
	t.Helper()
	for range g.PlayerCount() {
		if q, ok := g.PriorityPlayer(); ok && q == p {
			return
		}
		g.PassPriority()
	}
	t.Fatalf("player %d never got priority", p)
}

// endStep has players pass until the step is over, so that the priority rounds of mustPassUntil begin with the active player again.
func endStep(g *engine.Game) {
	turn, step := g.Turn(), g.Step()
	for g.Turn() == turn && g.Step() == step {
		g.PassPriority()
	}
}

func lastIn(ids []engine.ObjectID) engine.ObjectID { return ids[len(ids)-1] }

func TestPrototypePipeline(t *testing.T) {
	const W, U, B, R = engine.ColorWhite, engine.ColorBlue, engine.ColorBlack, engine.ColorRed

	t.Run("1 Lurrus: a permission with a filter, a count and a window", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
		engine.PutInGraveyard(g, 0, "Grizzly Bears")
		engine.PutInGraveyard(g, 0, "Timeline Culler")
		checkLines(t, g, "Grizzly Bears", "graveyard, mana cost: {1}{G} via Lurrus of the Dream-Den (can't pay)")
		// Timeline Culler has its own permission for warp, and Lurrus allows its mana cost.
		checkLines(t, g, "Timeline Culler", "graveyard, warp: {B} + 2 life via Timeline Culler (can't pay)", "graveyard, mana cost: {B}{B} via Lurrus of the Dream-Den (can't pay)")
		mustCastID(t, g, 0, lastIn(g.Graveyard(0)), engine.CastChoices{}, B, B) // Timeline Culler for its mana cost: through Lurrus
		mustResolveStack(t, g)
		checkLines(t, g, "Grizzly Bears") // once each turn: used up
	})

	t.Run("1 Two Lurrus: which permission is the player's choice", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
		engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
		engine.PutInGraveyard(g, 0, "Grizzly Bears")
		engine.PutInGraveyard(g, 0, "Grizzly Bears")
		lurrus := "graveyard, mana cost: {1}{G} via Lurrus of the Dream-Den (can't pay)"
		checkLines(t, g, "Grizzly Bears", lurrus, lurrus, lurrus, lurrus) // two cards, two permissions each
		for _, c := range []engine.Color{engine.ColorGreen, engine.ColorGreen, engine.ColorGreen, engine.ColorGreen} {
			engine.AddMana(g, 0, c)
		}
		bears := lastIn(g.Graveyard(0))
		if err := g.CastSpell(0, bears, engine.CastChoices{}); !errors.Is(err, engine.ErrWhichPermission) {
			t.Fatalf("CastSpell(Grizzly Bears) without a permission = %v, want ErrWhichPermission", err)
		}
		var via []engine.Permission
		for _, a := range g.Actions(0) {
			if a.Kind == engine.ActionCast && a.Object == bears {
				via = append(via, a.Via)
			}
		}
		mustCastID(t, g, 0, bears, engine.CastChoices{Via: via[0]})
		mustResolveStack(t, g)
		checkLines(t, g, "Grizzly Bears", "graveyard, mana cost: {1}{G} via Lurrus of the Dream-Den") // the other one is left
		mustCastID(t, g, 0, lastIn(g.Graveyard(0)), engine.CastChoices{})                             // the only one now
	})

	t.Run("1 Kess: exile instead, a replacement that comes with the permission", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Kess, Dissident Mage")
		bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		engine.PutInGraveyard(g, 0, "Swords to Plowshares")
		checkLines(t, g, "Swords to Plowshares", "graveyard, mana cost: {W} via Kess, Dissident Mage (can't pay)")
		mustCastID(t, g, 0, lastIn(g.Graveyard(0)), engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, W)
		mustResolveStack(t, g)
		if names := names(g, g.Exile()); !slices.Contains(names, "Swords to Plowshares") {
			t.Errorf("exile = %v, want Swords to Plowshares there", names)
		}
	})

	t.Run("1 Bolas's Citadel: a required alternative cost given by the permission", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Bolas's Citadel")
		engine.PutOnTopOfLibrary(g, 0, "Lashwhip Predator")
		checkLines(t, g, "Lashwhip Predator", "library, life: {0} + 6 life via Bolas's Citadel")
		engine.PutOntoBattlefield(g, 1, "Trinisphere")
		checkLines(t, g, "Lashwhip Predator", "library, life: {3} + 6 life via Bolas's Citadel (can't pay)")
		engine.PutOntoBattlefield(g, 1, "Drannith Magistrate")
		checkLines(t, g, "Lashwhip Predator") // 101.2: "can't" wins
	})

	t.Run("1 Omniscience: an optional alternative cost from the hand, then the cost stage", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Omniscience")
		engine.PutInHand(g, 0, "Rout")
		checkLines(t, g, "Rout", "hand, mana cost: {3}{W}{W} (can't pay)", "hand, mana cost: {5}{W}{W} optional [0] (can't pay)",
			"hand, free: {0} via Omniscience", "hand, free: {2} via Omniscience optional [0] (can't pay)")
		engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")
		checkLines(t, g, "Rout", "hand, mana cost: {4}{W}{W} (can't pay)", "hand, mana cost: {6}{W}{W} optional [0] (can't pay)",
			"hand, free: {1} via Omniscience (can't pay)", "hand, free: {3} via Omniscience optional [0] (can't pay)")
		engine.PutOntoBattlefield(g, 2, "Trinisphere")
		checkLines(t, g, "Rout", "hand, mana cost: {4}{W}{W} (can't pay)", "hand, mana cost: {6}{W}{W} optional [0] (can't pay)",
			"hand, free: {3} via Omniscience (can't pay)", "hand, free: {3} via Omniscience optional [0] (can't pay)")
	})

	t.Run("1 Garruk's Horde: the top of the library, for the spell's own costs", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Garruk's Horde")
		engine.PutOnTopOfLibrary(g, 0, "Rout")
		checkLines(t, g, "Rout")
		engine.PutOnTopOfLibrary(g, 0, "Nova Hellkite")
		checkLines(t, g, "Nova Hellkite", "library, mana cost: {3}{R}{R} via Garruk's Horde (can't pay)") // not warp: it is from the hand only (702.185a)
	})

	t.Run("1 Light Up the Stage: a permission created by a resolution, for two objects, until the end of your next turn", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOnTopOfLibrary(g, 0, "Grizzly Bears", "Swords to Plowshares")
		mustCastID(t, g, 0, engine.PutInHand(g, 0, "Light Up the Stage")[0], engine.CastChoices{}, R, R, R)
		mustResolveStack(t, g)
		checkLines(t, g, "Swords to Plowshares", "exile, mana cost: {W} via Light Up the Stage (can't pay)")
		checkLines(t, g, "Grizzly Bears", "exile, mana cost: {1}{G} via Light Up the Stage (can't pay)")
		mustPassUntil(t, g, 2, engine.StepPrecombatMain)
		priorityTo(t, g, 0)
		checkLines(t, g, "Swords to Plowshares", "exile, mana cost: {W} via Light Up the Stage (can't pay)")
		checkLines(t, g, "Grizzly Bears") // a creature, on another player's turn
		endStep(g)
		mustPassUntil(t, g, 5, engine.StepPrecombatMain)
		checkLines(t, g, "Grizzly Bears", "exile, mana cost: {1}{G} via Light Up the Stage (can't pay)")
		mustPassUntil(t, g, 6, engine.StepUpkeep)
		priorityTo(t, g, 0)
		checkLines(t, g, "Swords to Plowshares") // over at the end of player 0's next turn
	})

	t.Run("1 and 5 Hostage Taker: another player's card, and mana of any type", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
		mustResolveStack(t, g) // the creature, then its trigger: Grizzly Bears is the only legal target
		checkLines(t, g, "Grizzly Bears", "exile, mana cost: {1}{G} via Hostage Taker (can't pay)")
		engine.AddMana(g, 0, B)
		engine.AddMana(g, 0, B)
		checkLines(t, g, "Grizzly Bears", "exile, mana cost: {1}{G} via Hostage Taker") // {B}{B} pays {1}{G} (609.4b)
	})

	t.Run("2 Rout and Vedalken Orrery: flash for more, flash for free, and a prohibition over both", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutInHand(g, 0, "Rout", "Grizzly Bears")
		mustPassUntil(t, g, 2, engine.StepPrecombatMain)
		priorityTo(t, g, 0)
		checkLines(t, g, "Rout", "hand, mana cost: {5}{W}{W} optional [0] (can't pay)") // 601.3c: paying {2} is the player's choice
		checkLines(t, g, "Grizzly Bears")
		engine.PutOntoBattlefield(g, 0, "Vedalken Orrery")
		checkLines(t, g, "Rout", "hand, mana cost: {3}{W}{W} (can't pay)", "hand, mana cost: {5}{W}{W} optional [0] (can't pay)")
		checkLines(t, g, "Grizzly Bears", "hand, mana cost: {1}{G} (can't pay)")
		engine.PutOntoBattlefield(g, 1, "Teferi, Time Raveler")
		checkLines(t, g, "Rout")
		checkLines(t, g, "Grizzly Bears")
	})

	t.Run("2 Vedalken Orrery: the spell is cast as though it had flash, and doesn't have it (601.3b)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Vedalken Orrery")
		mustPassUntil(t, g, 2, engine.StepPrecombatMain)
		priorityTo(t, g, 0)
		mustCastID(t, g, 0, engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}, engine.ColorGreen, engine.ColorGreen)
		if bears := lastIn(g.Stack()); engine.HasKeyword(g, bears, model.KeywordFlash) {
			t.Errorf("Grizzly Bears cast through Vedalken Orrery has flash on the stack")
		}
	})

	t.Run("2 Lurrus and Vedalken Orrery: a permission from one, the timing from the other", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
		engine.PutInGraveyard(g, 0, "Grizzly Bears")
		mustPassUntil(t, g, 1, engine.StepBeginningOfCombat)
		priorityTo(t, g, 0)
		checkLines(t, g, "Grizzly Bears")
		engine.PutOntoBattlefield(g, 0, "Vedalken Orrery")
		checkLines(t, g, "Grizzly Bears", "graveyard, mana cost: {1}{G} via Lurrus of the Dream-Den (can't pay)")
	})

	t.Run("2 Borne Upon a Wind: as though they had flash, a rule a resolution creates for the turn (611.2c)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutInHand(g, 0, "Grizzly Bears")
		mustCastID(t, g, 0, engine.PutInHand(g, 0, "Borne Upon a Wind")[0], engine.CastChoices{}, U, U)
		mustResolveStack(t, g)
		mustPassUntil(t, g, 1, engine.StepBeginningOfCombat)
		priorityTo(t, g, 0)
		checkLines(t, g, "Grizzly Bears", "hand, mana cost: {1}{G} (can't pay)") // a card it didn't affect as it began
		mustPassUntil(t, g, 2, engine.StepPrecombatMain)
		priorityTo(t, g, 0)
		checkLines(t, g, "Grizzly Bears") // this turn only
	})

	t.Run("2 Teferi, Mage of Zhalfir: flash given to cards in every zone but the battlefield (613.1f, 702.8a)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
		mine := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		theirs := engine.PutInHand(g, 1, "Grizzly Bears")[0]
		onBattlefield := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		for _, c := range []struct {
			name string
			id   engine.ObjectID
			want bool
		}{{"your card in hand", mine, true}, {"an opponent's card", theirs, false}, {"your permanent", onBattlefield, false}} {
			if got := engine.HasKeyword(g, c.id, model.KeywordFlash); got != c.want {
				t.Errorf("%s: has flash = %v, want %v", c.name, got, c.want)
			}
		}
		mustPassUntil(t, g, 2, engine.StepPrecombatMain)
		priorityTo(t, g, 0)
		checkLines(t, g, "Grizzly Bears", "hand, mana cost: {1}{G} (can't pay)")
	})

	t.Run("3 Berserk: the card's own prohibition on timing", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		engine.PutInHand(g, 0, "Berserk")
		checkLines(t, g, "Berserk", "hand, mana cost: {G} (can't pay)")
		mustPassUntil(t, g, 1, engine.StepPostcombatMain)
		checkLines(t, g, "Berserk")
	})

	t.Run("3 Void Winnower: a prohibition the value of X can get around (601.3a)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Void Winnower")
		engine.PutInHand(g, 0, "Grizzly Bears", "Swords to Plowshares", "Stroke of Genius")
		checkLines(t, g, "Grizzly Bears")
		checkLines(t, g, "Swords to Plowshares", "hand, mana cost: {W} (can't pay)")
		checkLines(t, g, "Stroke of Genius", "hand, mana cost: {2}{U} (can't pay)") // X is chosen as it is cast
		for _, c := range []engine.Color{U, U, U, U} {
			engine.AddMana(g, 0, c)
		}
		id := inHand(t, g, 0, "Stroke of Genius")
		if err := g.CastSpell(0, id, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(0)), X: 1}); err == nil {
			t.Errorf("CastSpell(Stroke of Genius, X=1) = nil, want an error: its mana value would be 4")
		}
		mustCastID(t, g, 0, id, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(0)), X: 0})
	})

	t.Run("3 Gaddock Teeg: a prohibition on any player, on what the spell is", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Gaddock Teeg")
		engine.PutInHand(g, 0, "Stroke of Genius", "Rout", "Lashwhip Predator", "Swords to Plowshares")
		// Listed, as X isn't chosen yet (601.3a), though no value of X gets around Teeg: casting it goes back (601.2e).
		checkLines(t, g, "Stroke of Genius", "hand, mana cost: {2}{U} (can't pay)")
		for _, c := range []engine.Color{U, U, U, U} {
			engine.AddMana(g, 0, c)
		}
		stroke := inHand(t, g, 0, "Stroke of Genius")
		if err := g.CastSpell(0, stroke, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(0)), X: 1}); !errors.Is(err, engine.ErrProhibited) {
			t.Errorf("CastSpell(Stroke of Genius, X=1) = %v, want ErrProhibited", err)
		}
		checkLines(t, g, "Rout")
		checkLines(t, g, "Lashwhip Predator", "hand, mana cost: {4}{G}{G} (can't pay)")
		checkLines(t, g, "Swords to Plowshares", "hand, mana cost: {W} (can't pay)")
	})

	t.Run("3 Rule of Law: a prohibition that counts", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Rule of Law")
		bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		engine.PutInHand(g, 0, "Swords to Plowshares")
		mustCastID(t, g, 0, engine.PutInHand(g, 0, "Swords to Plowshares")[0], engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, W)
		checkLines(t, g, "Swords to Plowshares")
	})

	t.Run("3 Silence and Grand Abolisher: prohibitions for a while", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Grand Abolisher")
		engine.PutInHand(g, 0, "Swords to Plowshares")
		checkLines(t, g, "Swords to Plowshares", "hand, mana cost: {W} (can't pay)")
		mustPassUntil(t, g, 2, engine.StepPrecombatMain)
		priorityTo(t, g, 0)
		checkLines(t, g, "Swords to Plowshares") // during player 1's turn
		endStep(g)
		mustPassUntil(t, g, 3, engine.StepPrecombatMain)
		mustCastID(t, g, 2, engine.PutInHand(g, 2, "Silence")[0], engine.CastChoices{}, W)
		mustResolveStack(t, g)
		priorityTo(t, g, 0)
		checkLines(t, g, "Swords to Plowshares") // player 2 cast Silence
		endStep(g)
		mustPassUntil(t, g, 4, engine.StepUpkeep)
		priorityTo(t, g, 0)
		checkLines(t, g, "Swords to Plowshares", "hand, mana cost: {W} (can't pay)")
	})

	t.Run("4 Trinisphere: it applies to the total cost, so only while it is untapped", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		sphere := engine.PutOntoBattlefield(g, 1, "Trinisphere")
		engine.PutInHand(g, 0, "Swords to Plowshares", "Timeline Culler")
		checkLines(t, g, "Swords to Plowshares", "hand, mana cost: {2}{W} (can't pay)")
		checkLines(t, g, "Timeline Culler", "hand, mana cost: {1}{B}{B} (can't pay)", "hand, warp: {2}{B} + 2 life via Timeline Culler (can't pay)")
		engine.Tap(g, sphere)
		checkLines(t, g, "Swords to Plowshares", "hand, mana cost: {W} (can't pay)")
	})
}
