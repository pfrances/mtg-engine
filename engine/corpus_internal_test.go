package engine

// The corpus of game states a mechanic's old and new code are compared on (docs/engine.md, "Rules", #277): the games played, which the golden test pins too,
// and states built by hand. It stays as the mechanics move.

import (
	"fmt"
	"slices"
	"sync"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/phasing"
	"mtg-engine/engine/internal/world"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// scenario is a game of the corpus: play plays it, its players choosing with the chooser, and calls at with the game in each state it passes through.
type scenario struct {
	name string
	play func(t *testing.T, chooser Chooser, at func(g *Game, when string))
}

// scenarios are the games of the corpus that are played.
func scenarios() []scenario {
	return []scenario{
		{name: "cloning", play: func(t *testing.T, chooser Chooser, at func(*Game, string)) {
			t.Helper()
			g := mustCloningGame(t, chooser)
			mustPlayCloningScenario(t, g, func(when string) { at(g, when) })
		}},
		{name: "four_players", play: mustPlayFourPlayers},
		{name: "adjacent_leavers", play: mustPlayAdjacentLeavers},
		{name: "start_after_leavers", play: mustPlayStartAfterLeavers},
	}
}

// mustPlayFourPlayers plays the turns of four players whose permanents trigger on what happens in them, in which they gain and lose life, get poison counters and proliferate,
// and in the second of which player 3 loses the game and leaves it (800.4).
func mustPlayFourPlayers(t *testing.T, chooser Chooser, at func(g *Game, when string)) {
	t.Helper()

	g := mustCorpusGame(t, chooser, 4)
	told := func() { at(g, fmt.Sprintf("turn %d %v", g.world.Turn.Number(), g.world.Turn.Step())) }
	for _, name := range []string{"Zulaport Cutthroat", "Grenzo, Havoc Raiser", "Hardened Berserker"} {
		PutOntoBattlefield(g, 0, name)
	}
	rotpriest := PutOntoBattlefield(g, 1, "Venerated Rotpriest")
	PutOntoBattlefield(g, 1, "Vampire Nighthawk")
	PutOntoBattlefield(g, 1, "Treasure Nabber")
	PutOntoBattlefield(g, 2, "Thrummingbird")
	PutOntoBattlefield(g, 2, "Voidwing Hybrid")
	PutOntoBattlefield(g, 3, "Atraxa, Praetors' Voice")
	PutOntoBattlefield(g, 3, "Phyrexian Arena")
	charm := PutInHand(g, 0, "Hope Charm")[0]
	AddMana(g, 0, model.ColorWhite)
	if err := g.CastSpell(0, charm, CastChoices{Modes: []int{1}, Targets: [][]model.Target{{{Player: 2}}}}); err != nil {
		t.Fatalf("CastSpell(Hope Charm) returned unexpected error: %v", err)
	}
	told()
	blessing := PutInHand(g, 0, "Shieldmate's Blessing")[0]
	AddMana(g, 0, model.ColorWhite)
	if err := g.CastSpell(0, blessing, CastChoices{Targets: [][]model.Target{{{Object: rotpriest}}}}); err != nil {
		t.Fatalf("CastSpell(Shieldmate's Blessing) returned unexpected error: %v", err)
	}
	told()
	for turn := 1; g.world.Turn.Number() <= 3 && !g.outcome.Over(); {
		if g.world.Turn.Number() != turn {
			turn = g.world.Turn.Number()
			if turn == 2 {
				SetLife(g, 3, 1)
			}
		}
		if p, ok := DeclaringPlayer(g); ok {
			mustDeclare(t, g, p)
		} else {
			mustPass(t, g, g.WaitsOn().Player)
		}
		told()
	}
	if !g.HasLost(3) {
		t.Fatal("player 3 is still in the game, want them to have left it")
	}
}

// mustDeclare has the player attack with every creature that can, the last player still in the game while they are, or else the next one, and block with none.
func mustDeclare(t *testing.T, g *Game, p model.PlayerID) {
	t.Helper()

	if g.world.Turn.Step() != model.StepDeclareAttackers {
		if err := g.DeclareBlockers(p, nil); err != nil {
			t.Fatalf("DeclareBlockers(%d) returned unexpected error: %v", p, err)
		}
		return
	}
	defender := g.world.Players.NextInGame(p)
	if last := g.world.Players.Count() - 1; p != last && g.world.Players.InGame(last) {
		defender = last
	}
	var attacks []model.Attack
	for _, id := range g.Permanents(p) {
		if g.CanAttack(id) {
			attacks = append(attacks, model.Attack{Attacker: id, Defender: defender})
		}
	}
	if err := g.DeclareAttackers(p, attacks); err != nil {
		t.Fatalf("DeclareAttackers(%d, %+v) returned unexpected error: %v", p, attacks, err)
	}
}

// mustPlayAdjacentLeavers plays a game of five players in which players 1 and 2, the active player and the next one, lose at once (800.4j),
// after which a spell asks of them and does to them what a resolution can, among the players left.
func mustPlayAdjacentLeavers(t *testing.T, chooser Chooser, at func(g *Game, when string)) {
	t.Helper()

	g := mustCorpusGame(t, chooser, 5)
	told := func() { at(g, fmt.Sprintf("turn %d %v", g.world.Turn.Number(), g.world.Turn.Step())) }
	passTo := func(turn int) {
		for g.world.Turn.Number() != turn || g.world.Turn.Step() != model.StepPrecombatMain {
			mustPass(t, g, g.WaitsOn().Player)
			told()
		}
	}
	resolve := func(p model.PlayerID, name string, effect func(model.Ctx)) {
		card := model.Instant(model.CopiableValues{Name: name, Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(effect)}}})
		if err := g.CastSpell(p, PutCardInHand(g, p, card), CastChoices{}); err != nil {
			t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", p, name, err)
		}
		told()
		for len(g.world.Objects.Stack()) > 0 {
			mustPass(t, g, g.WaitsOn().Player)
			told()
		}
	}
	passTo(2) // player 1's
	var bears []model.ObjectID
	for _, p := range []model.PlayerID{0, 3, 4} {
		bears = append(bears, PutOntoBattlefield(g, p, "Grizzly Bears"), PutOntoBattlefield(g, p, "Grizzly Bears"))
	}
	PutInGraveyard(g, 0, "Grizzly Bears")
	dead := g.Graveyard(0)[0]

	resolve(1, "Exodus", func(ctx model.Ctx) { ctx.LoseLife(100, 1, 2) })
	resolve(3, "Aftermath", func(ctx model.Ctx) {
		ctx.ChooseSome(1, model.Purpose{}, 1, 1, bears) // another player chooses (800.4g)
		ctx.May(2, model.Purpose{Action: model.ActionDraw})
		ctx.MayPay(1, model.Purpose{Action: model.ActionSacrifice})
		ctx.MayPayLife(2, 1)
		ctx.SacrificeChosen(1, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, 0, 3, 4)
		ctx.Draw(1, 0, 2, 3)
		ctx.GainLife(2, 1, 3)
		ctx.LoseLife(1, 2, 4)
		ctx.GetCounters(model.CounterKindPoison, 1, 2, 4)
		ctx.Damage(ctx.Source(), 1, model.RecipientPlayers(2, 4)...)
		ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(2)}, dead)
		ctx.Scry(1, 1)
		ctx.Surveil(2, 1)
		ctx.LookAtTop(1, 1)
		ctx.PutBackInAnyOrder(2, 1)
	})
	passTo(3) // player 3's: player 2 has left (800.4k)
}

