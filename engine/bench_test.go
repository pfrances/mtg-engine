package engine_test

import (
	"fmt"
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
	engine.UncheckedLayerCache(b)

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
	engine.UncheckedLayerCache(b)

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

// BenchmarkGame plays whole Commander games to their end, one per iteration, each of the next seed, by the agent of simulation_test.go, the way a simulator that judges decks does (#106):
// with the game cloned as every third turn begins and the clone played to the end of that turn, with the choices made at once or waited for and answered.
// An iteration is a game, from the opening hands to the last player left or the turn cap; the metrics are per game. Only the game is timed, not the decks.
// The games are those of seeds 0 to N-1 with the decks of simulatedDecks, the seed of a game also being that of the agent's choices: compare two runs at the same -benchtime=Nx,
// where equal acts/game and turns/game show the same games were played. The metrics after refusedCasts/game are, per game, the choices of spells the agent dropped as [engine.Game.CastCost] said it couldn't pay them (unpayableChoices, #222), the abilities activated and those the game refused (activations, refusedActivations), the acts made with a spell or ability on the stack (responses),
// the modes chosen past the first ones needed (otherModes), the spells and abilities cast with an X above its least value (largerX), the attackers, those of them on a planeswalker, and the blockers
// (attackers, attackersOnWalkers, blockers), and the declarations of attackers and blockers and the X the game refused (refusedAttacks, refusedBlocks, refusedLargerX).
// In the variants with clones they include what the agent did in the clones, whose acts are counted apart in cloneActs/game (#199). The first refusal of each game is logged with its error.
func BenchmarkGame(b *testing.B) {
	engine.UncheckedLayerCache(b)
	players := mustSimulatedPlayers(b)
	for _, test := range []struct {
		name         string
		waits        bool
		rolloutEvery int
	}{
		{"no_clones", false, 0},
		{"clones", false, 3},
		{"clones_and_waiting", true, 3},
		{"waiting_without_clones", true, 0},
	} {
		b.Run(test.name, func(b *testing.B) {
			var total playStats
			var turns, finished int
			b.ReportAllocs()
			for seed := uint64(0); b.Loop(); seed++ {
				g := mustNewSimulatedGame(b, seed, players, test.waits)
				s := newSimulation(seed, simulationTurnCap, test.rolloutEvery)
				if err := s.play(g); err != nil {
					b.Fatalf("seed %d: play() returned unexpected error: %v", seed, err)
				}
				turns += g.Turn()
				if alive(g) <= 1 {
					finished++
				}
				total.add(s.stats)
				if s.stats.firstRefusal != nil {
					b.Logf("seed %d: the game refused: %v", seed, s.stats.firstRefusal)
				}
			}
			games := float64(b.N)
			b.ReportMetric(float64(turns)/games, "turns/game")
			b.ReportMetric(float64(total.acts)/games, "acts/game")
			b.ReportMetric(float64(finished)/games, "finished/game")
			b.ReportMetric(float64(total.clones)/games, "clones/game")
			b.ReportMetric(float64(total.cloneActs)/games, "cloneActs/game")
			b.ReportMetric(float64(total.answers)/games, "answers/game")
			b.ReportMetric(float64(total.refusedCasts)/games, "refusedCasts/game")
			b.ReportMetric(float64(total.unpayableChoices)/games, "unpayableChoices/game")
			b.ReportMetric(float64(total.activations)/games, "activations/game")
			b.ReportMetric(float64(total.refusedActivations)/games, "refusedActivations/game")
			b.ReportMetric(float64(total.responses)/games, "responses/game")
			b.ReportMetric(float64(total.otherModes)/games, "otherModes/game")
			b.ReportMetric(float64(total.largerX)/games, "largerX/game")
			b.ReportMetric(float64(total.attackers)/games, "attackers/game")
			b.ReportMetric(float64(total.attackersOnWalkers)/games, "attackersOnWalkers/game")
			b.ReportMetric(float64(total.blockers)/games, "blockers/game")
			b.ReportMetric(float64(total.refusedAttacks)/games, "refusedAttacks/game")
			b.ReportMetric(float64(total.refusedBlocks)/games, "refusedBlocks/game")
			b.ReportMetric(float64(total.refusedLargerX)/games, "refusedLargerX/game")
		})
	}
}

// BenchmarkActionsMidGame lists what the active player can do in their precombat main phase in four games of [BenchmarkGame] at turn 21,
// those of seeds 0 to 3 played by its agent to the end of turn 20, then passed to that main phase: an op lists them once in each game.
// It measures [engine.Game.Actions] alone on the boards and hands a simulator meets, which the agent asks about at every act (#106), in the steady state:
// the game doesn't change between ops, so the caches of the battlefield's table and summary are read, not computed. Its actions/op, the actions listed in the four games,
// tells two runs measured the same boards.
func BenchmarkActionsMidGame(b *testing.B) {
	engine.UncheckedLayerCache(b)
	players := mustSimulatedPlayers(b)
	var games []*engine.Game
	for seed := range uint64(4) {
		g := mustNewSimulatedGame(b, seed, players, false)
		s := newSimulation(seed, 20, 0)
		if err := s.play(g); err != nil {
			b.Fatalf("seed %d: play() returned unexpected error: %v", seed, err)
		}
		for range 100 {
			if p, ok := g.PriorityPlayer(); ok && p == g.ActivePlayer() && g.Step() == engine.StepPrecombatMain {
				break
			}
			g.PassPriority()
			if err := s.answerAll(g); err != nil {
				b.Fatalf("seed %d: answerAll() returned unexpected error: %v", seed, err)
			}
		}
		if p, ok := g.PriorityPlayer(); !ok || p != g.ActivePlayer() || g.Step() != engine.StepPrecombatMain {
			b.Fatalf("seed %d: turn %d, step %v: the active player doesn't have priority in their precombat main phase", seed, g.Turn(), g.Step())
		}
		games = append(games, g)
	}
	listed := 0
	b.ReportAllocs()
	for b.Loop() {
		listed = 0
		for _, g := range games {
			listed += len(g.Actions(g.ActivePlayer()))
		}
	}
	b.ReportMetric(float64(listed), "actions/op")
}

// BenchmarkActionsWithAnthemAndEvasion lists what player 0 can do, once a permanent has been tapped, on the board of [BenchmarkCharacteristics]
// where player 1 also controls Glorious Anthem (a static ability that applies in a layer), a second Serra Angel, Boggart Brute, Blighted Agent and Skrelv, Defector Mite,
// and player 0 holds seven cards with mana to cast some: every card in hand meets every keyword and static ability that says something about blocking.
func BenchmarkActionsWithAnthemAndEvasion(b *testing.B) {
	g := newBenchBoard(b)
	for _, name := range []string{"Glorious Anthem", "Serra Angel", "Boggart Brute", "Blighted Agent", "Skrelv, Defector Mite"} {
		engine.PutOntoBattlefield(g, 1, name)
	}
	engine.PutInHand(g, 0, "Grizzly Bears", "Serra Angel", "Swords to Plowshares", "Rout", "Island", "Hill Giant", "Llanowar Elves")
	engine.AddMana(g, 0, engine.ColorGreen)
	engine.AddMana(g, 0, engine.ColorGreen)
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

// BenchmarkDeclareBlockers has player 1 declare blockers against player 0's attackers, in a two-player game with Glorious Anthem under player 0:
// a clone of the game at the declare attackers step declares the attack (which has the game find who can block, 509.1), and player 1 declares four blocks of eight possible,
// or two of four. Its sizes are the number of attackers and of creatures that can block: 8 against 8, and 4 against 4 (BenchmarkClone measures what cloning costs).
func BenchmarkDeclareBlockers(b *testing.B) {
	for _, test := range []struct {
		size      int
		attackers []string
		blockers  []string
		// blocks are the declared blocks, each the index of a blocker and of the attacker it blocks.
		blocks [][2]int
	}{
		{
			8,
			[]string{"Serra Angel", "Serra Angel", "Boggart Brute", "Boggart Brute", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears", "Blighted Agent"},
			[]string{"Giant Spider", "Giant Spider", "Vampire Nighthawk", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears", "Skrelv, Defector Mite"},
			// A Vampire Nighthawk on a Serra Angel, two Grizzly Bears on a Boggart Brute, a Giant Spider on a Grizzly Bears.
			[][2]int{{2, 0}, {3, 2}, {4, 2}, {0, 4}},
		},
		{
			4,
			[]string{"Serra Angel", "Boggart Brute", "Grizzly Bears", "Blighted Agent"},
			[]string{"Vampire Nighthawk", "Giant Spider", "Grizzly Bears", "Skrelv, Defector Mite"},
			[][2]int{{0, 0}, {1, 2}},
		},
	} {
		b.Run(fmt.Sprintf("%dx%d", test.size, test.size), func(b *testing.B) {
			engine.UncheckedLayerCache(b)
			cfg := engine.Config{Players: make([]engine.PlayerConfig, 2), Catalog: mustCatalog(b)}
			for p := range cfg.Players {
				cfg.Players[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
			}
			g, err := startGame(b, cfg, engine.NewGameWithoutOpeningHands)
			if err != nil {
				b.Fatalf("NewGame(%+v) returned unexpected error: %v", cfg, err)
			}
			engine.PutOntoBattlefield(g, 0, "Glorious Anthem")
			var attacks []engine.Attack
			for _, name := range test.attackers {
				attacks = append(attacks, engine.Attack{Attacker: engine.PutOntoBattlefield(g, 0, name), Defender: 1})
			}
			var blocking []engine.ObjectID
			for _, name := range test.blockers {
				blocking = append(blocking, engine.PutOntoBattlefield(g, 1, name))
			}
			passAll(g) // upkeep
			passAll(g) // draw
			passAll(g) // precombat main
			passAll(g) // beginning of combat
			if got := g.Step(); got != engine.StepDeclareAttackers {
				b.Fatalf("Step() = %v, want %v", got, engine.StepDeclareAttackers)
			}
			var blocks []engine.Block
			for _, bl := range test.blocks {
				blocks = append(blocks, engine.Block{Blocker: blocking[bl[0]], Attacker: attacks[bl[1]].Attacker})
			}
			declare := func() error {
				c := g.Clone()
				if err := c.DeclareAttackers(0, attacks); err != nil {
					return err
				}
				passAll(c)
				return c.DeclareBlockers(1, blocks)
			}
			if err := declare(); err != nil {
				b.Fatalf("declaring %d attackers and the blocks %+v returned unexpected error: %v", len(attacks), blocks, err)
			}
			b.ReportAllocs()
			for b.Loop() {
				_ = declare()
			}
		})
	}
}

// BenchmarkActions lists what player 0 can do, once a permanent has been tapped, on the board of [newBenchBoard], where no effect applies in a layer,
// and player 0 holds the seven cards of [newDressDownBoard]'s hand with mana to cast some (601.3).
func BenchmarkActions(b *testing.B) {
	benchActions(b, newBenchBoard(b))
}

// BenchmarkActionsWithActivatedAbilities is [BenchmarkActions] with Necrogen Rotpriest, Castle Vantress and Skrelv, Defector Mite under player 0,
// whose activated and mana abilities are listed too (602.2, 605.3).
func BenchmarkActionsWithActivatedAbilities(b *testing.B) {
	g := newBenchBoard(b)
	putOntoBattlefield(g, 0, "Necrogen Rotpriest", "Castle Vantress", "Skrelv, Defector Mite")
	benchActions(b, g)
}

// BenchmarkActionsWithAReductionInForce is [BenchmarkActions] with the effect of a resolution in force, "Spells you cast cost {1} less this turn", which every spell listed applies (601.2f).
func BenchmarkActionsWithAReductionInForce(b *testing.B) {
	g := newBenchBoard(b)
	engine.Create(g, g.Permanents(0)[0], 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.Casting) bool { return c.Player == v.You() })}}})
	benchActions(b, g)
}

