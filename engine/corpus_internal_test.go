package engine

// The corpus of game states a mechanic's old and new code are compared on (docs/engine.md, "A mechanic moves out of Game", #277): the games played, which the golden test pins too,
// and states built by hand. It stays as the mechanics move.

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/cards"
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
	told := func() { at(g, fmt.Sprintf("turn %d %v", g.turn.Number(), g.turn.Step())) }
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
	AddMana(g, 0, ColorWhite)
	if err := g.CastSpell(0, charm, CastChoices{Modes: []int{1}, Targets: [][]Target{{{Player: 2}}}}); err != nil {
		t.Fatalf("CastSpell(Hope Charm) returned unexpected error: %v", err)
	}
	told()
	blessing := PutInHand(g, 0, "Shieldmate's Blessing")[0]
	AddMana(g, 0, ColorWhite)
	if err := g.CastSpell(0, blessing, CastChoices{Targets: [][]Target{{{Object: rotpriest}}}}); err != nil {
		t.Fatalf("CastSpell(Shieldmate's Blessing) returned unexpected error: %v", err)
	}
	told()
	for turn := 1; g.turn.Number() <= 3 && !g.over; {
		if g.turn.Number() != turn {
			turn = g.turn.Number()
			if turn == 2 {
				SetLife(g, 3, 1)
			}
		}
		if p, ok := g.DeclaringPlayer(); ok {
			mustDeclare(t, g, p)
		} else {
			g.PassPriority()
		}
		told()
	}
	if !g.HasLost(3) {
		t.Fatal("player 3 is still in the game, want them to have left it")
	}
}

// mustDeclare has the player attack with every creature that can, the last player still in the game while they are, or else the next one, and block with none.
func mustDeclare(t *testing.T, g *Game, p PlayerID) {
	t.Helper()

	if g.turn.Step() != StepDeclareAttackers {
		if err := g.DeclareBlockers(p, nil); err != nil {
			t.Fatalf("DeclareBlockers(%d) returned unexpected error: %v", p, err)
		}
		return
	}
	defender := g.players.NextInGame(p)
	if last := g.players.Count() - 1; p != last && g.players.InGame(last) {
		defender = last
	}
	var attacks []Attack
	for _, id := range g.Permanents(p) {
		if g.canAttack(id) {
			attacks = append(attacks, Attack{Attacker: id, Defender: defender})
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
	told := func() { at(g, fmt.Sprintf("turn %d %v", g.turn.Number(), g.turn.Step())) }
	passTo := func(turn int) {
		for g.turn.Number() != turn || g.turn.Step() != StepPrecombatMain {
			g.PassPriority()
			told()
		}
	}
	resolve := func(p PlayerID, name string, effect func(model.Ctx)) {
		card := model.Instant(model.CopiableValues{Name: name, Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(effect)}}})
		if err := g.CastSpell(p, PutCardInHand(g, p, card), CastChoices{}); err != nil {
			t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", p, name, err)
		}
		told()
		for len(g.objects.stack) > 0 {
			g.PassPriority()
			told()
		}
	}
	passTo(2) // player 1's
	var bears []ObjectID
	for _, p := range []PlayerID{0, 3, 4} {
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
		ctx.PutOntoBattlefieldUnder(2, false, dead)
		ctx.Scry(1, 1)
		ctx.Surveil(2, 1)
		ctx.LookAtTop(1, 1)
		ctx.RearrangeTop(2, 1)
	})
	passTo(3) // player 3's: player 2 has left (800.4k)
}

// mustPlayStartAfterLeavers starts a game of four players at an upkeep whose active player and the next one have no life: they lose before the turn begins,
// which the next player's replaces (800.4k), a permanent of theirs that came under their control that turn no longer new to it (302.6).
func mustPlayStartAfterLeavers(t *testing.T, chooser Chooser, at func(g *Game, when string)) {
	t.Helper()

	alive := PlayerStart{Life: 20, Library: slices.Repeat([]string{"Island"}, 10)}
	dead := PlayerStart{Library: alive.Library}
	g, err := NewGameAt(mustCorpusConfig(t, chooser), Start{Turn: 2, Active: 1, Step: StepUpkeep, Players: []PlayerStart{alive, dead, dead, alive},
		Battlefield: []Permanent{{Card: "Grizzly Bears", Owner: 3, EnteredUnder: 3, SummoningSick: true}}})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}
	at(g, "started")
	g.PassPriority()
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
	for g.turn.Step() != StepPrecombatMain {
		g.PassPriority()
	}
	return g
}