// mustPlayStartAfterLeavers starts a game of four players at an upkeep whose active player and the next one have no life: they lose before the turn begins,
// which the next player's replaces (800.4k), a permanent of theirs that came under their control that turn no longer new to it (302.6).
func mustPlayStartAfterLeavers(t *testing.T, chooser Chooser, at func(g *Game, when string)) {
	t.Helper()

	alive := PlayerStart{Life: 20, Library: NewLibrary(slices.Repeat([]string{"Island"}, 10)...)}
	dead := PlayerStart{Library: alive.Library}
	g, err := NewGameAt(mustCorpusConfig(t, chooser), Start{Turn: 2, Active: 1, Step: model.StepUpkeep, Players: []PlayerStart{alive, dead, dead, alive},
		Battlefield: []Permanent{{Card: "Grizzly Bears", Owner: 3, EnteredUnder: 3, SummoningSick: true}}})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}
	at(g, "started")
	mustPass(t, g, 3)
	at(g, "passed")
}

// mustCorpusGame returns a game of n players in player 0's first precombat main phase.
func mustCorpusGame(t *testing.T, chooser Chooser, n int) *Game {
	t.Helper()

	decks := slices.Repeat([]Deck{{Library: slices.Repeat([]string{"Island"}, 10)}}, n)
	g, err := NewGameWithoutOpeningHands(mustCorpusConfig(t, chooser), decks)
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	for g.world.Turn.Step() != model.StepPrecombatMain {
		mustPass(t, g, g.WaitsOn().Player)
	}
	return g
}

// allCardsCatalog is the catalog of package cards, built once, which the tests of the package's internals share: a test that writes into a card's face builds its own.
var allCardsCatalog = sync.OnceValues(func() (*Catalog, error) { return NewCatalog(cards.All()...) }) //nolint:gochecknoglobals // a read-only lookup table, built once

// mustAllCardsCatalog returns [allCardsCatalog], and fails the test if it can't be built.
func mustAllCardsCatalog(t *testing.T) *Catalog {
	t.Helper()

	catalog, err := allCardsCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	return catalog
}

// mustCorpusConfig returns the configuration of a corpus game of no format, its caches and fast paths checked at each read and its acts done again.
func mustCorpusConfig(t *testing.T, chooser Chooser) Config {
	t.Helper()

	checks := Checks{Replay: true, RecomputeEvery: 1, Report: func(err error) { t.Errorf("a check of the game: %v", err) }}
	return Config{Format: model.FormatNoCommander, Catalog: mustAllCardsCatalog(t), Chooser: chooser, Checks: checks}
}

// state is a game of the corpus as it was at some time.
type state struct {
	name string
	game *Game
	// playedOn holds the fingerprints of the games the two codes compared have both come to from the state, and played on alike ([mustCompare]).
	playedOn map[string]bool
}

