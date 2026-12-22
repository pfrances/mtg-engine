package engine_test

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/model"
)

func mustNewGame(t *testing.T, n int) *engine.Game {
	t.Helper()

	return mustNewGameFrom(t, engine.Config{}, make([]engine.Deck, n))
}

// sharedCatalog is the catalog of package cards, which every test's games share.
var sharedCatalog = sync.OnceValues(func() (*engine.Catalog, error) { return engine.NewCatalog(cards.All()...) }) //nolint:gochecknoglobals // a read-only lookup table, built once

// mustCatalog returns the catalog of package cards, with the test's own cards.
func mustCatalog(tb testing.TB, own ...*model.OracleCard) *engine.Catalog {
	tb.Helper()

	build := sharedCatalog
	if len(own) > 0 {
		build = func() (*engine.Catalog, error) { return engine.NewCatalog(append(cards.All(), own...)...) }
	}
	catalog, err := build()
	if err != nil {
		tb.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	return catalog
}

// mustNewGameFrom starts the game as configured, between players with the decks, with the cards of package cards unless it has a catalog, without opening hands:
// see [engine.NewGameWithoutOpeningHands].
func mustNewGameFrom(t *testing.T, cfg engine.Config, decks []engine.Deck) *engine.Game {
	t.Helper()

	return mustStart(t, cfg, decks, engine.NewGameWithoutOpeningHands)
}

// newThreePlayerGame starts a game of three players in turn order 0, 1, 2, each with a library to draw from for the turns a test plays, whose players choose with the chooser, nil being DefaultChooser.
func newThreePlayerGame(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	decks := make([]engine.Deck, 3)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island"}
	}
	return mustNewGameFrom(t, engine.Config{Chooser: chooser}, decks)
}

// mustNewGameWithOpeningHands is [mustNewGameFrom] for a game whose players draw their opening hands and take mulligans (103.5).
func mustNewGameWithOpeningHands(t *testing.T, cfg engine.Config, decks []engine.Deck) *engine.Game {
	t.Helper()

	return mustStart(t, cfg, decks, engine.NewGame)
}

func mustStart(tb testing.TB, cfg engine.Config, decks []engine.Deck, start func(engine.Config, []engine.Deck) (*engine.Game, error)) *engine.Game {
	tb.Helper()

	if cfg.Checks.Report == nil {
		cfg.Checks = testChecks(tb, cfg)
	}
	g, err := startGame(tb, cfg, decks, start)
	if err != nil {
		tb.Fatalf("NewGame(%+v, %+v) returned unexpected error: %v", cfg, decks, err)
	}
	return g
}

// mustStartAt starts the game at the start as configured, with the cards of package cards unless it has a catalog, of no format unless it has one, and the test checks unless it has its own;
// nothing of the start is defaulted.
func mustStartAt(tb testing.TB, cfg engine.Config, s engine.Start) *engine.Game {
	tb.Helper()

	if cfg.Catalog == nil {
		cfg.Catalog = mustCatalog(tb)
	}
	if cfg.Format == 0 {
		cfg.Format = engine.FormatNoCommander
	}
	if cfg.Checks.Report == nil {
		cfg.Checks = testChecks(tb, cfg)
	}
	g, err := engine.NewGameAt(cfg, s)
	if err != nil {
		tb.Fatalf("NewGameAt(%+v, %+v) returned unexpected error: %v", cfg, s, err)
	}
	return g
}

// testChecks returns the checks of a test game as configured (#248): each act done again, unless the game keeps nothing to do it again from,
// the cards' data checked as their abilities create it, and every cache and fast path computed again at each read; see [testReport].
func testChecks(tb testing.TB, cfg engine.Config) engine.Checks {
	tb.Helper()

	return engine.Checks{Replay: !cfg.Unreplayable, Cards: true, RecomputeEvery: 1, Report: testReport(tb)}
}

