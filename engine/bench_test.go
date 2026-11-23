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