// mustCorpus returns the states the old and the new code are compared on: each scenario's, at each change of what it tells and at each choice made in it,
// which is made in the middle of an act, and the states built by hand.
func mustCorpus(t *testing.T) []state {
	t.Helper()

	var states []state
	add := func(name string, g *Game) {
		clone := g.Clone()
		clone.waiting = nil // so that the code compared runs as it does in the middle of an act
		states = append(states, state{name: fmt.Sprintf("%03d %s", len(states), name), game: clone, playedOn: map[string]bool{}})
	}
	for _, s := range scenarios() {
		last := ""
		s.play(t, cloningStates(add), func(g *Game, when string) {
			if when != last {
				last = when
				add(s.name+" "+when, g)
			}
		})
	}

	add("set up", mustFingerprintedGame(t))

	batch := mustFingerprintedGame(t)
	batch.world.Batch.Begin()
	zonechange.Move(&batch.world, (*asks)(batch), objects.ZoneChange{ID: batch.Permanents(0)[0], Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
	add("a batch open", batch)

	inResolution := mustFingerprintedGame(t)
	setResolving(inResolution)
	add("resolving", inResolution)

	pending := mustFingerprintedGame(t)
	PutOntoBattlefield(pending, 0, "Zulaport Cutthroat")
	PutIntoGraveyard(pending, PutOntoBattlefield(pending, 0, "Grizzly Bears"))
	PutCounters(pending, PutOntoBattlefield(pending, 1, "Grizzly Bears"), model.CounterKindMinusOneMinusOne, 2)
	if pending.triggers.WaitingCount() == 0 {
		t.Fatal("no trigger is pending in the state built for one")
	}
	add("a trigger and a state-based action pending", pending)

	// No card of the catalog has these rules about some players only: player 0 can't gain life, and their opponent can't lose it (119.7, 119.8).
	ruled := mustFingerprintedGame(t)
	Create(ruled, ruled.Permanents(0)[0], 0, model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{
		{Mod: model.CantGainLife{Players: model.You()}},
		{Mod: model.CantLoseLife{Players: model.AnOpponent()}},
	}})
	add("life ruled", ruled)

	// What a turn reads as its steps and the next one begin: a hand over its maximum size (514.1), damage, on a phased-out permanent too (514.2), mana left unspent (500.5),
	// lands the next player has played (305.2), and an ability that works during its controller's turn alone.
	full := mustFingerprintedGame(t)
	PutInHand(full, 0, slices.Repeat([]string{"Island"}, 8)...)
	PutOntoBattlefield(full, 0, "Bedrock Tortoise")
	AddMana(full, 0, model.ColorWhite)
	full.world.Players.PlayedLand(1)
	out := PutOntoBattlefield(full, 0, "Grizzly Bears")
	full.world.Objects.MarkDamage(full.Permanents(0)[0], 1)
	full.world.Objects.MarkDamage(full.Permanents(0)[1], 1)
	full.world.Objects.MarkDamage(out, 1)
	Simultaneously(full, func() { phasing.PhaseOut(&full.world, (*asks)(full), []model.ObjectID{out}) })
	pump(full, full.Permanents(0)[0], 0, model.UntilEndOfYourNextTurn) // not at this turn's cleanup step, as it began during it
	add("a turn with much to end", full)

	// Player 1 has left before their turn comes, with effects of theirs that last until it (800.4k, 800.4m) and a permanent that phased out under their control (702.26n);
	// effects of player 2's last until their own turn, which comes next (611.2a).
	gone := mustCorpusGame(t, DefaultChooser{}, 3)
	taken, pumped := PutOntoBattlefield(gone, 0, "Grizzly Bears"), PutOntoBattlefield(gone, 0, "Grizzly Bears")
	Create(gone, taken, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{taken}, Mods: []model.Mod{model.GainControl{}}})
	Simultaneously(gone, func() { phasing.PhaseOut(&gone.world, (*asks)(gone), []model.ObjectID{taken}) })
	for _, p := range []model.PlayerID{1, 2} {
		pump(gone, pumped, p, model.UntilYourNextTurn)
		pump(gone, pumped, p, model.UntilEndOfYourNextTurn)
	}
	SetLife(gone, 1, 0)
	mustPass(t, gone, 0)
	if !gone.HasLost(1) {
		t.Fatal("player 1 is still in the game of the state built without them")
	}
	add("a player gone before their turn", gone)

	// A combat with a single attacker, whose blockers are declared next (508.8).
	lone := mustCorpusGame(t, DefaultChooser{}, 2)
	attacker := PutOntoBattlefield(lone, 0, "Grizzly Bears")
	for lone.world.Turn.Step() != model.StepDeclareAttackers {
		mustPass(t, lone, lone.WaitsOn().Player)
	}
	if err := lone.DeclareAttackers(0, []model.Attack{{Attacker: attacker, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	add("a lone attacker", lone)

	// A cleanup step of the second turn in which players receive priority, as a state-based action was performed in it (514.3a).
	cleanup := mustCorpusGame(t, DefaultChooser{}, 2)
	for cleanup.world.Turn.Number() != 2 || cleanup.world.Turn.Step() != model.StepEnd {
		mustPass(t, cleanup, cleanup.WaitsOn().Player) // before any creature is there to attack with
	}
	cutthroat := PutOntoBattlefield(cleanup, 0, "Zulaport Cutthroat")
	mustPass(t, cleanup, 1)
	PutCounters(cleanup, cutthroat, model.CounterKindMinusOneMinusOne, 1) // after the last check before the cleanup step
	mustPass(t, cleanup, 0)
	if cleanup.world.Turn.Step() != model.StepCleanup {
		t.Fatalf("the state built in a cleanup step is at %v", cleanup.world.Turn.Step())
	}
	add("priority in a cleanup step", cleanup)

	// The same step once its stack is empty, with damage and an effect of this turn to end: another cleanup step follows it (514.3a).
	mustPass(t, cleanup, 1)
	mustPass(t, cleanup, 0)
	if cleanup.world.Turn.Step() != model.StepCleanup || len(cleanup.world.Objects.Stack()) > 0 {
		t.Fatalf("the state built in a cleanup step is at %v with %d objects on the stack", cleanup.world.Turn.Step(), len(cleanup.world.Objects.Stack()))
	}
	damaged := PutOntoBattlefield(cleanup, 0, "Grizzly Bears")
	cleanup.world.Objects.MarkDamage(damaged, 1)
	pump(cleanup, damaged, 0, model.UntilEndOfTurn)
	add("another cleanup step to come", cleanup)

	// An end step with a state-based action to perform and nothing to trigger on it: it has the cleanup step give priority (514.3a), and leaves the passes counted (117.4).
	unnoticed := mustCorpusGame(t, DefaultChooser{}, 3)
	dying := PutOntoBattlefield(unnoticed, 0, "Grizzly Bears")
	mustPassToEndStep(t, unnoticed)
	PutCounters(unnoticed, dying, model.CounterKindMinusOneMinusOne, 2)
	add("a state-based action alone", unnoticed)

	// A control effect that ends as the next turn begins, which is noted as of that turn (611.2a, 302.6).
	lent := mustCorpusGame(t, DefaultChooser{}, 2)
	loan := PutOntoBattlefield(lent, 0, "Grizzly Bears")
	Create(lent, loan, 1, model.UntilYourNextTurn, model.Continuous{Objects: model.TheseObjects{loan}, Mods: []model.Mod{model.GainControl{}}})
	mustPassToEndStep(t, lent)
	add("control lent until the next turn", lent)

	// A tapped permanent of the active player that is phased out: it phases in, then untaps, in their untap step (502.1, 502.3).
	away := mustCorpusGame(t, DefaultChooser{}, 2)
	sleeper := PutOntoBattlefield(away, 0, "Grizzly Bears")
	Tap(away, sleeper)
	Simultaneously(away, func() { phasing.PhaseOut(&away.world, (*asks)(away), []model.ObjectID{sleeper}) })
	add("tapped and phased out", away)

	// A hand over its maximum size, which it has none of until the turn ends: it is discarded from before that effect ends (514.1, 514.2).
	allowed := mustCorpusGame(t, DefaultChooser{}, 2)
	PutInHand(allowed, 0, slices.Repeat([]string{"Island"}, 8)...)
	keeper := PutOntoBattlefield(allowed, 0, "Grizzly Bears")
	Create(allowed, keeper, 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{Players: model.You()}}}})
	add("no maximum hand size this turn", allowed)

	// The player with priority has lost, which ends the game (104.2a): the one left never received it.
	over := mustFingerprintedGame(t)
	SetLife(over, 0, 0)
	mustPass(t, over, 0)
	if !over.outcome.Over() {
		t.Fatal("the game goes on in the state built over")
	}
	add("the game over", over)

	for _, built := range slices.Concat(layeredStates(t), combatStates(t), counterStates(t), damageStates(t), settlingStates(t)) {
		add(built.name, built.game)
	}

	return states
}

