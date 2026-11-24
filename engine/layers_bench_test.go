package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// layersBoards are the 15 permanents each player controls on the boards layers are measured on.
func layersBoards() map[string][]string {
	common := []string{"Forest", "Forest", "Island", "Swamp", "Plains", "Sol Ring", "Grizzly Bears", "Serra Angel", "Giant Spider", "Vampire Nighthawk", "Boggart Brute"}
	return map[string][]string{
		"no_static":  append([]string{"Arcane Signet", "Llanowar Elves", "Hill Giant", "Colossal Dreadmaw"}, common...),
		"4_statics":  append([]string{"Arcane Signet", "Llanowar Elves", "Hill Giant", "Goblin Chieftain"}, common...),
		"12_statics": append([]string{"Chromatic Lantern", "Llanowar Elves", "Vishgraz, the Doomhive", "Goblin Chieftain"}, common...),
		"humility":   append([]string{"Chromatic Lantern", "Humility", "Vishgraz, the Doomhive", "Goblin Chieftain"}, common...), // the dependencies of 613.8 at their worst
	}
}

func newLayersBoard(b *testing.B, names []string) *engine.Game {
	b.Helper()

	cfg := engine.Config{Players: make([]engine.PlayerConfig, 4), Catalog: mustCatalog(b)}
	for p := range cfg.Players {
		for range 60 {
			cfg.Players[p].Library = append(cfg.Players[p].Library, "Island")
		}
	}
	g, err := engine.NewGame(cfg)
	if err != nil {
		b.Fatalf("NewGame(%+v) returned unexpected error: %v", cfg, err)
	}
	for p := range engine.PlayerID(g.PlayerCount()) {
		for _, name := range names {
			engine.PutOntoBattlefield(g, p, name)
		}
	}
	return g
}

// BenchmarkLayers measures, on 4-player boards of 15 permanents each, the characteristics of all of them computed from scratch; a check of state-based actions,
// none of which applies, with them computed once for the check, and with those of the last check; Heroic Intervention's effect; and a turn ([playTurn]).
func BenchmarkLayers(b *testing.B) {
	for name, permanents := range layersBoards() {
		b.Run(name, func(b *testing.B) {
			b.Run("compute", func(b *testing.B) {
				g := newLayersBoard(b, permanents)
				b.ReportAllocs()
				for b.Loop() {
					engine.ComputeCharacteristics(g)
				}
			})
			b.Run("compute_with_intervention", func(b *testing.B) {
				g := newLayersBoard(b, permanents)
				for g.Step() != engine.StepPrecombatMain {
					passAll(g)
				}
				mustCastWith(b, g, 0, "Heroic Intervention", engine.CastChoices{}, engine.ColorGreen, engine.ColorGreen)
				passAll(g)
				b.ReportAllocs()
				for b.Loop() {
					engine.ComputeCharacteristics(g)
				}
			})
			b.Run("sba_one_table", func(b *testing.B) {
				g := newLayersBoard(b, permanents)
				b.ReportAllocs()
				for b.Loop() {
					engine.Changed(g)
					engine.PerformStateBasedActions(g)
				}
			})
			b.Run("sba_cached", func(b *testing.B) {
				g := newLayersBoard(b, permanents)
				b.ReportAllocs()
				for b.Loop() {
					engine.PerformStateBasedActions(g)
				}
			})
			b.Run("turn", func(b *testing.B) {
				start := newLayersBoard(b, permanents)
				b.ReportAllocs()
				for b.Loop() {
					playTurn(b, start.Clone())
				}
			})
			b.Run("clone", func(b *testing.B) {
				g := newLayersBoard(b, permanents)
				b.ReportAllocs()
				for b.Loop() {
					g.Clone()
				}
			})
		})
	}
}

// playTurn plays a turn in which the active player attacks another with each creature that can, nobody blocks, and every player only passes otherwise.
func playTurn(b *testing.B, g *engine.Game) {
	b.Helper()

	for turn := g.Turn(); g.Turn() == turn; {
		p, ok := g.DeclaringPlayer()
		switch {
		case !ok:
			g.PassPriority()
		case g.Step() == engine.StepDeclareAttackers:
			if err := g.DeclareAttackers(p, engine.AllAttacks(g, p, 1)); err != nil {
				b.Fatalf("DeclareAttackers(%d) returned unexpected error: %v", p, err)
			}
		default:
			if err := g.DeclareBlockers(p, nil); err != nil {
				b.Fatalf("DeclareBlockers(%d) returned unexpected error: %v", p, err)
			}
		}
	}
}
