package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

func mustNewGame(t *testing.T, n int) *engine.Game {
	t.Helper()

	g, err := engine.NewGame(n)
	if err != nil {
		t.Fatalf("NewGame(%d) returned unexpected error: %v", n, err)
	}
	return g
}

// passAll has every player pass priority once, in turn order.
func passAll(g *engine.Game) {
	for range g.PlayerCount() {
		g.PassPriority()
	}
}

// newStockedGame starts a four-player game in which every player has a library to draw from, so nobody loses by drawing.
func newStockedGame(t *testing.T) *engine.Game {
	t.Helper()

	g := mustNewGame(t, 4)
	for p := range engine.PlayerID(g.PlayerCount()) {
		engine.PutOnTopOfLibrary(g, p, "Island", "Island", "Island", "Island", "Island")
	}
	return g
}

// passRound has every player still in the game pass priority once, which ends the current step.
func passRound(g *engine.Game) {
	for p := range engine.PlayerID(g.PlayerCount()) {
		if !g.HasLost(p) {
			g.PassPriority()
		}
	}
}

// mustNewGameInMainPhase starts a stocked game and moves it to player 0's first precombat main phase; player 0 holds the Island they drew.
func mustNewGameInMainPhase(t *testing.T) *engine.Game {
	t.Helper()

	g := newStockedGame(t)
	passAll(g) // upkeep
	passAll(g) // draw
	if got := g.Step(); got != engine.StepPrecombatMain {
		t.Fatalf("Step() = %v, want %v", got, engine.StepPrecombatMain)
	}
	return g
}

// mustPlayIsland has the active player play an Island from their hand.
func mustPlayIsland(t *testing.T, g *engine.Game) engine.ObjectID {
	t.Helper()

	p := g.ActivePlayer()
	id, err := g.PlayLand(p, "Island")
	if err != nil {
		t.Fatalf("PlayLand(%d, Island) returned unexpected error: %v", p, err)
	}
	return id
}

// mustCastWithFloatingMana puts the card in the player's hand and the mana in their pool, then has them cast it.
func mustCastWithFloatingMana(t *testing.T, g *engine.Game, p engine.PlayerID, name string, mana ...engine.Color) {
	t.Helper()

	engine.PutInHand(g, p, name)
	for _, c := range mana {
		engine.AddMana(g, p, c)
	}
	if err := g.CastSpell(p, name); err != nil {
		t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", p, name, err)
	}
}

// mustPassUntil plays on until the step of the turn begins: every player passes priority, and declares no attackers or blockers when the game waits on them.
func mustPassUntil(t *testing.T, g *engine.Game, turn int, s engine.Step) {
	t.Helper()

	for g.Turn() < turn || g.Step() != s {
		if g.Turn() > turn {
			t.Fatalf("Turn() = %d, want %d to reach %v", g.Turn(), turn, s)
		}
		if p, ok := g.DeclaringPlayer(); ok && g.Step() == engine.StepDeclareAttackers {
			if err := g.DeclareAttackers(p, nil); err != nil {
				t.Fatalf("DeclareAttackers(%d, nil) returned unexpected error: %v", p, err)
			}
			continue
		}
		if p, ok := g.DeclaringPlayer(); ok {
			if err := g.DeclareBlockers(p, nil); err != nil {
				t.Fatalf("DeclareBlockers(%d, nil) returned unexpected error: %v", p, err)
			}
			continue
		}
		passRound(g)
	}
}

// permanentOf returns the permanent player p controls with the ID; ok is false if they control no such permanent.
func permanentOf(g *engine.Game, p engine.PlayerID, id engine.ObjectID) (perm engine.Permanent, ok bool) {
	for _, perm := range g.Permanents(p) {
		if perm.ID == id {
			return perm, true
		}
	}
	return engine.Permanent{}, false
}

// mustReachDeclareAttackers passes priority from the active player's precombat main phase until the declare attackers step begins.
func mustReachDeclareAttackers(t *testing.T, g *engine.Game) {
	t.Helper()

	passAll(g) // precombat main
	passAll(g) // beginning of combat
	if got := g.Step(); got != engine.StepDeclareAttackers {
		t.Fatalf("Step() = %v, want %v", got, engine.StepDeclareAttackers)
	}
}

// mustDeclareAttackers has the active player declare the attacks.
func mustDeclareAttackers(t *testing.T, g *engine.Game, attacks ...engine.Attack) {
	t.Helper()

	if err := g.DeclareAttackers(g.ActivePlayer(), attacks); err != nil {
		t.Fatalf("DeclareAttackers(%d, %+v) returned unexpected error: %v", g.ActivePlayer(), attacks, err)
	}
}

// mustDeclareBlockers has the defending player declare the blocks.
func mustDeclareBlockers(t *testing.T, g *engine.Game, p engine.PlayerID, blocks ...engine.Block) {
	t.Helper()

	if err := g.DeclareBlockers(p, blocks); err != nil {
		t.Fatalf("DeclareBlockers(%d, %+v) returned unexpected error: %v", p, blocks, err)
	}
}

// permanentNames returns the names of the permanents the player controls.
func permanentNames(g *engine.Game, p engine.PlayerID) []string {
	var names []string
	for _, perm := range g.Permanents(p) {
		names = append(names, perm.Name)
	}
	return names
}

// atraxa is player 0's commander in the games mustNewCommanderGameInMainPhase starts.
const atraxa = "Atraxa, Praetors' Voice"

// atraxaCost returns the mana that pays Atraxa's mana cost, {G}{W}{U}{B}.
func atraxaCost() []engine.Color {
	return []engine.Color{engine.ColorGreen, engine.ColorWhite, engine.ColorBlue, engine.ColorBlack}
}

// mustNewCommanderGameInMainPhase starts a four-player Commander game in which every player has a library to draw from and Atraxa as their commander,
// and moves it to player 0's first precombat main phase.
func mustNewCommanderGameInMainPhase(t *testing.T) *engine.Game {
	t.Helper()

	commanders := []string{atraxa, atraxa, atraxa, atraxa}
	g, err := engine.NewCommanderGame(commanders)
	if err != nil {
		t.Fatalf("NewCommanderGame(%q) returned unexpected error: %v", commanders, err)
	}
	for p := range engine.PlayerID(g.PlayerCount()) {
		engine.PutOnTopOfLibrary(g, p, "Island", "Island", "Island", "Island", "Island")
	}
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	return g
}

// mustTapForMana has the player tap the permanent for mana.
func mustTapForMana(t *testing.T, g *engine.Game, p engine.PlayerID, id engine.ObjectID) {
	t.Helper()

	if err := g.TapForMana(p, id, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(%d, %d) returned unexpected error: %v", p, id, err)
	}
}

// allColors lists every type of mana (106.1b).
func allColors() []engine.Color {
	return []engine.Color{engine.ColorWhite, engine.ColorBlue, engine.ColorBlack, engine.ColorRed, engine.ColorGreen, engine.ColorColorless}
}