// layeredStates returns the states built by hand in which what the layers do shows.
func layeredStates(t *testing.T) []state {
	t.Helper()

	// Abilities that layer 6 grants, a static one among them, in their place among the others (613.1f, 613.7a), and a value that reads the game (613.4a).
	granted := mustCorpusGame(t, DefaultChooser{}, 2)
	avacyn := PutOntoBattlefield(granted, 0, "Archangel Avacyn")
	hammer := PutOntoBattlefield(granted, 0, "Colossus Hammer")
	flight := PutOntoBattlefield(granted, 0, "Rune of Flight")
	if !Attach(granted, hammer, avacyn) || !Attach(granted, flight, hammer) {
		t.Fatal("the Hammer or the Rune isn't attached in the state built for granted abilities")
	}
	for _, name := range []string{"Gravity Sphere", "Chromatic Lantern", "Forest", "Swamp", "Nightmare"} {
		PutOntoBattlefield(granted, 0, name)
	}
	PutInGraveyard(granted, 0, "Nightmare")
	// A permanent that entered under another player's control than its owner's, which no effect makes (110.2a).
	PutInGraveyard(granted, 1, "Grizzly Bears")
	zonechange.Move(&granted.world, (*asks)(granted), objects.ZoneChange{ID: granted.Graveyard(1)[0], Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: 0}})

	// Effects that wait for those they depend on, which remove their abilities (613.8a-b).
	removed := mustCorpusGame(t, DefaultChooser{}, 2)
	for _, name := range []string{"Teferi, Mage of Zhalfir", "Dress Down", "Opalescence", "Humility", "Glorious Anthem", "Nightmare", "Swamp"} {
		PutOntoBattlefield(removed, 0, name)
	}
	PutInHand(removed, 0, "Grizzly Bears")

	// Control of the permanent that gives control (613.1b, 613.8a(b)).
	controlled := mustCorpusGame(t, DefaultChooser{}, 3)
	taken := PutOntoBattlefield(controlled, 1, "Grizzly Bears")
	magic := PutOntoBattlefield(controlled, 0, "Control Magic")
	confiscate := PutOntoBattlefield(controlled, 2, "Confiscate")
	if !Attach(controlled, magic, taken) || !Attach(controlled, confiscate, magic) {
		t.Fatal("Control Magic or Confiscate isn't attached in the state built for control")
	}
	// A static ability of a permanent another player than its owner controls, whose "you" is the former (109.5).
	if !Attach(controlled, PutOntoBattlefield(controlled, 2, "Confiscate"), PutOntoBattlefield(controlled, 1, "Glorious Anthem")) {
		t.Fatal("Confiscate isn't attached to Glorious Anthem in the state built for control")
	}
	PutOntoBattlefield(controlled, 2, "Grizzly Bears")

	// A player who leaves, before the Aura of theirs does: it gives them control no more (800.4a).
	leaving := mustCorpusGame(t, DefaultChooser{}, 3)
	kept := PutOntoBattlefield(leaving, 0, "Grizzly Bears")
	if !Attach(leaving, PutOntoBattlefield(leaving, 1, "Control Magic"), kept) {
		t.Fatal("Control Magic isn't attached in the state built for a player leaving")
	}
	leaving.world.Batch.Begin()
	leaving.world.Players.Leave(1)
	leaving.world.Layers.Changed()

	// Values that read the game once their effect has started, each depending on another, in a loop (613.8a-b). No catalog card does this.
	loop := mustCorpusGame(t, DefaultChooser{}, 2)
	for _, c := range []*model.OracleCard{
		powerOfCard("Anvil Effect", "Anvil", "Pawn"), creatureCard("Pawn", 1), creatureCard("Rook", 5), creatureCard("Anvil", 9),
		powerOfCard("Pawn Effect", "Pawn", "Rook"), powerOfCard("Rook Effect", "Rook", "Pawn"),
	} {
		PutCardOntoBattlefield(loop, 0, c)
	}

	// A bestowed permanent (702.103b), and a static ability a resolution grants, which no catalog card does.
	bestowed := mustCorpusGame(t, DefaultChooser{}, 2)
	host := PutOntoBattlefield(bestowed, 0, "Grizzly Bears")
	rollicker := PutInHand(bestowed, 0, "Nyxborn Rollicker")[0]
	AddMana(bestowed, 0, model.ColorRed)
	AddMana(bestowed, 0, model.ColorRed)
	choices := CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindBestow}, Targets: [][]model.Target{{{Object: host}}}}
	if err := bestowed.CastSpell(0, rollicker, choices); err != nil {
		t.Fatalf("CastSpell(Nyxborn Rollicker bestowed) returned unexpected error: %v", err)
	}
	mustPass(t, bestowed, 0)
	mustPass(t, bestowed, 1)
	Create(bestowed, host, 0, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{host}, Mods: []model.Mod{
		model.GrantAbility{Ability: model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
		}}},
	}})

	// A permanent phased out with the Aura that gives control of it (702.26g), and one a later resolution gives to another (613.7).
	phased := mustCorpusGame(t, DefaultChooser{}, 3)
	alone, both := PutOntoBattlefield(phased, 0, "Grizzly Bears"), PutOntoBattlefield(phased, 0, "Grizzly Bears")
	for _, id := range []model.ObjectID{alone, both} {
		if !Attach(phased, PutOntoBattlefield(phased, 1, "Control Magic"), id) {
			t.Fatal("Control Magic isn't attached in the state built for phasing")
		}
	}
	Create(phased, both, 2, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{both}, Mods: []model.Mod{model.GainControl{}}})
	Simultaneously(phased, func() { phasing.PhaseOut(&phased.world, (*asks)(phased), []model.ObjectID{alone, both}) })

	return []state{
		{name: "abilities granted", game: granted},
		{name: "abilities removed", game: removed},
		{name: "control of control", game: controlled},
		{name: "a player leaving", game: leaving},
		{name: "values in a loop", game: loop},
		{name: "bestowed", game: bestowed},
		{name: "phased out with their Auras", game: phased},
	}
}