// testReport returns a report of what a test game's checks tell that fails the test on the first of each kind ([engine.CheckKind]), as it is told, and counts the others,
// which it logs as the test ends: a stale cache read at each read would bury the other kinds under thousands of the same.
// It is safe for the clones a test plays in goroutines of their own.
func testReport(tb testing.TB) func(error) {
	tb.Helper()

	var told sync.Map // the count of each kind told, an *atomic.Int64
	tb.Cleanup(func() {
		told.Range(func(kind, n any) bool {
			if more := n.(*atomic.Int64).Load() - 1; more > 0 {
				tb.Logf("and %d more of what the checks told of kind %s", more, kind)
			}
			return true
		})
	})
	return func(err error) {
		n, _ := told.LoadOrStore(engine.CheckKind(err), new(atomic.Int64))
		if n.(*atomic.Int64).Add(1) == 1 {
			tb.Errorf("a check of the game: %v", err)
		}
	}
}

// startGame starts the game as configured, between players with the decks, with the function, with the cards of package cards unless it has a catalog.
// Most tests predate formats and play a Commander game in which the commanders, if any, are put in place by the test: a configuration of no format is that game.
func startGame(tb testing.TB, cfg engine.Config, decks []engine.Deck, start func(engine.Config, []engine.Deck) (*engine.Game, error)) (*engine.Game, error) {
	tb.Helper()

	if cfg.Catalog == nil {
		cfg.Catalog = mustCatalog(tb)
	}
	commandersByTest := cfg.Format == 0 && !slices.ContainsFunc(decks, func(d engine.Deck) bool { return len(d.Commanders) > 0 })
	switch {
	case commandersByTest:
		cfg.Format = engine.FormatNoCommander
	case cfg.Format == 0:
		cfg.Format = engine.FormatCommander
	}
	g, err := start(cfg, decks)
	if err == nil && commandersByTest {
		engine.SetFormat(g, engine.FormatCommander)
	}
	return g, err
}

// formatConfig returns the configuration of a game of the format, and the decks of its n players: each has Atraxa as their commander in a format with commanders, and no library.
func formatConfig(format engine.Format, n int) (engine.Config, []engine.Deck) {
	decks := make([]engine.Deck, n)
	if format != engine.FormatNoCommander {
		for p := range decks {
			decks[p].Commanders = []string{atraxa}
		}
	}
	return engine.Config{Format: format}, decks
}

// openingLibrary is the size of the libraries of the games of the tests of opening hands, large enough to draw several hands.
const openingLibrary = 40

// distinctCards returns the names of as many different cards as the libraries of those tests hold, so that a card can be told from the others by its name.
func distinctCards() []string {
	var names []string
	for _, c := range cards.All() {
		if front := c.Front(); !front.Supertypes.Has(engine.SupertypeLegendary) && len(names) < openingLibrary {
			names = append(names, front.Name)
		}
	}
	return names
}

// commanderDecks returns the decks of a game with one player per commander, each with no library.
func commanderDecks(commanders ...string) []engine.Deck {
	decks := make([]engine.Deck, 0, len(commanders))
	for _, name := range commanders {
		decks = append(decks, engine.Deck{Commanders: []string{name}})
	}
	return decks
}

// mustNewAtraxaGameInTurn1 starts a Commander game of two players, whose commanders are both Atraxa, each with a library to draw from, at player 0's precombat main phase.
func mustNewAtraxaGameInTurn1(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	decks := commanderDecks(atraxa, atraxa)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, engine.Config{Chooser: chooser}, decks)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	return g
}

// picker chooses the options its function returns, by index, unless it returns nil, and everything else as DefaultChooser does.
type picker struct {
	engine.DefaultChooser

	pick func(g *engine.Game, c engine.Choice) []int
}

func (p picker) Choose(g *engine.Game, c engine.Choice) (chosen []int, now bool) {
	if chosen = p.pick(g, c); chosen != nil {
		return chosen, true
	}
	return p.DefaultChooser.Choose(g, c)
}

// indexes returns the indexes of the objects among the options of the choice, and -1 for one that isn't one.
func indexes(c engine.Choice, objects ...engine.ObjectID) []int {
	chosen := []int{}
	for _, id := range objects {
		chosen = append(chosen, slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Object == id }))
	}
	return chosen
}