// mustCorpusConfig returns the configuration of a corpus game of no format, its caches and fast paths checked at each read and its acts done again.
func mustCorpusConfig(t *testing.T, chooser Chooser) Config {
	t.Helper()

	catalog, err := NewCatalog(cards.All()...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	checks := Checks{Replay: true, RecomputeEvery: 1, Report: func(err error) { t.Errorf("a check of the game: %v", err) }}
	return Config{Format: FormatNoCommander, Catalog: catalog, Chooser: chooser, Checks: checks}
}

// state is a game of the corpus as it was at some time.
type state struct {
	name string
	game *Game
}

// mustCorpus returns the states the old and the new code are compared on: each scenario's, at each change of what it tells and at each choice made in it,
// which is made in the middle of an act, and the states built by hand.
func mustCorpus(t *testing.T) []state {
	t.Helper()

	var states []state
	add := func(name string, g *Game) {
		clone := g.Clone()
		clone.waiting = nil // so that the code compared runs as it does in the middle of an act
		states = append(states, state{name: fmt.Sprintf("%03d %s", len(states), name), game: clone})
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
	batch.beginSimultaneous()
	batch.move(zoneMove{id: batch.Permanents(0)[0], enters: objectState{zone: zoneGraveyard}})
	add("a batch open", batch)

	resolving := mustFingerprintedGame(t)
	resolving.resolving = true
	add("resolving", resolving)

	pending := mustFingerprintedGame(t)
	PutOntoBattlefield(pending, 0, "Zulaport Cutthroat")
	PutIntoGraveyard(pending, PutOntoBattlefield(pending, 0, "Grizzly Bears"))
	PutCounters(pending, PutOntoBattlefield(pending, 1, "Grizzly Bears"), CounterKindMinusOneMinusOne, 2)
	if len(pending.pending) == 0 {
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
	AddMana(full, 0, ColorWhite)
	full.players.PlayedLand(1)
	out := PutOntoBattlefield(full, 0, "Grizzly Bears")
	full.objects.byID[full.Permanents(0)[0]].damage = 1
	full.objects.byID[full.Permanents(0)[1]].damage = 1
	full.objects.byID[out].damage = 1
	Simultaneously(full, func() { full.phaseOut([]ObjectID{out}) })
	pump(full, full.Permanents(0)[0], 0, model.UntilEndOfYourNextTurn) // not at this turn's cleanup step, as it began during it
	add("a turn with much to end", full)

	// Player 1 has left before their turn comes, with effects of theirs that last until it (800.4k, 800.4m) and a permanent that phased out under their control (702.26n);
	// effects of player 2's last until their own turn, which comes next (611.2a).
	gone := mustCorpusGame(t, DefaultChooser{}, 3)
	taken, pumped := PutOntoBattlefield(gone, 0, "Grizzly Bears"), PutOntoBattlefield(gone, 0, "Grizzly Bears")
	Create(gone, taken, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{taken}, Mods: []model.Mod{model.GainControl{}}})
	Simultaneously(gone, func() { gone.phaseOut([]ObjectID{taken}) })
	for _, p := range []PlayerID{1, 2} {
		pump(gone, pumped, p, model.UntilYourNextTurn)
		pump(gone, pumped, p, model.UntilEndOfYourNextTurn)
	}
	SetLife(gone, 1, 0)
	gone.PassPriority()
	if !gone.HasLost(1) {
		t.Fatal("player 1 is still in the game of the state built without them")
	}
	add("a player gone before their turn", gone)

	// A combat with a single attacker, whose blockers are declared next (508.8).
	lone := mustCorpusGame(t, DefaultChooser{}, 2)
	attacker := PutOntoBattlefield(lone, 0, "Grizzly Bears")
	for lone.turn.Step() != StepDeclareAttackers {
		lone.PassPriority()
	}
	if err := lone.DeclareAttackers(0, []Attack{{Attacker: attacker, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	add("a lone attacker", lone)

	// A cleanup step of the second turn in which players receive priority, as a state-based action was performed in it (514.3a).
	cleanup := mustCorpusGame(t, DefaultChooser{}, 2)
	for cleanup.turn.Number() != 2 || cleanup.turn.Step() != StepEnd {
		cleanup.PassPriority() // before any creature is there to attack with
	}
	cutthroat := PutOntoBattlefield(cleanup, 0, "Zulaport Cutthroat")
	cleanup.PassPriority()
	PutCounters(cleanup, cutthroat, CounterKindMinusOneMinusOne, 1) // after the last check before the cleanup step
	cleanup.PassPriority()
	if cleanup.turn.Step() != StepCleanup {
		t.Fatalf("the state built in a cleanup step is at %v", cleanup.turn.Step())
	}
	add("priority in a cleanup step", cleanup)

	// The same step once its stack is empty, with damage and an effect of this turn to end: another cleanup step follows it (514.3a).
	cleanup.PassPriority()
	cleanup.PassPriority()
	if cleanup.turn.Step() != StepCleanup || len(cleanup.objects.stack) > 0 {
		t.Fatalf("the state built in a cleanup step is at %v with %d objects on the stack", cleanup.turn.Step(), len(cleanup.objects.stack))
	}
	damaged := PutOntoBattlefield(cleanup, 0, "Grizzly Bears")
	cleanup.objects.byID[damaged].damage = 1
	pump(cleanup, damaged, 0, model.UntilEndOfTurn)
	add("another cleanup step to come", cleanup)

	// An end step with a state-based action to perform and nothing to trigger on it: it has the cleanup step give priority (514.3a), and leaves the passes counted (117.4).
	unnoticed := mustCorpusGame(t, DefaultChooser{}, 3)
	dying := PutOntoBattlefield(unnoticed, 0, "Grizzly Bears")
	mustPassToEndStep(unnoticed)
	PutCounters(unnoticed, dying, CounterKindMinusOneMinusOne, 2)
	add("a state-based action alone", unnoticed)

	// A control effect that ends as the next turn begins, which is noted as of that turn (611.2a, 302.6).
	lent := mustCorpusGame(t, DefaultChooser{}, 2)
	loan := PutOntoBattlefield(lent, 0, "Grizzly Bears")
	Create(lent, loan, 1, model.UntilYourNextTurn, model.Continuous{Objects: model.TheseObjects{loan}, Mods: []model.Mod{model.GainControl{}}})
	mustPassToEndStep(lent)
	add("control lent until the next turn", lent)

	// A tapped permanent of the active player that is phased out: it phases in, then untaps, in their untap step (502.1, 502.3).
	away := mustCorpusGame(t, DefaultChooser{}, 2)
	sleeper := PutOntoBattlefield(away, 0, "Grizzly Bears")
	Tap(away, sleeper)
	Simultaneously(away, func() { away.phaseOut([]ObjectID{sleeper}) })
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
	over.PassPriority()
	if !over.over {
		t.Fatal("the game goes on in the state built over")
	}
	add("the game over", over)

	return states
}

// mustPassToEndStep passes priority until the end step, in a game with nothing to attack with that has not declared attackers.
func mustPassToEndStep(g *Game) {
	for g.turn.Step() != StepEnd {
		if p, ok := g.DeclaringPlayer(); ok {
			_ = g.DeclareAttackers(p, nil) // declaring nothing is legal for the player the game waits on
			continue
		}
		g.PassPriority()
	}
}

// pump has the object get +1/+1 for the duration, by an effect of player you's.
func pump(g *Game, id ObjectID, you PlayerID, until model.Duration) {
	Create(g, id, you, until, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}}})
}

// cloningStates chooses as [DefaultChooser] does, once it has added the game, as it is then, to the states.
type cloningStates func(name string, g *Game)

func (add cloningStates) Choose(g *Game, c Choice) (chosen []int, now bool) {
	add(fmt.Sprintf("choosing %v", c.Purpose.Action), g)
	return DefaultChooser{}.Choose(g, c)
}