// combatStates returns the states built by hand in which what combat does shows.
func combatStates(t *testing.T) []state {
	t.Helper()

	var states []state
	add := func(name string, g *Game) {
		clone := g.Clone()
		clone.waiting = nil
		states = append(states, state{name: name, game: clone})
	}

	// A declaration of attackers to make, with creatures that can attack and creatures that can't (508.1a), and planeswalkers to attack (508.1b).
	g := mustCorpusGame(t, DefaultChooser{}, 3)
	bears := PutOntoBattlefield(g, 0, "Grizzly Bears")
	Tap(g, PutOntoBattlefield(g, 0, "Hill Giant"))
	sick, hasty := PutOntoBattlefield(g, 0, "Grizzly Bears"), PutOntoBattlefield(g, 0, "Bloodbraid Elf")
	g.world.Objects.SetControlledSinceTurn(sick, g.world.Turn.Number())
	g.world.Objects.SetControlledSinceTurn(hasty, g.world.Turn.Number())
	angel := PutOntoBattlefield(g, 0, "Serra Angel")
	dreadmaw := PutOntoBattlefield(g, 0, "Colossal Dreadmaw")
	brute := PutOntoBattlefield(g, 0, "Boggart Brute")
	knight := PutOntoBattlefield(g, 0, "Youthful Knight")
	walker := PutOntoBattlefield(g, 1, "Vraska, Betrayal's Sting")
	PutCounters(g, walker, model.CounterKindLoyalty, 5) // one with none goes to its owner's graveyard (704.5i)
	spider := PutOntoBattlefield(g, 1, "Giant Spider")
	first, second := PutOntoBattlefield(g, 1, "Grizzly Bears"), PutOntoBattlefield(g, 1, "Grizzly Bears")
	fourth := PutOntoBattlefield(g, 1, "Grizzly Bears")
	Tap(g, PutOntoBattlefield(g, 1, "Grizzly Bears"))
	PutOntoBattlefield(g, 1, "Typhoid Rats")
	PutOntoBattlefield(g, 1, "Dauthi Horror")
	third := PutOntoBattlefield(g, 2, "Grizzly Bears")
	GiveUntilEndOfTurn(g, dreadmaw, model.NewKeywordSet(model.KeywordDeathtouch))
	GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(model.KeywordDoubleStrike))
	for p, ok := DeclaringPlayer(g); !ok || p != 0; p, ok = DeclaringPlayer(g) {
		mustPass(t, g, g.WaitsOn().Player)
	}
	add("attackers to declare", g)

	// The blockers of the attacks to declare, by two players in turn (802.4), on a flyer (702.9b), a creature with menace (702.111b), one with first strike and one with double strike.
	if err := g.DeclareAttackers(0, []model.Attack{
		{Attacker: bears, Defender: 1},
		{Attacker: angel, Defender: 2},
		{Attacker: dreadmaw, Defender: 1, Planeswalker: walker},
		{Attacker: brute, Defender: 1},
		{Attacker: knight, Defender: 2},
	}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	for p, ok := DeclaringPlayer(g); !ok || p != 1; p, ok = DeclaringPlayer(g) {
		mustPass(t, g, g.WaitsOn().Player)
	}
	add("blockers to declare", g)

	// The blockers declared: two on an attacker with trample and deathtouch, two on the one with menace, one on the one with first strike.
	if err := g.DeclareBlockers(1, []model.Block{{Blocker: spider, Attacker: dreadmaw}, {Blocker: first, Attacker: dreadmaw}, {Blocker: second, Attacker: brute}, {Blocker: fourth, Attacker: brute}}); err != nil {
		t.Fatalf("DeclareBlockers(1) returned unexpected error: %v", err)
	}
	if err := g.DeclareBlockers(2, []model.Block{{Blocker: third, Attacker: knight}}); err != nil {
		t.Fatalf("DeclareBlockers(2) returned unexpected error: %v", err)
	}
	add("blockers declared", g)

	// The first of two combat damage steps (510.4), in which players receive priority.
	between := g.Clone()
	for between.world.Turn.Step() != model.StepCombatDamage {
		mustPass(t, between, between.WaitsOn().Player)
	}
	add("between the combat damage steps", between)

	// Creatures and a planeswalker that left the battlefield or were removed from combat (506.4), an attacker with trample whose blockers all were (702.19d).
	removed := g.Clone()
	removed.combat.RemoveFromCombat(&removed.world, spider)
	removed.combat.RemoveFromCombat(&removed.world, first)
	removed.combat.RemoveFromCombat(&removed.world, walker)
	PutIntoGraveyard(removed, third)
	add("removed from combat", removed)

	// A planeswalker another player than the defending one controls, and a planeswalker that left: neither is attacked anymore (506.4c).
	taken := g.Clone()
	Create(taken, walker, 2, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})
	add("an attacked planeswalker stolen", taken)

	// Attackers, blockers and an attacked planeswalker that stopped being what they were, before the game settles (506.4).
	stopped := g.Clone()
	stopped.world.Batch.Begin()
	for _, id := range []model.ObjectID{bears, spider, walker} {
		Create(stopped, id, 0, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{
			model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact)}},
		}})
	}
	add("what stopped being in combat", stopped)

	// A player who left, attacked as they were: they declare no blockers (800.4a).
	departed := between.Clone()
	departed.world.Batch.Begin()
	departed.world.Players.Leave(1)
	departed.world.Layers.Changed()
	add("a defending player leaving", departed)

	return states
}

