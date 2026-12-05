package engine_test

// PROTOTYPE (explore/options, explore/cast-func): a demo, not a test. Run it with
//
//	go test ./engine -run TestPrototypeActions -v
//
// It prints what Game.Actions offers player 0 at a few points of a game, each time from the game as it is, with nothing cached.

import (
	"fmt"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func formatCost(c engine.Cost) string {
	var b strings.Builder
	if c.Mana.Generic > 0 || c.Mana.ManaValue() == 0 {
		fmt.Fprintf(&b, "{%d}", c.Mana.Generic)
	}
	for color, n := range c.Mana.Symbols {
		for range n {
			fmt.Fprintf(&b, "{%v}", engine.Color(color))
		}
	}
	if life := engine.CostLife(c); life > 0 {
		fmt.Fprintf(&b, " + %d life", life)
	}
	return b.String()
}

func formatAction(g *engine.Game, a engine.Action) string {
	mark := "  "
	if !a.Payable {
		mark = "✗ "
	}
	switch a.Kind {
	case engine.ActionPass:
		return mark + "pass"
	case engine.ActionPlayLand:
		return mark + "play " + g.Name(a.Object)
	case engine.ActionActivate:
		return fmt.Sprintf("%sactivate %s #%d  %s", mark, g.Name(a.Object), a.Ability, formatCost(a.Cost))
	}
	cost := "mana cost"
	if a.Way.Cost != "" {
		cost = a.Way.Cost
	}
	zone := map[model.Zone]string{model.ZoneHand: "hand", model.ZoneGraveyard: "graveyard", model.ZoneExile: "exile"}[a.Way.From]
	return fmt.Sprintf("%scast %-18s from %-9s for its %-9s  %s", mark, g.Name(a.Object), zone, cost, formatCost(a.Cost))
}

func printActions(t *testing.T, g *engine.Game, title string) {
	t.Helper()
	p, ok := g.PriorityPlayer()
	t.Logf("── %s (turn %d, %v, priority: player %d %v)", title, g.Turn(), g.Step(), p, ok)
	for _, a := range g.Actions(0) {
		t.Log("   " + formatAction(g, a))
	}
	if len(g.Actions(0)) == 0 {
		t.Log("   (nothing: player 0 doesn't have priority)")
	}
}

func TestPrototypeActions(t *testing.T) {
	g := mustNewGameInMainPhase(t)
	for _, land := range []string{"Forest", "Forest", "Swamp", "Plains"} {
		engine.PutOntoBattlefield(g, 0, land)
	}
	engine.PutInHand(g, 0, "Lashwhip Predator", "Embrace Oblivion", "Forest")
	engine.PutInGraveyard(g, 0, "Timeline Culler")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 2, "Grizzly Bears")

	printActions(t, g, "4 lands untapped (G G B W), opponents control 2 creatures")

	engine.PutOntoBattlefield(g, 3, "Grizzly Bears")
	printActions(t, g, "a third creature among the opponents: Lashwhip costs {2} less, recomputed, nothing cached")

	engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")
	printActions(t, g, "an opponent has Thalia: noncreature spells cost {1} more, through the default Cast of each card")

	mustCastWith(t, g, 0, "Knight Luminary", engine.CastChoices{Way: engine.CastWay{Cost: model.WarpCost}}, mana(engine.ColorWhite, engine.ColorColorless)...)
	printActions(t, g, "Knight Luminary cast for warp, on the stack: only instant speed is left")

	mustResolveStack(t, g)
	mustPassUntil(t, g, 1, engine.StepEnd)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 5, engine.StepPrecombatMain)
	printActions(t, g, "player 0's next turn: the warped Knight Luminary can be cast from exile, for its mana cost")
}
