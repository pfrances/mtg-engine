package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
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

	cfg := engine.Config{Players: make([]engine.PlayerConfig, 4), Catalog: mustCatalog(b)}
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

// BenchmarkTriggers checks for what triggers as a step begins, where nothing does, and as a creature dies, where two abilities do, and clones the game,
// on a 4-player board of 15 permanents each, 20 of them with a triggered ability, with graveyards of 30 cards, one of which has an ability functioning there or none.
func BenchmarkTriggers(b *testing.B) {
	for name, inGraveyard := range map[string]string{"nothing_functions_in_graveyards": "Grizzly Bears", "something_does": "Voidwing Hybrid"} {
		b.Run(name, func(b *testing.B) {
			newBoard := func(b *testing.B) (g *engine.Game, creature engine.ObjectID) {
				b.Helper()

				cfg := engine.Config{Players: make([]engine.PlayerConfig, 4), Catalog: mustCatalog(b)}
				for p := range cfg.Players {
					cfg.Players[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
				}
				g, err := engine.NewGame(cfg)
				if err != nil {
					b.Fatalf("NewGame(%+v) returned unexpected error: %v", cfg, err)
				}
				for p := range engine.PlayerID(g.PlayerCount()) {
					for _, name := range []string{
						"Forest", "Forest", "Island", "Swamp", "Plains", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears",
						"Thrummingbird", "Thrummingbird", "Zulaport Cutthroat", "Zulaport Cutthroat", atraxa,
					} {
						creature = engine.PutOntoBattlefield(g, p, name)
					}
					for i := range 29 {
						engine.PutInGraveyard(g, p, []string{"Island", "Grizzly Bears", "Swords to Plowshares", "Thrummingbird", "Forest"}[i%5])
					}
					engine.PutInGraveyard(g, p, inGraveyard)
				}
				return g, creature
			}
			b.Run("step", func(b *testing.B) {
				g, _ := newBoard(b)
				b.ReportAllocs()
				for b.Loop() {
					engine.BeginUpkeep(g)
				}
			})
			b.Run("death", func(b *testing.B) {
				g, creature := newBoard(b)
				again := engine.PutIntoGraveyard(g, creature)
				b.ReportAllocs()
				for b.Loop() {
					again()
				}
			})
			b.Run("clone", func(b *testing.B) {
				g, _ := newBoard(b)
				b.ReportAllocs()
				for b.Loop() {
					g.Clone()
				}
			})
		})
	}
}

// BenchmarkResolve has an ability resolve that gains a life and, or not, has a player choose one of two objects, on the board of [BenchmarkClone], the graveyards holding 30 cards each:
// with what a replay needs kept or not, choosing at once or waiting and answering.
func BenchmarkResolve(b *testing.B) {
	for name, test := range map[string]struct {
		chooser      engine.Chooser
		unreplayable bool
		asks         bool
	}{
		"plain/unreplayable":  {unreplayable: true},
		"plain/replayable":    {},
		"asking/unreplayable": {unreplayable: true, asks: true},
		"asking/replayable":   {asks: true},
		"asking/waiting":      {chooser: waiter{}, asks: true},
	} {
		b.Run(name, func(b *testing.B) {
			effect := model.Do(func(ctx model.Ctx) {
				ctx.GainLife(1, ctx.You())
				if test.asks {
					ctx.Choose(ctx.You(), model.Purpose{}, []model.ObjectID{1, 2})
				}
			})
			g, err := engine.NewGame(engine.Config{
				Players: make([]engine.PlayerConfig, 4), Catalog: mustCatalog(b, instant("Spell", effect)), Chooser: test.chooser, Unreplayable: test.unreplayable,
			})
			if err != nil {
				b.Fatal(err)
			}
			for p := range engine.PlayerID(4) {
				for _, name := range boardPermanents {
					engine.PutOntoBattlefield(g, p, name)
				}
				for range 30 {
					engine.PutInGraveyard(g, p, "Grizzly Bears")
				}
			}
			again := engine.Resolving(g, "Spell")
			b.ReportAllocs()
			for b.Loop() {
				again()
				if _, ok := g.Waiting(); ok {
					if err := g.Answer([]int{1}); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}

// BenchmarkCharacteristicsUnderDressDown reads the power and toughness of every permanent on the board of [BenchmarkCharacteristics]
// with Dress Down on the battlefield: a static ability that applies in a layer, so each read computes the whole battlefield (613.1, 611.3a).
func BenchmarkCharacteristicsUnderDressDown(b *testing.B) {
	g := newBenchBoard(b)
	engine.PutOntoBattlefield(g, 1, "Dress Down")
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