// oneEach returns the targets, one for each instance of the word "target".
func oneEach(targets ...engine.Target) [][]engine.Target {
	each := make([][]engine.Target, len(targets))
	for i, t := range targets {
		each[i] = []engine.Target{t}
	}
	return each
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

	return newStockedGameWith(t, nil)
}

// newStockedGameWith is [newStockedGame] for a game whose players choose with the chooser; nil is DefaultChooser.
func newStockedGameWith(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	islands := []string{"Island", "Island", "Island", "Island", "Island"}
	cfg := engine.Config{Chooser: chooser}
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = islands
	}
	return mustNewGameFrom(t, cfg, decks)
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

	return mustNewGameInMainPhaseWith(t, nil)
}

// mustNewGameInMainPhaseWith is [mustNewGameInMainPhase] for a game whose players choose with the chooser.
func mustNewGameInMainPhaseWith(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	g := newStockedGameWith(t, chooser)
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
	id, err := g.PlayLand(p, inHand(t, g, p, "Island"))
	if err != nil {
		t.Fatalf("PlayLand(%d, Island) returned unexpected error: %v", p, err)
	}
	return id
}

// mustCastWithFloatingMana puts the card in the player's hand and the mana in their pool, then has them cast it.
func mustCastWithFloatingMana(t *testing.T, g *engine.Game, p engine.PlayerID, name string, mana ...engine.Color) {
	t.Helper()

	mustCastWith(t, g, p, name, engine.CastChoices{}, mana...)
}

// mustCastWith puts the card in the player's hand and the mana in their pool, then has them cast it with the choices, and returns the spell it becomes.
func mustCastWith(tb testing.TB, g *engine.Game, p engine.PlayerID, name string, choices engine.CastChoices, mana ...engine.Color) engine.ObjectID {
	tb.Helper()

	id := engine.PutInHand(g, p, name)[0]
	for _, c := range mana {
		engine.AddMana(g, p, c)
	}
	if err := g.CastSpell(p, id, choices); err != nil {
		tb.Fatalf("CastSpell(%d, %s, %+v) returned unexpected error: %v", p, name, choices, err)
	}
	stack := g.Stack()
	return stack[len(stack)-1]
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

// controls reports whether player p controls the permanent.
func controls(g *engine.Game, p engine.PlayerID, id engine.ObjectID) bool {
	return slices.Contains(g.Permanents(p), id)
}

// names returns the names of the objects.
func names(g *engine.Game, ids []engine.ObjectID) []string {
	var names []string
	for _, id := range ids {
		names = append(names, g.Name(id))
	}
	return names
}

// inHand returns an object with the name in the player's hand.
func inHand(t *testing.T, g *engine.Game, p engine.PlayerID, name string) engine.ObjectID {
	t.Helper()

	for _, id := range g.Hand(p) {
		if g.Name(id) == name {
			return id
		}
	}
	t.Fatalf("Hand(%d) = %q, want a %s", p, names(g, g.Hand(p)), name)
	return 0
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
	return names(g, g.Permanents(p))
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

	decks := commanderDecks(atraxa, atraxa, atraxa, atraxa)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, engine.Config{}, decks)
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

// fillHand puts cards into the hand of the player until it holds n.
func fillHand(g *engine.Game, p engine.PlayerID, n int) {
	basics := []string{"Plains", "Island", "Swamp", "Mountain", "Forest"}
	for i := 0; len(g.Hand(p)) < n; i++ {
		engine.PutInHand(g, p, basics[i%len(basics)])
	}
}

// objectOptions returns the options that offer the objects, as the engine offers them to a choice of objects.
func objectOptions(ids []engine.ObjectID) []engine.Option {
	options := make([]engine.Option, len(ids))
	for i, id := range ids {
		options[i] = engine.Option{Kind: engine.OptionKindObject, Object: id}
	}
	return options
}

const (
	teferi = "Teferi, Time Raveler"
	vraska = "Vraska, Betrayal's Sting"
	jace   = "Jace Beleren"
)

// Loyalty abilities of Vraska, Betrayal's Sting by index, in the order they are printed.
const (
	vraskaZero      = 0
	vraskaMinusTwo  = 1
	vraskaMinusNine = 2
)

// jaceBeleren is Jace Beleren, which a test puts in the catalog: a planeswalker whose loyalty abilities put counters on it and remove them.
//
// +2: Each player draws a card.
// −1: Target player draws a card.
// −10: Target player mills twenty cards.
func jaceBeleren() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: jace, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlue: 2}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker),
		Subtypes: model.ListOf("Jace"), Loyalty: 3,
		Abilities: []model.Ability{
			model.LoyaltyAbility(2, model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.Players()...) })),
			model.LoyaltyAbility(-1, model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.Draw(1, players...) })),
			model.LoyaltyAbility(-10, model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.Mill(20, players...) })),
		},
	})
}