// counterStates returns the states built by hand in which what counters do shows.
func counterStates(t *testing.T) []state {
	t.Helper()

	// Rules that keep counters from being put (Melira) and replacements of those that are put (122.6, 614.1a), of which players who aren't active choose the order,
	// in APNAP order (616.1, 101.4); keyword counters (122.1b); permanents and players with counters to proliferate, twice for player 0 (701.34a, Tekuthal).
	g := mustCorpusGame(t, DefaultChooser{}, 3)
	bears := PutOntoBattlefield(g, 0, "Grizzly Bears")
	PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
	PutCounters(g, bears, model.CounterKindFlying, 1)
	PutCounters(g, PutOntoBattlefield(g, 0, "Hill Giant"), model.CounterKindFirstStrike, 2)
	PutOntoBattlefield(g, 0, "Vorinclex, Monstrous Raider")
	PutOntoBattlefield(g, 0, "Tekuthal, Inquiry Dominus")
	PutOntoBattlefield(g, 1, "Melira, Sylvok Outcast")
	PutOntoBattlefield(g, 1, "Conclave Mentor")
	PutCounters(g, PutOntoBattlefield(g, 1, "Grizzly Bears"), model.CounterKindMinusOneMinusOne, 1)
	PutCounters(g, PutOntoBattlefield(g, 1, "Vraska, Betrayal's Sting"), model.CounterKindLoyalty, 5)
	PutOntoBattlefield(g, 2, "Conclave Mentor")
	PutCounters(g, PutOntoBattlefield(g, 2, "Grizzly Bears"), model.CounterKindPlusOnePlusOne, 2)
	for p := range model.PlayerID(3) {
		g.world.Players.AddCounters(p, model.CounterKindPoison, int(p)+1)
	}

	// A player with counters has left: they aren't among those to proliferate (800.4).
	left := g.Clone()
	left.world.Batch.Begin()
	left.world.Players.Leave(2)
	left.world.Layers.Changed()

	return []state{{name: "counters", game: g}, {name: "a player with counters gone", game: left}}
}

