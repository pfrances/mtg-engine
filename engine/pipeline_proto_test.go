package engine_test

// PROTOTYPE (explore/cast-pipeline): each scenario puts one card that permits or prohibits casting into a game, and checks what Game.Actions offers
// player 0 for the card it is about, through the five stages. Run it with
//
//	go test ./engine -run TestPrototypePipeline -v
//
// Each line reads: the zone, the cost it is cast for, its total cost, then the permission's source if it isn't the rules, and the values of X
// if the rules allow only some.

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
		if !a.X.Any() {
			line += " X " + a.X.String()
		}
		if a.Way.As != "" {
			line += " as " + a.Way.As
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
			"hand, without paying its mana cost: {0} via Omniscience", "hand, without paying its mana cost: {2} via Omniscience optional [0] (can't pay)")
		engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")
		checkLines(t, g, "Rout", "hand, mana cost: {4}{W}{W} (can't pay)", "hand, mana cost: {6}{W}{W} optional [0] (can't pay)",
			"hand, without paying its mana cost: {1} via Omniscience (can't pay)", "hand, without paying its mana cost: {3} via Omniscience optional [0] (can't pay)")
		engine.PutOntoBattlefield(g, 2, "Trinisphere")
		checkLines(t, g, "Rout", "hand, mana cost: {4}{W}{W} (can't pay)", "hand, mana cost: {6}{W}{W} optional [0] (can't pay)",
			"hand, without paying its mana cost: {3} via Omniscience (can't pay)", "hand, without paying its mana cost: {3} via Omniscience optional [0] (can't pay)")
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
		checkLines(t, g, "Stroke of Genius", "hand, mana cost: {2}{U} X even (can't pay)") // its mana value is 3 + X
		for _, c := range []engine.Color{U, U, U, U} {
			engine.AddMana(g, 0, c)
		}
		id := inHand(t, g, 0, "Stroke of Genius")
		err := g.CastSpell(0, id, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(0)), X: 1})
		wantProhibitedBy(t, g, err, "Void Winnower", "Your opponents can't cast spells with even mana values.")
		mustCastID(t, g, 0, id, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(0)), X: 0})
	})

	t.Run("3 Gaddock Teeg: a prohibition on any player, on what the spell is", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Gaddock Teeg")
		engine.PutInHand(g, 0, "Stroke of Genius", "Rout", "Lashwhip Predator", "Swords to Plowshares")
		// No value of X gets around "{X} in their mana costs" (601.3a).
		checkLines(t, g, "Stroke of Genius")
		for _, c := range []engine.Color{U, U, U, U} {
			engine.AddMana(g, 0, c)
		}
		stroke := inHand(t, g, 0, "Stroke of Genius")
		err := g.CastSpell(0, stroke, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(0)), X: 0})
		wantProhibitedBy(t, g, err, "Gaddock Teeg", "Noncreature spells with {X} in their mana costs can't be cast.")
		checkLines(t, g, "Rout")
		checkLines(t, g, "Lashwhip Predator", "hand, mana cost: {4}{G}{G} (can't pay)")
		checkLines(t, g, "Swords to Plowshares", "hand, mana cost: {W} (can't pay)")
	})

	t.Run("3 Lavinia and Void Winnower: the values of X that get around both (601.3a)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Lavinia, Azorius Renegade")
		for range 3 {
			engine.PutOntoBattlefield(g, 0, "Island")
		}
		engine.PutInHand(g, 0, "Stroke of Genius")
		checkLines(t, g, "Stroke of Genius", "hand, mana cost: {2}{U} X 0") // 3 + X no more than 3 lands
		for range 3 {
			engine.PutOntoBattlefield(g, 0, "Island")
		}
		checkLines(t, g, "Stroke of Genius", "hand, mana cost: {2}{U} X 0, 1, 2, 3")
		engine.PutOntoBattlefield(g, 1, "Void Winnower")
		checkLines(t, g, "Stroke of Genius", "hand, mana cost: {2}{U} X 0, 2") // and odd
		err := g.CastSpell(0, inHand(t, g, 0, "Stroke of Genius"), engine.CastChoices{Targets: oneEach(engine.TargetPlayer(0)), X: 4})
		wantProhibitedBy(t, g, err, "Lavinia, Azorius Renegade", "Each opponent can't cast noncreature spells with mana value greater than the number of lands that player controls.")
	})

	// A noncreature spell with mana value 2 + X, which no card of the catalog is.
	xSorcery := func() *engine.CardDef {
		return &engine.CardDef{Name: "X Sorcery", Cost: engine.ManaCost{Symbols: engine.Mana{U: 2}, X: 1}, Types: engine.NewTypeSet(engine.CardTypeSorcery)}
	}
	const winnower = "Your opponents can't cast spells with even mana values."
	const lavinia = "Each opponent can't cast noncreature spells with mana value greater than the number of lands that player controls."

	t.Run("3 Void Winnower: whether the spell can be paid for is with the least X it may be cast with", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Void Winnower")
		engine.PutCardInHand(g, 0, xSorcery())
		engine.AddMana(g, 0, U)
		engine.AddMana(g, 0, U)
		checkLines(t, g, "X Sorcery", "hand, mana cost: {U}{U} X odd (can't pay)") // X = 0 gives mana value 2, which is even
		engine.AddMana(g, 0, U)
		checkLines(t, g, "X Sorcery", "hand, mana cost: {U}{U} X odd")
	})

	t.Run("3 Lavinia and Void Winnower: a refusal says every rule that prohibits the spell", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Lavinia, Azorius Renegade")
		engine.PutOntoBattlefield(g, 1, "Void Winnower")
		engine.PutOntoBattlefield(g, 0, "Island")
		id := engine.PutCardInHand(g, 0, xSorcery())
		checkLines(t, g, "X Sorcery")                       // 2 + X is always more than 1 land
		err := g.CastSpell(0, id, engine.CastChoices{X: 0}) // mana value 2: more than 1 land, and even
		wantProhibitedBy(t, g, err, "Lavinia, Azorius Renegade", lavinia, "Void Winnower", winnower)
		for range 3 {
			engine.PutOntoBattlefield(g, 0, "Island")
		}
		checkLines(t, g, "X Sorcery", "hand, mana cost: {U}{U} X 1") // 2 + X no more than 4 lands, and odd
		err = g.CastSpell(0, id, engine.CastChoices{X: 2})           // mana value 4: Lavinia allows it
		wantProhibitedBy(t, g, err, "Void Winnower", winnower)
		err = g.CastSpell(0, id, engine.CastChoices{X: 3}) // mana value 5: odd
		wantProhibitedBy(t, g, err, "Lavinia, Azorius Renegade", lavinia)
	})

	t.Run("3 A rule that reads X in its filter is a card written wrong, however high the threshold", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		def := xSorcery()
		def.Own.Prohibitions = []model.CastProhibition{{Spells: func(_ model.View, c model.Casting) bool { return c.Spell.ManaValue() >= 500 }, Text: "Test: mana value 500 or greater."}}
		engine.PutCardInHand(g, 0, def)
		defer func() {
			if recover() == nil {
				t.Error("Actions() with a filter that reads X didn't stop")
			}
		}()
		g.Actions(0)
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

	t.Run("1 Bonecrusher Giant: the card or its Adventure, each with its own characteristics (716.3a)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutInHand(g, 0, "Bonecrusher Giant")
		checkLines(t, g, "Bonecrusher Giant", "hand, mana cost: {2}{R} (can't pay)", "hand, mana cost: {1}{R} as Stomp (can't pay)")
		mustPassUntil(t, g, 2, engine.StepPrecombatMain)
		priorityTo(t, g, 0)
		checkLines(t, g, "Bonecrusher Giant", "hand, mana cost: {1}{R} as Stomp (can't pay)") // Stomp is an instant
	})

	t.Run("1 Bonecrusher Giant from a graveyard: a permission for creature spells allows the card, not Stomp (716.3a)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutInGraveyard(g, 0, "Bonecrusher Giant")
		engine.AllowFromGraveyard(g, 0, func(_ model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeCreature) })
		checkLines(t, g, "Bonecrusher Giant", "graveyard, mana cost: {2}{R} (can't pay)")
	})

	t.Run("1 Stomp: an Adventure is exiled as it resolves, and its card may be cast from there, not as an Adventure (716.3d)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		giant := engine.PutInHand(g, 0, "Bonecrusher Giant")[0]
		life := g.Life(1)
		mustCastID(t, g, 0, giant, engine.CastChoices{Way: engine.CastWay{As: "Stomp"}, Targets: oneEach(engine.TargetPlayer(1))}, R, R)
		if stomp := lastIn(g.Stack()); g.Name(stomp) != "Stomp" || engine.ManaValue(g, stomp) != 2 {
			t.Errorf("on the stack: %s with mana value %d, want Stomp with 2 (716.3b)", g.Name(stomp), engine.ManaValue(g, stomp))
		}
		mustResolveStack(t, g)
		if got := g.Life(1); got != life-2 {
			t.Errorf("Life(1) = %d, want %d", got, life-2)
		}
		if len(g.Exile()) != 1 || g.Name(g.Exile()[0]) != "Bonecrusher Giant" {
			t.Fatalf("Exile() = %q, want the Bonecrusher Giant", names(g, g.Exile()))
		}
		checkLines(t, g, "Bonecrusher Giant", "exile, mana cost: {2}{R} (can't pay)")
	})

	t.Run("1 and 3 Far // Away: a half, or both fused from the hand, each with its own mana value (709.3a, 702.102)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		card := engine.PutInHand(g, 0, "Far // Away")[0]
		if got := engine.ManaValue(g, card); got != 5 {
			t.Errorf("ManaValue(Far // Away in hand) = %d, want 5, its halves' combined (709.4b)", got)
		}
		checkLines(t, g, "Far // Away", "hand, mana cost: {1}{U} as Far (can't pay)", "hand, mana cost: {2}{B} as Away (can't pay)",
			"hand, mana cost: {3}{U}{B} as fused (can't pay)")
		teeg := engine.PutOntoBattlefield(g, 1, "Gaddock Teeg") // noncreature, mana value 4 or greater: 2 and 3 get by, 5 doesn't
		checkLines(t, g, "Far // Away", "hand, mana cost: {1}{U} as Far (can't pay)", "hand, mana cost: {2}{B} as Away (can't pay)")
		for _, c := range []engine.Color{U, U, B, B, B} {
			engine.AddMana(g, 0, c)
		}
		err := g.CastSpell(0, card, engine.CastChoices{Way: engine.CastWay{As: "fused"}})
		wantProhibitedBy(t, g, err, "Gaddock Teeg", "Noncreature spells with mana value 4 or greater can't be cast.")
		engine.ExilePermanent(g, teeg)
		engine.PutOntoBattlefield(g, 1, "Void Winnower") // even mana values: 2 doesn't get by, 3 and 5 do
		checkLines(t, g, "Far // Away", "hand, mana cost: {2}{B} as Away", "hand, mana cost: {3}{U}{B} as fused")
	})

	t.Run("1 Far // Away from a graveyard: either half, but fuse only from the hand (702.102a)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutInGraveyard(g, 0, "Far // Away")
		engine.AllowFromGraveyard(g, 0, model.AnySpell)
		checkLines(t, g, "Far // Away", "graveyard, mana cost: {1}{U} as Far (can't pay)", "graveyard, mana cost: {2}{B} as Away (can't pay)")
	})

	t.Run("1 Far // Away fused: the left half, then the right half (702.102d)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		card := engine.PutInHand(g, 0, "Far // Away")[0]
		mustCastID(t, g, 0, card, engine.CastChoices{Way: engine.CastWay{As: "fused"}, Targets: oneEach(engine.TargetObject(bears), engine.TargetPlayer(1))}, U, B, B, B, B)
		mustResolveStack(t, g)
		if got := names(g, g.Hand(1)); !slices.Contains(got, "Grizzly Bears") {
			t.Errorf("Hand(1) = %q, want the Grizzly Bears Far returned", got)
		}
		if got := len(g.Permanents(1)); got != 0 {
			t.Errorf("player 1 has %d permanents, want 0: the other bears sacrificed to Away", got)
		}
		if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Far // Away"}) {
			t.Errorf("Graveyard(0) = %q, want Far // Away", got)
		}
	})

	t.Run("1 Phyrexian Fleshgorger: prototyped, another mana cost, color and size for the spell and the permanent (719.3)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		card := engine.PutInHand(g, 0, "Phyrexian Fleshgorger")[0]
		checkLines(t, g, "Phyrexian Fleshgorger", "hand, mana cost: {7} (can't pay)", "hand, mana cost: {1}{B}{B} as prototype (can't pay)")
		mustCastID(t, g, 0, card, engine.CastChoices{Way: engine.CastWay{As: "prototype"}}, B, B, B)
		mustResolveStack(t, g)
		perm := lastIn(g.Permanents(0))
		if g.Name(perm) != "Phyrexian Fleshgorger" || g.Power(perm) != 3 || g.Toughness(perm) != 3 || engine.ManaValue(g, perm) != 3 {
			t.Errorf("%s: %d/%d, mana value %d, want Phyrexian Fleshgorger 3/3, mana value 3 (719.3b)",
				g.Name(perm), g.Power(perm), g.Toughness(perm), engine.ManaValue(g, perm))
		}
		engine.PutOntoBattlefield(g, 0, "Omniscience") // not an alternative cost: prototyped, it may be cast for free (118.9a)
		engine.PutInHand(g, 0, "Phyrexian Fleshgorger")
		checkLines(t, g, "Phyrexian Fleshgorger", "hand, mana cost: {7} (can't pay)", "hand, mana cost: {1}{B}{B} as prototype (can't pay)",
			"hand, without paying its mana cost: {0} via Omniscience", "hand, without paying its mana cost: {0} via Omniscience as prototype")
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

// wantProhibitedBy checks that err says the rules of those cards, with those texts, prohibit casting the spell: by is source, text, source, text...
func wantProhibitedBy(t *testing.T, g *engine.Game, err error, by ...string) {
	t.Helper()
	pe, ok := errors.AsType[*engine.ProhibitedError](err)
	var got []string
	if ok {
		for _, r := range pe.By {
			got = append(got, g.Name(r.Source), r.Text)
		}
	}
	if !slices.Equal(got, by) {
		t.Errorf("CastSpell() = %v, want prohibited by %q", err, by)
		return
	}
	t.Logf("refused: %q", got)
}
