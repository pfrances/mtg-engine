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

	engine.UncheckedLayerCache(b)
	cfg := engine.Config{Players: make([]engine.PlayerConfig, 4), Catalog: mustCatalog(b)}
	for p := range cfg.Players {
		cfg.Players[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g, err := startGame(b, cfg, engine.NewGameWithoutOpeningHands)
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
				g, err := startGame(b, cfg, engine.NewGameWithoutOpeningHands)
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
			g, err := startGame(b, engine.Config{
				Players: make([]engine.PlayerConfig, 4), Catalog: mustCatalog(b, instant("Spell", effect)), Chooser: test.chooser, Unreplayable: test.unreplayable,
			}, engine.NewGameWithoutOpeningHands)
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

// BenchmarkCharacteristicsUnderDressDownAfterAChange is [BenchmarkCharacteristicsUnderDressDown] with a permanent tapped before the reads,
// so that the battlefield is computed again once for them.
func BenchmarkCharacteristicsUnderDressDownAfterAChange(b *testing.B) {
	g := newBenchBoard(b)
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	var permanents []engine.ObjectID
	for p := range engine.PlayerID(g.PlayerCount()) {
		permanents = append(permanents, g.Permanents(p)...)
	}
	b.ReportAllocs()
	for b.Loop() {
		engine.Tap(g, permanents[0])
		for _, id := range permanents {
			g.Power(id)
			g.Toughness(id)
		}
	}
}

// newDressDownBoard is the board of [BenchmarkCharacteristics] with Teferi, Mage of Zhalfir under player 0 and Dress Down under player 1,
// whose removal Teferi's grant of flash to the creature cards in player 0's hand waits for (613.8a); player 0 holds seven cards, among them
// Grizzly Bears with {G}{G} in their pool to cast it, and has five cards in their graveyard.
func newDressDownBoard(b *testing.B) (g *engine.Game, bears engine.ObjectID) {
	b.Helper()

	g = newBenchBoard(b)
	engine.PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	hand := engine.PutInHand(g, 0, "Grizzly Bears", "Serra Angel", "Swords to Plowshares", "Rout", "Island", "Hill Giant", "Llanowar Elves")
	for _, name := range []string{"Grizzly Bears", "Swords to Plowshares", "Thrummingbird", "Forest", "Timeline Culler"} {
		engine.PutInGraveyard(g, 0, name)
	}
	engine.AddMana(g, 0, engine.ColorGreen)
	engine.AddMana(g, 0, engine.ColorGreen)
	return g, hand[0]
}

// BenchmarkActionsUnderDressDown lists what player 0 can do on the board of [newDressDownBoard], once a permanent has been tapped,
// as a player is asked after each change to the game.
func BenchmarkActionsUnderDressDown(b *testing.B) {
	g, _ := newDressDownBoard(b)
	land := g.Permanents(0)[0]
	if len(g.Actions(0)) == 0 {
		b.Fatal("Actions(0) is empty, want at least a pass")
	}
	b.ReportAllocs()
	for b.Loop() {
		engine.Tap(g, land)
		g.Actions(0)
	}
}

// BenchmarkCastSpellUnderDressDown has player 0 cast Grizzly Bears on the board of [newDressDownBoard], in a clone of the game
// (BenchmarkClone measures what cloning costs).
func BenchmarkCastSpellUnderDressDown(b *testing.B) {
	g, bears := newDressDownBoard(b)
	if err := g.Clone().CastSpell(0, bears, engine.CastChoices{}); err != nil {
		b.Fatalf("CastSpell(0, Grizzly Bears, {}) returned unexpected error: %v", err)
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = g.Clone().CastSpell(0, bears, engine.CastChoices{})
	}
}

// BenchmarkGame plays whole four-player Commander games to their end, one per iteration, each of the next seed, by the agent of simulation_test.go, the way a simulator that judges decks does (#106):
// with the game cloned as every third turn begins and the clone played to the end of that turn, with the choices made at once or waited for and answered.
// An iteration is a game, from the opening hands to the last player left or the turn cap; the metrics are per game.
func BenchmarkGame(b *testing.B) {
	engine.UncheckedLayerCache(b)
	for name, test := range map[string]struct {
		waits        bool
		rolloutEvery int
	}{
		"no_clones":              {},
		"clones":                 {rolloutEvery: 3},
		"clones_and_waiting":     {rolloutEvery: 3, waits: true},
		"waiting_without_clones": {waits: true},
	} {
		b.Run(name, func(b *testing.B) {
			var chooser engine.Chooser
			if test.waits {
				chooser = deferring{}
			}
			var total playStats
			var turns, acts, finished int
			b.ReportAllocs()
			for seed := uint64(0); b.Loop(); seed++ {
				g, err := engine.NewGame(simulatedConfig(b, seed, chooser, len(simulatedDecks), 99))
				if err != nil {
					b.Fatalf("NewGame() returned unexpected error: %v", err)
				}
				var s playStats
				if err := s.play(g, &agent{}, simulationTurnCap, test.rolloutEvery, &acts); err != nil {
					b.Fatalf("play() returned unexpected error: %v", err)
				}
				if s.stuck {
					b.Fatalf("seed %d: the game neither ended nor let a player act on turn %d", seed, g.Turn())
				}
				turns += g.Turn()
				if alive(g) <= 1 {
					finished++
				}
				total.clones += s.clones
				total.cloneActs += s.cloneActs
				total.answers += s.answers
				total.castsFail += s.castsFail
			}
			games := float64(b.N)
			b.ReportMetric(float64(turns)/games, "turns/game")
			b.ReportMetric(float64(acts)/games, "acts/game")
			b.ReportMetric(float64(finished)/games, "finished/game")
			b.ReportMetric(float64(total.clones)/games, "clones/game")
			b.ReportMetric(float64(total.cloneActs)/games, "cloneActs/game")
			b.ReportMetric(float64(total.answers)/games, "answers/game")
			b.ReportMetric(float64(total.castsFail)/games, "refusedCasts/game")
		})
	}
}