// Loyalty abilities of Jace Beleren by index, and the loyalty printed on Jace Beleren and on Vraska, Betrayal's Sting.
const (
	jacePlusTwo   = 0
	jaceMinusOne  = 1
	jaceMinusTen  = 2
	jaceLoyalty   = 3
	vraskaLoyalty = 6
)

// newPlayerGame starts the turn of the player, in their precombat main phase, in a four-player game whose players choose with the chooser (nil is DefaultChooser) and whose
// catalog holds the cards of package cards and the test's own: the player a test makes act is not always player 0.
func newPlayerGame(t *testing.T, player engine.PlayerID, chooser engine.Chooser, own ...*model.OracleCard) *engine.Game {
	t.Helper()

	cfg := engine.Config{Chooser: chooser, Catalog: mustCatalog(t, own...)}
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, int(player)+1, engine.StepPrecombatMain)
	if got := g.ActivePlayer(); got != player {
		t.Fatalf("ActivePlayer() = %d, want %d", got, player)
	}
	return g
}

// resolveStack has every player pass priority until the stack is empty.
func resolveStack(t *testing.T, g *engine.Game) {
	t.Helper()

	for range 10 {
		if len(g.Stack()) == 0 {
			return
		}
		passAll(g)
	}
	t.Fatalf("Stack() = %v, want it resolved", g.Stack())
}

// castWalker has player p cast the planeswalker from their hand with the mana and lets it resolve, and returns it.
func castWalker(t *testing.T, g *engine.Game, p engine.PlayerID, name string, mana ...engine.Color) engine.ObjectID {
	t.Helper()

	mustCastWith(t, g, p, name, engine.CastChoices{}, mana...)
	resolveStack(t, g)
	for _, id := range g.Permanents(p) {
		if g.Name(id) == name {
			return id
		}
	}
	t.Fatalf("Permanents(%d) = %q, want %s", p, permanentNames(g, p), name)
	return 0
}

// castTeferi has player p cast Teferi, Time Raveler with {1}{W}{U} and lets it resolve, and returns the planeswalker.
func castTeferi(t *testing.T, g *engine.Game, p engine.PlayerID) engine.ObjectID {
	t.Helper()

	return castWalker(t, g, p, teferi, engine.ColorColorless, engine.ColorWhite, engine.ColorBlue)
}

// putWalker puts the planeswalker under player p's control with the loyalty counters it would have entered with, as a test sets up a game in a given state.
func putWalker(g *engine.Game, p engine.PlayerID, name string, loyalty int) engine.ObjectID {
	id := engine.PutOntoBattlefield(g, p, name)
	engine.PutCounters(g, id, engine.CounterKindLoyalty, loyalty)
	return id
}

// offered returns the activations of the permanent that the actions of player p list, by the index of the ability.
func offered(g *engine.Game, p engine.PlayerID, id engine.ObjectID) map[int]engine.Action {
	actions := map[int]engine.Action{}
	for _, a := range g.Actions(p) {
		if a.Kind == engine.ActionKindActivate && a.Object == id {
			actions[a.Ability] = a
		}
	}
	return actions
}