// putOntoBattlefield puts the cards onto the battlefield under player p's control.
func putOntoBattlefield(g *engine.Game, p engine.PlayerID, names ...string) {
	for _, name := range names {
		engine.PutOntoBattlefield(g, p, name)
	}
}

// benchActions gives player 0 the hand of [BenchmarkActions] and mana to cast some, which the board of g has to leave them priority to use,
// then lists what they can do, once a permanent has been tapped, for each iteration.
func benchActions(b *testing.B, g *engine.Game) {
	b.Helper()

	engine.PutInHand(g, 0, "Grizzly Bears", "Serra Angel", "Swords to Plowshares", "Rout", "Island", "Hill Giant", "Llanowar Elves")
	engine.AddMana(g, 0, engine.ColorGreen)
	engine.AddMana(g, 0, engine.ColorGreen)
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

// BenchmarkActionsWithActivationRulesInForce is [BenchmarkActionsWithActivatedAbilities] with Grand Abolisher under player 1 and Training Grounds and Suppression Field under player 0,
// asked on player 1's turn once the players before them have passed priority, where the rules about casting, the cost of activating and the prohibitions of activating are all in force (601.3, 602.2b, 602.5).
func BenchmarkActionsWithActivationRulesInForce(b *testing.B) {
	g := newBenchBoard(b)
	putOntoBattlefield(g, 0, "Necrogen Rotpriest", "Castle Vantress", "Skrelv, Defector Mite", "Training Grounds", "Suppression Field")
	putOntoBattlefield(g, 1, "Grand Abolisher")
	for g.Turn() < 2 || g.Step() != engine.StepPrecombatMain {
		if p, ok := g.DeclaringPlayer(); ok && g.Step() == engine.StepDeclareAttackers {
			if err := g.DeclareAttackers(p, nil); err != nil {
				b.Fatalf("DeclareAttackers(%d, nil) returned unexpected error: %v", p, err)
			}
		} else if ok {
			if err := g.DeclareBlockers(p, nil); err != nil {
				b.Fatalf("DeclareBlockers(%d, nil) returned unexpected error: %v", p, err)
			}
		} else {
			passRound(g)
		}
	}
	for p, ok := g.PriorityPlayer(); ok && p != 0; p, ok = g.PriorityPlayer() {
		g.PassPriority() // the players before player 0 in turn order pass priority
	}
	benchActions(b, g)
}
