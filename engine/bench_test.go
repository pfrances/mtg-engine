package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// boardPermanents are the 15 permanents each player controls on the board the benchmarks play on: lands, mana rocks and creatures,
// as on a Commander board some turns in.
var boardPermanents = []string{ //nolint:gochecknoglobals // a read-only fixture of the benchmarks
	"Forest", "Forest", "Island", "Swamp", "Plains", "Sol Ring", "Arcane Signet",
	"Llanowar Elves", "Grizzly Bears", "Serra Angel", "Giant Spider", "Vampire Nighthawk", "Hill Giant", "Colossal Dreadmaw", "Zulaport Cutthroat",
}

// newBenchBoard starts a four-player game in its first precombat main phase in which each player controls the 15 permanents of boardPermanents.
func newBenchBoard(b *testing.B) *engine.Game {
	b.Helper()

	cfg := engine.Config{Players: make([]engine.PlayerConfig, 4)}
	for p := range cfg.Players {
		cfg.Players[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g, err := engine.NewGame(cfg)
	if err != nil {
		b.Fatalf("NewGame(%+v) returned unexpected error: %v", cfg, err)
	}
	for p := range engine.PlayerID(g.PlayerCount()) {
		for _, name := range boardPermanents {
			engine.PutOntoBattlefield(g, p, name)
		}
	}
	passAll(g) // upkeep
	passAll(g) // draw
	if got := g.Step(); got != engine.StepPrecombatMain {
		b.Fatalf("Step() = %v, want %v", got, engine.StepPrecombatMain)
	}
	return g
}

// BenchmarkCharacteristics reads the power and toughness of every permanent on a 4-player board of 15 permanents each.
func BenchmarkCharacteristics(b *testing.B) {
	g := newBenchBoard(b)
	var permanents []engine.ObjectID
	for p := range engine.PlayerID(g.PlayerCount()) {
		permanents = append(permanents, g.Permanents(p)...)
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, id := range permanents {
			g.Power(id)
			g.Toughness(id)
		}
	}
}

// BenchmarkCharacteristicsWithEffects reads the power and toughness of every permanent on the board of [BenchmarkCharacteristics]
// once Toxic Deluge with X=1, then Phyresis Outbreak with the opponents at 1, 2 and 3 poison counters, have resolved:
// four effects modifying power and toughness apply, to the creatures that survived them.
func BenchmarkCharacteristicsWithEffects(b *testing.B) {
	g := newBenchBoard(b)
	mustCastWith(b, g, 0, "Toxic Deluge", engine.CastChoices{X: 1}, engine.ColorBlack, engine.ColorBlack, engine.ColorBlack)
	for len(g.Stack()) > 0 { // the spell, then the triggers of Zulaport Cutthroat
		passAll(g)
	}
	engine.GivePoisonCounters(g, 2, 1)
	engine.GivePoisonCounters(g, 3, 2)
	mustCastWith(b, g, 0, "Phyresis Outbreak", engine.CastChoices{}, engine.ColorBlack, engine.ColorBlack, engine.ColorBlack)
	for len(g.Stack()) > 0 {
		passAll(g)
	}
	var permanents []engine.ObjectID
	for p := range engine.PlayerID(g.PlayerCount()) {
		permanents = append(permanents, g.Permanents(p)...)
	}
	for _, id := range g.Permanents(3) {
		if g.Name(id) == "Colossal Dreadmaw" && g.Power(id) != 2 {
			b.Fatalf("Power of player 3's Colossal Dreadmaw = %d, want 2: 6, -1 from Toxic Deluge, -3 from Phyresis Outbreak", g.Power(id))
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, id := range permanents {
			g.Power(id)
			g.Toughness(id)
		}
	}
}

// BenchmarkStateBasedActions checks state-based actions once on a 4-player board of 15 permanents each, none of which applies.
func BenchmarkStateBasedActions(b *testing.B) {
	g := newBenchBoard(b)
	b.ReportAllocs()
	for b.Loop() {
		engine.PerformStateBasedActions(g)
	}
}

// BenchmarkClone clones a game on a 4-player board of 15 permanents each.
func BenchmarkClone(b *testing.B) {
	g := newBenchBoard(b)
	b.ReportAllocs()
	for b.Loop() {
		g.Clone()
	}
}