// damageStates returns the states built by hand in which what damage does shows.
func damageStates(t *testing.T) []state {
	t.Helper()

	// Sources with infect, toxic, lifelink and deathtouch and a commander (120.3, 903.10a); planeswalkers, one of them a creature too (120.3c); damage that is doubled (614.1a).
	g := mustCorpusGame(t, DefaultChooser{}, 3)
	PutOntoBattlefield(g, 0, "Glistener Elf")
	PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	nighthawk := PutOntoBattlefield(g, 0, "Vampire Nighthawk")
	PutCommanderInCommandZone(g, 0, creatureCard("Captain", 3))
	PutCommanderOntoBattlefield(g, 0, 0)
	PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := PutOntoBattlefield(g, 1, "Hill Giant")
	walker := PutOntoBattlefield(g, 1, "Vraska, Betrayal's Sting")
	PutCounters(g, walker, model.CounterKindLoyalty, 3)
	PutOntoBattlefield(g, 2, "Twinflame Tyrant")
	risen := PutOntoBattlefield(g, 2, "Vraska, Betrayal's Sting")
	PutCounters(g, risen, model.CounterKindLoyalty, 4)
	Create(g, risen, 2, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{risen}, Mods: []model.Mod{
		model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)}, model.SetPT{PT: model.Fixed(model.PT{Power: 4, Toughness: 4})},
	}})

	// Shields that prevent the next damage to players and to a creature, of which the damage of several sources at once asks which is prevented (615.7), in APNAP order (101.4).
	shielded := g.Clone()
	for _, target := range []model.Target{{Player: 1}, {Player: 2}, {Object: giant}} {
		blessing := PutInHand(shielded, 0, "Shieldmate's Blessing")[0]
		AddMana(shielded, 0, model.ColorWhite)
		if err := shielded.CastSpell(0, blessing, CastChoices{Targets: [][]model.Target{{target}}}); err != nil {
			t.Fatalf("CastSpell(Shieldmate's Blessing) returned unexpected error: %v", err)
		}
		mustPass(t, shielded, 0)
		mustPass(t, shielded, 1)
		mustPass(t, shielded, 2)
	}
	if shielded.world.Effects.Count() < 3 {
		t.Fatalf("the state built with shields has %d effects, want the three shields", shielded.world.Effects.Count())
	}

	// The same shields while damage can't be prevented (615.12).
	unpreventable := shielded.Clone()
	Create(unpreventable, giant, 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.DamageCantBePrevented{}}}})

	// A source with lifelink that died, whose controller then left the game, as did the damage that would be dealt to them (800.4a, 800.4e).
	gone := g.Clone()
	PutIntoGraveyard(gone, nighthawk)
	SetLife(gone, 0, 0)
	mustPass(t, gone, 0)
	if !gone.HasLost(0) {
		t.Fatal("player 0 is still in the game of the state built without them")
	}

	return []state{
		{name: "sources of damage", game: g},
		{name: "damage with shields", game: shielded},
		{name: "damage that can't be prevented", game: unpreventable},
		{name: "a source of damage gone with its controller", game: gone},
	}
}

// unsettling is the state as the effects read it, for effects to end without the game settling.
type unsettling struct{ *world.State }

func (unsettling) Begin()                 {}
func (unsettling) End(eventbatch.Closing) {}

// givenByEffects returns how many permanents the game noted an effect as giving to a player, each written as two numbers, itself and that player.
func givenByEffects(g *Game) int {
	w := newWritten()
	g.permanents.Fingerprint(w)
	return len(w.nums["controlledByEffects"]) / 2
}

