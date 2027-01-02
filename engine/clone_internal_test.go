package engine

import (
	"cmp"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// TestCloneMidBatchKeepsItsOwnEvents checks #103: a game cloned while a batch is open, after permanents left the battlefield, keeps its own list of its events
// (a bestowed or enchanting permanent is unattached from what left as the batch closes, 701.3d), so what leaves in one game doesn't unattach what is attached to a permanent in the other.
// The white-box test reaches the open batch, which no act leaves open but a choice made in the middle of one.
func TestCloneMidBatchKeepsItsOwnEvents(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	for range 3 { // three leave, each in two events: the list then has room for a fourth's, in its backing array
		PutOntoBattlefield(g, 1, "Grizzly Bears")
	}
	hosts := make([]model.ObjectID, 0, 5)
	for range 2 {
		hosts = append(hosts, PutOntoBattlefield(g, 1, "Grizzly Bears"))
	}
	auras := make([]model.ObjectID, 0, 2)
	for _, h := range hosts {
		aura := PutOntoBattlefield(g, 0, "Control Magic")
		if !Attach(g, aura, h) {
			t.Fatalf("Attach(Control Magic, Grizzly Bears) = false, want true")
		}
		auras = append(auras, aura)
	}
	g.world.Batch.Begin()
	for _, id := range g.Permanents(1)[:3] {
		zonechange.Move(&g.world, (*asks)(g), objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
	}
	clone := g.Clone()

	zonechange.Move(&g.world, (*asks)(g), objects.ZoneChange{ID: hosts[0], Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
	zonechange.Move(&clone.world, (*asks)(clone), objects.ZoneChange{ID: hosts[1], Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
	g.world.End((*asks)(g))
	clone.world.End((*asks)(clone))

	if got := g.world.Objects.Object(auras[0]).AttachedTo; got != 0 {
		t.Errorf("in the original game, Control Magic on the Grizzly Bears that left is attached to %d, want nothing", got)
	}
	if got := g.world.Objects.Object(auras[1]).AttachedTo; got != hosts[1] {
		t.Errorf("in the original game, Control Magic on the Grizzly Bears that left in the clone is attached to %d, want %d: the clone's host leaving was seen by the original", got, hosts[1])
	}
	if got := clone.world.Objects.Object(auras[1]).AttachedTo; got != 0 {
		t.Errorf("in the clone, Control Magic on the Grizzly Bears that left is attached to %d, want nothing", got)
	}
	if got := clone.world.Objects.Object(auras[0]).AttachedTo; got != hosts[0] {
		t.Errorf("in the clone, Control Magic on the Grizzly Bears that left in the original is attached to %d, want %d: the original's host leaving was seen by the clone", got, hosts[0])
	}
}

// TestGameKeptKeepsNoJournal checks #104: the game a journal keeps, a copy of the game ([Game.copyTo]), keeps no journal of its own,
// which would hold the game kept before it, and so every game kept since the game began, as long as the game is played.
func TestGameKeptKeepsNoJournal(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	for range 2 * actsKept { // kept again at least once, from a game that kept one already
		g.PassPriority()
		g.Clone() // which lends the game kept, so that keeping again keeps another
	}

	kept := g.driver.journal.kept
	if kept == nil {
		t.Fatal("the game keeps nothing after its acts, want the game as it was some acts ago")
	}
	if got := kept.game.driver.journal.kept; got != nil {
		t.Errorf("the game kept keeps a game of its own, %p, want none", got)
	}
}

// TestCloneKeepsItselfAsOftenAsItsOriginal checks #104: a clone keeps itself every so many acts, as the game it was made of does ([Game.copyTo]), not at each act.
func TestCloneKeepsItselfAsOftenAsItsOriginal(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	KeepEvery(g, 100)
	g.PassPriority()
	clone := g.Clone()
	kept := clone.driver.journal.kept

	clone.PassPriority()
	clone.PassPriority()

	if got := clone.driver.journal.kept; got != kept {
		t.Errorf("the clone keeps %p after two acts, want %p, the game it was made with, as it keeps itself every 100 acts", got, kept)
	}
}

// TestAnsweredGameKeepsItselfAsBefore checks #104: answering a choice, which does the acts again from the game kept, leaves the game keeping itself as often as it did, not as the game kept did.
func TestAnsweredGameKeepsItselfAsBefore(t *testing.T) {
	t.Parallel()

	library := slices.Repeat([]string{"Island"}, 10)
	g, err := NewGame(Config{Format: model.FormatNoCommander, Catalog: mustAllCardsCatalog(t), Chooser: waitingChooser{}}, []Deck{{Library: library}, {Library: library}})
	if err != nil {
		t.Fatalf("NewGame() returned unexpected error: %v", err)
	}
	KeepEvery(g, 100) // once the game kept, which keeps itself every actsKept acts, waits for the mulligans
	for c, ok := Waiting(g); ok; c, ok = Waiting(g) {
		chosen, _ := DefaultChooser{}.Choose(g.ViewOf(c.Player), c)
		if err := g.Answer(chosen); err != nil {
			t.Fatalf("Answer(%v) returned unexpected error: %v", chosen, err)
		}
	}

	for range actsKept {
		g.PassPriority()
	}

	if got := len(g.driver.journal.acts); got <= actsKept {
		t.Errorf("the game was kept again %d acts ago, want it kept every 100 acts as it was before the choice was answered", got)
	}
}

// waitingChooser has the game wait for every choice.
type waitingChooser struct{}

func (waitingChooser) Choose(PlayerView, choices.Choice) (chosen []int, now bool) { return nil, false }

// TestCloneSharesNoMemoryWithItsOriginal checks #104: a clone of a game shares no slice, map or pointer with it, field by field and into what they hold,
// but the memory nothing changes in place, which both reach through the fields sharedByClones names, and what isn't the game's state (outsideTheGame);
// so that what one game changes in place the other doesn't see. Neither does the game its journal keeps, the other copy [Game.copyTo] makes. A three-player Commander game is cloned after each act and at each choice, in states that have every other such field hold memory:
// a batch of events open as Chameleon, Master of Disguise and Voidwing Hybrid return from exile together, Control Magic and Act of Treason in force,
// Zulaport Cutthroats' triggers waiting to be ordered and Archangel Avacyn's delayed one waiting for the upkeep, and a combat with first strike
// in which a planeswalker changes controllers while the Youthful Knight attacks it, Brokers Confluence phases out a blocker and Grenzo, Havoc Raiser, a commander, deals combat damage and goads.
// An effect waiting for its duration to start is in a game of its own, as are an ability done once each turn on the stack, what a player knows of a library, what a spell has revealed of it and a top card revealed there. Another has an attacking creature exiled. Another game has two Colossal Dreadmaws blocked, and is cloned at the choice of the second one's damage, the first's assigned and not yet dealt.
func TestCloneSharesNoMemoryWithItsOriginal(t *testing.T) {
	t.Parallel()

	chooser := &cloningChooser{fields: map[string]bool{}}
	g := mustCloningGame(t, chooser)
	mustPlayCloningScenario(t, g, func(when string) { chooser.compare(g, when) })
	mustDivideTwoAttackersDamage(t, mustCloningGame(t, chooser))
	removing := mustCloningGame(t, chooser)
	mustRemoveAnAttacker(t, removing)
	chooser.compare(removing, "a creature was removed from combat")
	removing.world.Turn.AddExtraTurn(0) // one extra turn is taken next, and one still waits then
	removing.world.Turn.AddExtraTurn(0)
	for turn := removing.Turn(); removing.Turn() == turn; {
		removing.PassPriority()
	}
	chooser.compare(removing, "a turn with an attack is over")
	smashing := mustCloningGame(t, chooser)
	mustDivideDamage(t, smashing)
	chooser.compare(smashing, "a spell that divides its damage is on the stack")
	for len(smashing.Stack()) > 0 {
		smashing.PassPriority()
	}
	chooser.compare(smashing, "a permanent has been dealt damage this turn")
	emblem := mustCloningGame(t, chooser)
	mustGetAnEmblem(t, emblem)
	chooser.compare(emblem, "a player has an emblem")
	paragon := mustCloningGame(t, chooser)
	mustHaveAParagonTrigger(t, paragon)
	chooser.compare(paragon, "an ability done once each turn is on the stack")
	replicated := mustCloningGame(t, chooser)
	mustReplicate(t, replicated)
	chooser.compare(replicated, "a replicated spell is on the stack")
	chooser.compare(mustConvoke(t, chooser), "a spell a creature convoked is on the stack")
	unstarted := mustCloningGame(t, chooser)
	createUnstarted(unstarted)
	chooser.compare(unstarted, "an effect waits for its duration to start")
	knowing := mustCloningGame(t, chooser)
	knowing.knowledge.Look(0, knowing.Library(0))
	knowing.knowledge.Reveal(&knowing.world, knowing.Library(0))
	knowing.knowledge.LetControllerLook(knowing.Library(0)[0], 0)
	chooser.compare(knowing, "a player knows cards of a library")
	exiled := zonechange.Move(&knowing.world, (*asks)(knowing), objects.ZoneChange{ID: knowing.Library(0)[0], Enters: layers.ObjectState{Zone: model.ZoneExile}})
	knowing.knowledge.TurnedFaceDown(&knowing.world, (*asks)(knowing), exiled.Became, model.ZoneLibrary)
	chooser.compare(knowing, "a player may look at a card in exile")
	PutOntoBattlefield(knowing, 0, "Garruk's Horde")
	chooser.compare(knowing, "an effect reveals the top card of a library")

	reported := map[string]bool{}
	for _, c := range chooser.compared {
		for _, s := range c.shared {
			if !reported[s.field] {
				reported[s.field] = true
				t.Errorf("%s: %s", c.when, s)
			}
		}
	}
	for _, field := range slices.Sorted(maps.Keys(chooser.fields)) {
		if !chooser.fields[field] {
			t.Errorf("%s holds no memory in any game the test clones, want it to in one: play to a state that fills it", field)
		}
	}
	for _, field := range slices.Sorted(maps.Keys(outsideTheGame)) {
		if _, ok := chooser.fields[field]; !ok {
			t.Errorf("outsideTheGame lists %s, which no game the test clones reaches", field)
		}
	}
	for _, field := range slices.Sorted(maps.Keys(sharedByClones)) {
		if _, ok := chooser.fields[field]; !ok {
			t.Errorf("sharedByClones lists %s, which no game the test clones reaches", field)
		}
	}
}

// setResolving has the game say a spell or ability is resolving, which only the resolution of the stack has it say in a game.
func setResolving(g *Game) {
	f := reflect.ValueOf(&g.stackResolving).Elem().FieldByName("resolving")
	reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem().SetBool(true)
}

// createUnstarted has the resolution in progress create an effect whose duration hasn't started (611.2b).
func createUnstarted(g *Game) {
	bears := PutOntoBattlefield(g, 1, "Grizzly Bears")
	setResolving(g)
	never := model.ForAsLongAs(func(model.View) bool { return false })
	Create(g, bears, 0, never, model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.GainControl{}}})
}

// mustDivideDamage has player 0 cast Shatterskull Smashing, its damage divided between two creatures.
func mustDivideDamage(t *testing.T, g *Game) {
	t.Helper()

	first, second := PutOntoBattlefield(g, 1, "Grizzly Bears"), PutOntoBattlefield(g, 1, "Grizzly Bears")
	card := PutInHand(g, 0, "Shatterskull Smashing")[0]
	for range 4 {
		AddMana(g, 0, model.ColorRed)
	}
	choices := CastChoices{X: 2, Targets: [][]model.Target{{{Object: first}, {Object: second}}}, Division: [][]int{{1, 1}}}
	if err := g.CastSpell(0, card, choices); err != nil {
		t.Fatalf("CastSpell(Shatterskull Smashing) returned unexpected error: %v", err)
	}
}

// mustReplicate has player 0 cast an Everflowing Chalice, paying once the replicate Hugh, First of Many gives it.
func mustReplicate(t *testing.T, g *Game) {
	t.Helper()

	PutOntoBattlefield(g, 0, "Hugh, First of Many")
	card := PutInHand(g, 0, "Everflowing Chalice")[0]
	for range 3 {
		AddMana(g, 0, model.ColorBlue)
	}
	if err := g.CastSpell(0, card, CastChoices{Times: []int{0, 1}}); err != nil {
		t.Fatalf("CastSpell(Everflowing Chalice, replicated once) returned unexpected error: %v", err)
	}
}

// mustConvoke starts a game in which player 0 casts Lethal Scheme, convoked by their four creatures, which it then has on the stack.
// They pay it all, so no mana is added: a pool that has held some keeps its empty slices, which the other games compared never fill.
func mustConvoke(t *testing.T, chooser Chooser) *Game {
	t.Helper()

	cfg := mustCloningConfig(t, chooser)
	cfg.Format = model.FormatNoCommander
	g, err := NewGameAt(cfg, Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []PlayerStart{{Life: 20, Hand: []string{"Lethal Scheme"}}, {Life: 20}},
		Battlefield: []Permanent{
			{Card: "Typhoid Rats"}, {Card: "Typhoid Rats"}, {Card: "Grizzly Bears"}, {Card: "Grizzly Bears"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}
	target := []model.Target{model.TargetObject(g.Permanents(1)[0])}
	if err := g.CastSpell(0, g.Hand(0)[0], CastChoices{Targets: [][]model.Target{target}}); err != nil {
		t.Fatalf("CastSpell(Lethal Scheme, convoked) returned unexpected error: %v", err)
	}
	return g
}

// mustHaveAParagonTrigger has player 0 gain life with Nykthos Paragon on the battlefield, whose ability it then has on the stack.
func mustHaveAParagonTrigger(t *testing.T, g *Game) {
	t.Helper()

	PutOntoBattlefield(g, 0, "Nykthos Paragon")
	if _, err := g.PlayLand(0, PutInHand(g, 0, "Radiant Fountain")[0]); err != nil {
		t.Fatalf("PlayLand(Radiant Fountain) returned unexpected error: %v", err)
	}
	g.PassPriority()
	g.PassPriority()
	g.PassPriority()
}

// mustGetAnEmblem has player 0 activate the −7 of Liliana, the Last Hope, and lets it resolve.
func mustGetAnEmblem(t *testing.T, g *Game) {
	t.Helper()

	walker := PutOntoBattlefield(g, 0, "Liliana, the Last Hope")
	PutCounters(g, walker, model.CounterKindLoyalty, 7)
	if err := g.ActivateAbility(0, walker, 2, CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Liliana, −7) returned unexpected error: %v", err)
	}
	for len(g.Stack()) > 0 {
		g.PassPriority()
	}
}

// mustDivideTwoAttackersDamage has two Colossal Dreadmaws of player 0 attack, each blocked, and deal their damage, so that the chooser is asked for the second division
// of combat damage, with the first assigned and not yet dealt.
func mustDivideTwoAttackersDamage(t *testing.T, g *Game) {
	t.Helper()

	first, second := PutOntoBattlefield(g, 0, "Colossal Dreadmaw"), PutOntoBattlefield(g, 0, "Colossal Dreadmaw")
	blocks := []model.Block{{Blocker: PutOntoBattlefield(g, 1, "Grizzly Bears"), Attacker: first}, {Blocker: PutOntoBattlefield(g, 1, "Grizzly Bears"), Attacker: second}}
	for g.world.Turn.Step() != model.StepDeclareAttackers {
		g.PassPriority()
	}
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: first, Defender: 1}, {Attacker: second, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	for g.world.Turn.Step() != model.StepDeclareBlockers {
		g.PassPriority()
	}
	for p, ok := DeclaringPlayer(g); ok; p, ok = DeclaringPlayer(g) {
		declared := blocks
		if p != 1 {
			declared = nil
		}
		if err := g.DeclareBlockers(p, declared); err != nil {
			t.Fatalf("DeclareBlockers(%d) returned unexpected error: %v", p, err)
		}
	}
	for g.world.Turn.Step() != model.StepPostcombatMain {
		g.PassPriority()
	}
}

// mustRemoveAnAttacker has Grizzly Bears attack and exiles it, so that the game keeps the attack of a creature removed from combat.
func mustRemoveAnAttacker(t *testing.T, g *Game) {
	t.Helper()

	bears := PutOntoBattlefield(g, 0, "Grizzly Bears")
	for g.world.Turn.Step() != model.StepDeclareAttackers {
		g.PassPriority()
	}
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	ExilePermanent(g, bears)
}

// mustPlayCloningScenario plays the game of [mustCloningGame] through the states [TestCloneSharesNoMemoryWithItsOriginal] names, and calls compare at each;
// the corpus of the equality tests plays it too ([mustCorpus]).
func mustPlayCloningScenario(t *testing.T, g *Game, compare func(when string)) {
	t.Helper()

	cast := func(name string, choices CastChoices, mana ...model.Color) { // player 0 casts
		t.Helper()
		id := PutInHand(g, 0, name)[0]
		for _, c := range mana {
			AddMana(g, 0, c)
		}
		if err := g.CastSpell(0, id, choices); err != nil {
			t.Fatalf("CastSpell(0, %s, %+v) returned unexpected error: %v", name, choices, err)
		}
		compare(name + " on the stack")
		for len(g.world.Objects.Stack()) > 0 {
			g.PassPriority()
		}
		compare(name + " resolved")
	}

	grenzo := PutCommanderOntoBattlefield(g, 0, 0)
	PutOntoBattlefield(g, 0, "Archangel Avacyn")
	PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	controlled, blocker, taken := PutOntoBattlefield(g, 1, "Grizzly Bears"), PutOntoBattlefield(g, 1, "Grizzly Bears"), PutOntoBattlefield(g, 1, "Hill Giant")
	PutOntoBattlefield(g, 1, "Giant Spider")
	walker := PutOntoBattlefield(g, 1, "Liliana, the Last Hope") // which the Knight attacks until player 0 gains control of it
	PutCounters(g, walker, model.CounterKindLoyalty, 3)
	ExilePermanent(g, PutOntoBattlefield(g, 0, "Voidwing Hybrid"))
	ExilePermanent(g, PutOntoBattlefield(g, 0, "Chameleon, Master of Disguise"))
	elves, exiled := PutOntoBattlefield(g, 2, "Llanowar Elves"), g.Exile()
	Simultaneously(g, func() { // Chameleon's choice of what to copy is made with the batch open, after the Elves left and the Hybrid returned
		ExilePermanent(g, elves)
		for _, id := range exiled {
			ReturnFromExile(g, id)
		}
	})
	compare("the batch closed")

	cast("Control Magic", CastChoices{Targets: [][]model.Target{{{Object: controlled}}}}, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	cast("Act of Treason", CastChoices{Targets: [][]model.Target{{{Object: taken}}}}, model.ColorRed, model.ColorRed, model.ColorRed)
	cast("Toxic Deluge", CastChoices{X: 1}, model.ColorBlack, model.ColorBlack, model.ColorBlack) // the Cutthroats and the Hybrid die
	knight := PutOntoBattlefield(g, 0, "Youthful Knight")
	PutCounters(g, knight, model.CounterKindFlying, 1) // which Brokers Confluence proliferates twice

	for g.world.Turn.Step() != model.StepDeclareAttackers {
		g.PassPriority()
	}
	compare("declaring attackers")
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: grenzo, Defender: 1}, {Attacker: knight, Defender: 1, Planeswalker: walker}, {Attacker: taken, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	Create(g, walker, 0, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}}) // the Knight's planeswalker changes controllers
	for g.world.Turn.Step() != model.StepDeclareBlockers {
		g.PassPriority()
	}
	for p, ok := DeclaringPlayer(g); ok; p, ok = DeclaringPlayer(g) {
		var blocks []model.Block
		if p == 1 {
			blocks = []model.Block{{Blocker: blocker, Attacker: taken}}
		}
		if err := g.DeclareBlockers(p, blocks); err != nil {
			t.Fatalf("DeclareBlockers(%d) returned unexpected error: %v", p, err)
		}
	}
	cast("Brokers Confluence", CastChoices{Modes: []int{0, 0, 1}, Targets: [][]model.Target{{{Object: blocker}}}}, model.ColorWhite, model.ColorBlue, model.ColorGreen, model.ColorGreen, model.ColorGreen)
	for g.world.Turn.Step() != model.StepPostcombatMain {
		g.PassPriority()
		compare(g.world.Turn.Step().String())
	}
	cast("Swords to Plowshares", CastChoices{Targets: [][]model.Target{{{Object: controlled}}}}, model.ColorWhite)
}

// mustCloningGame returns a three-player Commander game in player 0's first precombat main phase, in which the players choose with the chooser,
// and its caches and fast paths are checked at each read and its acts done again, what the checks tell failing the test.
func mustCloningGame(t *testing.T, chooser Chooser) *Game {
	t.Helper()

	cfg := mustCloningConfig(t, chooser)
	library := []string{"Island", "Island", "Island", "Island", "Island"}
	decks := []Deck{
		{Commanders: []string{"Grenzo, Havoc Raiser"}, Library: library},
		{Commanders: []string{"Tekuthal, Inquiry Dominus"}, Library: library},
		{Commanders: []string{"Atraxa, Praetors' Voice"}, Library: library},
	}
	g, err := NewGameWithoutOpeningHands(cfg, decks)
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	for g.world.Turn.Step() != model.StepPrecombatMain {
		g.PassPriority()
	}
	return g
}

// mustCloningConfig is the configuration of the games the walk clones: a commander game of the catalog with every check.
func mustCloningConfig(t *testing.T, chooser Chooser) Config {
	t.Helper()

	checks := Checks{Replay: true, Cards: true, RecomputeEvery: 1, Report: func(err error) { t.Errorf("a check of the game: %v", err) }}
	return Config{Format: model.FormatCommander, Catalog: mustAllCardsCatalog(t), Chooser: chooser, Checks: checks}
}

// outsideTheGame names the fields, as "type.field", whose memory isn't the game's state, each with why: the walk of [TestCloneSharesNoMemoryWithItsOriginal] doesn't enter them.
var outsideTheGame = map[string]string{ //nolint:gochecknoglobals // a read-only table of the test
	"engine.Game.catalog": "the cards the decks can name, which never change",
	"world.State.viewer":  "the game the state is part of, as it asks it for the cards' views, which each copy binds to its own ([world.State.Bind])",
	"engine.Game.driver": "the replay driver and its chooser, which holds no mutable state that affects its answers ([Chooser]), not the game's state: its journal's game kept is lent to the clone, which keep replaces from then on, and its acts and answers are clipped " +
		"so that an append copies them ([journal.lend]), the test comparing the game kept with the game itself; a copy keeps the fault of the play, not why doing the acts again diverged, and has no observer ([driver.forCopy])",
}

// sharedByClones names the fields, as "type.field", whose memory a game shares with its clones on purpose ([Game.Clone]), each with why:
// nothing changes it in place once it is made, so that a change makes new memory. The walk of [TestCloneSharesNoMemoryWithItsOriginal] marks what they reach as shared,
// which a copy may reach too, but which reaches none of the memory a game doesn't share.
var sharedByClones = map[string]string{ //nolint:gochecknoglobals // a read-only table of the test
	"engine.Game.waiting":     "the choice waited for, which nothing changes",
	"eventbatch.Batch.before": "the battlefield as the batch's replacement effects read it, built whole by its first read, then only read until the batch closes ([replacement.BeforeEvent])",
	// The game's derived data, from the layers.
	"layers.derived.layers": "the table of the battlefield, which nothing modifies once deduced ([layers.Layers])",
	// The cards' data, and what their abilities and resolutions made of it.
	"objects.Card.entry":                         "the card's entry in the catalog, or the one a token was created with, which nothing changes",
	"layers.Object.Entry":                        "the entry of the object's card, as objects.Card.entry",
	"layers.ObjectState.Becomes":                 "what the alternative cost the spell was cast for makes it, of the card's face",
	"layers.ObjectState.CopiedFace":              "the face the permanent copied as it entered, made then ([replacement.CopiedFace])",
	"layers.ObjectState.Entering":                "nil in every state an object is in ([layers.ObjectState])",
	"objects.Object.ability":                     "what an ability on the stack is, read-only ([objects.Object])",
	"triggering.pendingTrigger.ability":          "what the triggered ability is on the stack, read-only as an object's ability",
	"triggering.delayedTriggeredAbility.ability": "the ability the resolution created, which nothing changes",
	"triggering.pendingTrigger.usedUp":           "the delayed triggered ability that triggered, a copy of it that nothing changes",
	"objects.Object.triggering":                  "what the triggering determined, as it triggered",
	"triggering.Triggered.triggering":            "what the triggering determined, as it triggered",
	"objects.turnMemory.damagedBy":               "replaced rather than written to as the permanent is dealt damage ([objects.Table])",
	"objects.CastRecord.Modes":                   "chosen as the spell was cast, read-only then ([objects.CastRecord])",
	"objects.CastRecord.Targets":                 "chosen as the spell was cast, read-only then ([objects.CastRecord])",
	"objects.CastRecord.Division":                "announced as the spell was cast, read-only then ([objects.CastRecord])",
	"objects.CastRecord.Replicates":              "paid as the spell was cast, read-only then ([objects.CastRecord])",
	"cardtext.AbilityKey.Face":                   "the face an ability is printed on, which nothing changes",
	"objects.CastRecord.Paid":                    "chosen as the spell was cast, read-only then ([objects.CastRecord])",
	"objects.CastRecord.Convoked":                "tapped as the spell was cast, read-only then ([objects.CastRecord])",
	"objects.CastRecord.Replacements":            "those that came with the spell as it was cast, read-only then ([objects.CastRecord])",
	"casting.spellCast.spell":                    "what the spell was as it became cast",
	"combat.declaration.as":                      "what the creature was as it was declared as an attacker",
	"permanents.entry.as":                        "what the permanent was as it entered",
	"permanents.departure.as":                    "what the permanent was as it left the battlefield",
	"layers.Effect.Objects":                      "nothing changes an effect once it is created but what is left of its shield, a value (the effects of `continuous`)",
	"layers.Effect.Parts":                        "nothing changes an effect once it is created but what is left of its shield, a value (the effects of `continuous`)",
	"continuous.effect.rules":                    "nothing changes an effect once it is created but what is left of its shield, a value (the effects of `continuous`)",
	"continuous.effect.replacements":             "nothing changes an effect once it is created but what is left of its shield, a value (the effects of `continuous`)",
	"continuous.unstarted.scope":                 "nothing changes a waiting effect: it begins or is dropped",
	// What changes replaces.
	"layers.Object.LastKnown":     "nothing changes it once it is taken ([objects.Object])",
	"layers.Object.KeywordStamps": "a change replaces the slice ([Game.Clone])",
	"model.Counters.s":            "a change returns a new value ([model.Counters])",
	"objects.Table.stacked":       "replaced rather than written to, its keys as the catalog's faces ([objects.Table.SetSourceAbility])",
}

// cloningChooser makes each choice as [DefaultChooser] does, once it has compared the game with a clone of it, as the game is then.
type cloningChooser struct {
	compared []comparison
	// fields are the slice, map, pointer and interface fields the walks of the games compared met outside shared memory, and those of outsideTheGame and sharedByClones,
	// as "type.field": true for one that held memory in one of the games, and for one listed.
	fields map[string]bool
}

// comparison is what a game shared with its clone, and with the game its journal keeps, at a time.
type comparison struct {
	when   string
	shared []sharing
}

func (c *cloningChooser) Choose(v PlayerView, choice choices.Choice) (chosen []int, now bool) {
	c.compare(v.g, fmt.Sprintf("choosing for %+v", choice.Purpose))
	return DefaultChooser{}.Choose(v, choice)
}

// compare compares the game with a clone of it, and with the game its journal keeps, if it keeps one.
// The game is cloned first, so that what cloning makes in it is walked too.
func (c *cloningChooser) compare(g *Game, when string) {
	clone := walkMemory(g.Clone(), map[string]bool{})
	game := walkMemory(g, c.fields)
	shared := game.sharedWith(clone, "clone")
	if j := g.driver.journal.kept; j != nil {
		shared = append(shared, game.sharedWith(walkMemory(&j.game, map[string]bool{}), "kept game")...)
	}
	c.compared = append(c.compared, comparison{when: when, shared: shared})
}

// memory is the memory a game reaches through its slices, maps and pointers, field by field: each block of it, in the order the walk reached them, with where.
// What it reaches through a field of sharedByClones is marked shared, as the game's copies may reach it too; it doesn't enter the fields of outsideTheGame.
type memory struct {
	blocks []block
	seen   map[seenBlock]bool
	fields map[string]bool // see [cloningChooser]
}

// seenBlock is a value walked through a pointer, which is walked once as shared and once as the game's own.
type seenBlock struct {
	seenPointer

	shared bool
}

// block is a block of memory: what a pointer points at, the backing array of a slice up to its capacity, or a map's header.
type block struct {
	start, end uintptr
	path       string // where the game reaches it
	field      string // the field, as "type.field", it is reached through last
	shared     bool   // whether it is reached through a field of sharedByClones
}

// walkMemory returns the memory the game reaches, noting the fields it walks in fields.
func walkMemory(g *Game, fields map[string]bool) *memory {
	m := &memory{seen: map[seenBlock]bool{}, fields: fields}
	m.walk(reflect.ValueOf(g).Elem(), "", "", false)
	return m
}

// walk walks v, a value of the game at the path, reached through the field, and through a field of sharedByClones if shared.
// A zero value holds no memory. A func is code: a closure of the game captures nothing that varies between resolutions (the effects of `continuous`).
func (m *memory) walk(v reflect.Value, path, field string, shared bool) {
	if v.IsZero() {
		return
	}
	switch v.Kind() { //nolint:exhaustive // the other kinds hold no memory of the game's
	case reflect.Pointer:
		m.add(v.UnsafePointer(), v.Type().Elem().Size(), path, field, shared)
		if at := (seenBlock{seenPointer{v.UnsafePointer(), v.Type()}, shared}); !m.seen[at] {
			m.seen[at] = true
			m.walk(v.Elem(), path, field, shared)
		}
	case reflect.Slice:
		m.add(v.UnsafePointer(), uintptr(v.Cap())*v.Type().Elem().Size(), path, field, shared)
		for i := range v.Len() {
			m.walk(v.Index(i), path+"["+strconv.Itoa(i)+"]", field, shared)
		}
	case reflect.Map:
		m.add(v.UnsafePointer(), 1, path, field, shared)
		for k, e := range v.Seq2() {
			m.walk(k, path+"[key]", field, shared)
			m.walk(e, path+"["+fmt.Sprint(k)+"]", field, shared)
		}
	case reflect.Array:
		for i := range v.Len() {
			m.walk(v.Index(i), path+"["+strconv.Itoa(i)+"]", field, shared)
		}
	case reflect.Interface:
		m.walk(v.Elem(), path, field, shared)
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Type().Field(i)
			key := v.Type().String() + "." + f.Name
			fv := v.Field(i)
			_, listed := sharedByClones[key]
			_, outside := outsideTheGame[key]
			switch {
			case outside:
				m.fields[key] = true
				continue
			case listed:
				m.fields[key] = true
			case !shared: // a field inside shared memory is shared too, whatever it holds
				switch fv.Kind() { //nolint:exhaustive // the kinds that hold memory
				case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface:
					m.fields[key] = m.fields[key] || !fv.IsZero() && (fv.Kind() != reflect.Slice || fv.Cap() > 0)
				}
			}
			m.walk(fv, path+"."+f.Name, key, shared || listed)
		}
	}
}

// add notes the block of the size at the address.
func (m *memory) add(at unsafe.Pointer, size uintptr, path, field string, shared bool) {
	if size > 0 {
		m.blocks = append(m.blocks, block{start: uintptr(at), end: uintptr(at) + size, path: path, field: field, shared: shared})
	}
}

// sharedWith returns where the other game, of the kind, reaches memory this one reaches too, unless both reach it as shared:
// the first block of each overlap, the blocks walked inside it left out.
func (m *memory) sharedWith(other *memory, kind string) []sharing {
	sorted := slices.SortedFunc(slices.Values(m.blocks), func(a, b block) int { return cmp.Compare(a.start, b.start) })
	ends := make([]uintptr, len(sorted)) // the furthest end of the blocks up to each
	var end uintptr
	for i, b := range sorted {
		end = max(end, b.end)
		ends[i] = end
	}
	var shared []sharing
	var in *block // the last block of the other game found shared
	for _, b := range other.blocks {
		if in != nil && inside(b.path, in.path) {
			continue
		}
		i, _ := slices.BinarySearchFunc(sorted, b.end, func(s block, end uintptr) int { return cmp.Compare(s.start, end) })
		for i--; i >= 0 && ends[i] > b.start; i-- {
			if s := sorted[i]; s.end > b.start && (!s.shared || !b.shared) {
				shared = append(shared, sharing{kind: kind, field: b.field, path: b.path, with: s.path})
				in = &b
				break
			}
		}
	}
	return shared
}

// inside reports whether the path is the outer one or a path in it.
func inside(path, outer string) bool {
	rest, ok := strings.CutPrefix(path, outer)
	return ok && (rest == "" || rest[0] == '.' || rest[0] == '[')
}

// sharing is memory a game and a copy of it both reach.
type sharing struct {
	kind  string // the copy's: a clone, or the game the journal keeps
	field string // the field the copy reaches it through, as "type.field"
	path  string // where the copy reaches it
	with  string // where the game does
}

func (s sharing) String() string {
	return fmt.Sprintf("the %s's %s shares memory with the game's %s", s.kind, s.field+" at "+s.path, s.with)
}