// settlingStates returns the states built by hand in which what closing a batch and settling do shows.
func settlingStates(t *testing.T) []state {
	t.Helper()

	// A batch open in which a creature with an Equipment and a bestowed Aura left, which become unattached as it closes (701.3d, 702.103f).
	hosts := mustCorpusGame(t, DefaultChooser{}, 2)
	host := PutOntoBattlefield(hosts, 0, "Grizzly Bears")
	PutOntoBattlefield(hosts, 0, "Zulaport Cutthroat")
	rollicker := PutInHand(hosts, 0, "Nyxborn Rollicker")[0]
	AddMana(hosts, 0, model.ColorRed)
	AddMana(hosts, 0, model.ColorRed)
	choices := CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindBestow}, Targets: [][]model.Target{{{Object: host}}}}
	if err := hosts.CastSpell(0, rollicker, choices); err != nil {
		t.Fatalf("CastSpell(Nyxborn Rollicker bestowed) returned unexpected error: %v", err)
	}
	mustPass(t, hosts, 0)
	mustPass(t, hosts, 1)
	if !Attach(hosts, PutOntoBattlefield(hosts, 0, "Colossus Hammer"), host) {
		t.Fatal("Colossus Hammer isn't attached in the state built for hosts leaving")
	}
	hosts.world.Batch.Begin()
	zonechange.Move(&hosts.world, (*asks)(hosts), objects.ZoneChange{ID: host, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})

	// Permanents of player 0 that entered under player 2's control, which effects give player 1, one of them phased out; player 2 then left the game,
	// so that the permanents are exiled once the effects end (800.4c, 702.26n).
	lent := mustCorpusGame(t, DefaultChooser{}, 3)
	var given []model.ObjectID
	for range 2 {
		PutInGraveyard(lent, 0, "Grizzly Bears")
		zonechange.Move(&lent.world, (*asks)(lent), objects.ZoneChange{ID: lent.Graveyard(0)[0], Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: 2}})
		id := lent.world.Objects.Battlefield()[len(lent.world.Objects.Battlefield())-1]
		Create(lent, id, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.GainControl{}}})
		given = append(given, id)
	}
	Simultaneously(lent, func() { phasing.PhaseOut(&lent.world, (*asks)(lent), given[1:]) })
	SetLife(lent, 2, 0)
	mustPass(t, lent, 0)
	if !lent.HasLost(2) || givenByEffects(lent) != 2 {
		t.Fatalf("the state built for control given of a player who left has %d permanents given, want 2", givenByEffects(lent))
	}

	// Creatures given by an effect of a player who left, which watch or are watched as they are exiled: one triggers on proliferating, another has an Equipment
	// that triggers on it leaving; an enchantment would have what is exiled go to the graveyard instead, which it no longer does once it has left (614.4).
	watched := mustCorpusGame(t, DefaultChooser{}, 3)
	PutCardOntoBattlefield(watched, 0, exileToGraveyardCard())
	var lentOut []model.ObjectID
	// An anthem is exiled before the creatures it pumps, whose last known information is taken while it is still there (608.2h).
	for _, id := range []model.ObjectID{PutInHand(watched, 0, "Glorious Anthem")[0], PutCardInHand(watched, 0, proliferationWatcherCard()), PutCardInHand(watched, 0, creatureCard("Watched", 2))} {
		zonechange.Move(&watched.world, (*asks)(watched), objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: 2}})
		id := watched.world.Objects.Battlefield()[len(watched.world.Objects.Battlefield())-1]
		Create(watched, id, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.GainControl{}}})
		lentOut = append(lentOut, id)
	}
	if !Attach(watched, PutCardOntoBattlefield(watched, 0, departureWatcherCard()), lentOut[2]) {
		t.Fatal("the Equipment isn't attached in the state built for what watches the exiles")
	}
	SetLife(watched, 2, 0)
	mustPass(t, watched, 0)
	if !watched.HasLost(2) || givenByEffects(watched) != 3 {
		t.Fatalf("the state built for what watches the exiles has %d permanents given, want 3", givenByEffects(watched))
	}

	// The same effects ended, with the game not settled yet, nor any event recorded.
	ended := lent.Clone()
	ended.world.Effects.EndAt(unsettling{&ended.world}, (*asks)(ended), continuous.LeftGame(1)) // the effects that give player 1 control

	// Control lent for as long as there is a creature: once every one has died, the effect ends as the batch closes, before the change of control is noted (611.2b, 302.6).
	loaned := mustCorpusGame(t, DefaultChooser{}, 2)
	rock := PutOntoBattlefield(loaned, 1, "Glorious Anthem")
	PutOntoBattlefield(loaned, 0, "Grizzly Bears")
	Create(loaned, rock, 0, model.ForAsLongAs(func(v model.View) bool {
		return len(v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})) > 0
	}), model.Continuous{Objects: model.TheseObjects{rock}, Mods: []model.Mod{model.GainControl{}}})

	return []state{
		{name: "control lent for as long as there is a creature", game: loaned},
		{name: "hosts left in an open batch", game: hosts},
		{name: "control given of a player who left", game: lent},
		{name: "exiles watched", game: watched},
		{name: "a change not settled", game: ended},
	}
}

// proliferationWatcherCard returns a creature that has its controller gain life whenever a player proliferates.
func proliferationWatcherCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Proliferation Watcher", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.Proliferate(model.APlayer()), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
	})
}

// departureWatcherCard returns an Equipment that has its controller gain life whenever the equipped creature leaves the battlefield.
func departureWatcherCard() *model.OracleCard {
	equipped := model.A(model.ObjectFilter{AttachedToSource: true})
	return model.Permanent(model.CopiableValues{
		Name: "Departure Watcher", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf(model.SubtypeEquipment),
		Abilities: []model.Ability{model.Whenever(model.LeavesTheBattlefield(equipped), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
	})
}

// exileToGraveyardCard returns an enchantment that puts a card that would be exiled into its owner's graveyard instead.
func exileToGraveyardCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: "Grave Keeping", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
		model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
			Text:    "If a card would be exiled, put it into its owner's graveyard instead.",
			Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneExile },
			Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
				m.To = model.ZoneGraveyard
				return m
			},
		}}}}},
	}})
}

// creatureCard returns a creature of the power and toughness, which does nothing else.
func creatureCard(name string, power int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: power, Toughness: power})
}

// powerOfCard returns an enchantment that sets the base power and toughness of the creatures named target to the power of the one named read,
// and gives them reach, so that it starts to apply before its value is read (613.6).
func powerOfCard(name, target, read string) *model.OracleCard {
	power := func(v model.View, _ model.Object) model.PT {
		for _, id := range v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}) {
			if o := v.Object(id); o.Name == read {
				return model.PT{Power: o.Power, Toughness: o.Power}
			}
		}
		return model.PT{}
	}
	return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
		model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Name == target }}},
			Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordReach)}, model.SetPT{PT: model.Dynamic(power)}},
		}},
	}})
}

// mustPassToEndStep passes priority until the end step, in a game with nothing to attack with that has not declared attackers.
func mustPassToEndStep(t *testing.T, g *Game) {
	t.Helper()

	for g.world.Turn.Step() != model.StepEnd {
		if p, ok := DeclaringPlayer(g); ok {
			_ = g.DeclareAttackers(p, nil) // declaring nothing is legal for the player the game waits on
			continue
		}
		mustPass(t, g, g.WaitsOn().Player)
	}
}

// pump has the object get +1/+1 for the duration, by an effect of player you's.
func pump(g *Game, id model.ObjectID, you model.PlayerID, until model.Duration) {
	Create(g, id, you, until, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}})
}

// cloningStates chooses as [DefaultChooser] does, once it has added the game, as it is then, to the states.
type cloningStates func(name string, g *Game)

func (add cloningStates) Choose(v PlayerView, c choices.Choice) (chosen []int, ok bool) {
	add(fmt.Sprintf("choosing %v", c.Purpose.Action), v.g)
	return DefaultChooser{}.Choose(v, c)
}
