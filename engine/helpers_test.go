package engine_test

import (
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/internal/testcards"
	"mtg-engine/model"
)

func mustNewGame(t *testing.T, n int) *engine.Game {
	t.Helper()

	return mustNewGameFrom(t, engine.Config{}, make([]engine.Deck, n))
}

// sharedCatalog returns the catalog of a set of cards, built once, which every game of the tests that use the set shares or extends.
func sharedCatalog(set func() []*model.OracleCard) func() (*engine.Catalog, error) {
	return sync.OnceValues(func() (*engine.Catalog, error) { return engine.NewCatalog(set()...) })
}

var (
	fixtureCatalog = sharedCatalog(testcards.All) //nolint:gochecknoglobals // a read-only lookup table, built once
	cardsCatalog   = sharedCatalog(cards.All)     //nolint:gochecknoglobals // a read-only lookup table, built once
)

// mustCatalog returns the catalog of the fixtures, package testcards, with the test's own cards; a test the cards allowlist names has those of package cards instead.
// Every test shares their cards, so a test that writes into a card's face builds its own catalog.
func mustCatalog(tb testing.TB, own ...*model.OracleCard) *engine.Catalog {
	tb.Helper()

	base := fixtureCatalog
	test, _, _ := strings.Cut(tb.Name(), "/")
	if _, listed := slices.BinarySearch(mustReadCardsAllowlist(tb), test); listed {
		base = cardsCatalog
	}
	catalog, err := base()
	if err == nil && len(own) > 0 {
		catalog, err = engine.ExtendCatalog(catalog, own...)
	}
	if err != nil {
		tb.Fatalf("building the catalog of the test returned unexpected error: %v", err)
	}
	return catalog
}

// cardsAllowlist reads the names of the tests that play with the cards of package cards, sorted: those written before the fixtures (#179).
var cardsAllowlist = sync.OnceValues(func() ([]string, error) { //nolint:gochecknoglobals // a read-only list, read once
	names, err := os.ReadFile("testdata/cards-allowlist.txt")
	return strings.Fields(string(names)), err
})

func mustReadCardsAllowlist(tb testing.TB) []string {
	tb.Helper()

	names, err := cardsAllowlist()
	if err != nil {
		tb.Fatalf("reading the cards allowlist: %v", err)
	}
	return names
}

// mustNewGameFrom starts the game as configured, between players with the decks, with the cards of [mustCatalog] unless it has a catalog, without opening hands:
// see [engine.NewGameWithoutOpeningHands].
func mustNewGameFrom(t *testing.T, cfg engine.Config, decks []engine.Deck) *engine.Game {
	t.Helper()

	return mustStart(t, cfg, decks, engine.NewGameWithoutOpeningHands)
}

// newThreePlayerGame starts a game of three players in turn order 0, 1, 2, each with a library to draw from for the turns a test plays, whose players choose with the chooser, nil being DefaultChooser,
// with the cards of [mustCatalog] and the test's own.
func newThreePlayerGame(t *testing.T, chooser engine.Chooser, own ...*model.OracleCard) *engine.Game {
	t.Helper()

	decks := make([]engine.Deck, 3)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island"}
	}
	return mustNewGameFrom(t, engine.Config{Chooser: chooser, Catalog: mustCatalog(t, own...)}, decks)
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

// mustStartAt starts the game at the start as configured, with the cards of [mustCatalog] unless it has a catalog, of no format unless it has one, and the test checks unless it has its own;
// nothing of the start is defaulted.
func mustStartAt(tb testing.TB, cfg engine.Config, s engine.Start) *engine.Game {
	tb.Helper()

	if cfg.Catalog == nil {
		cfg.Catalog = mustCatalog(tb)
	}
	if cfg.Format == 0 {
		cfg.Format = model.FormatNoCommander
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

// startGame starts the game as configured, between players with the decks, with the function, with the cards of [mustCatalog] unless it has a catalog.
// Most tests predate formats and play a Commander game in which the commanders, if any, are put in place by the test: a configuration of no format is that game.
func startGame(tb testing.TB, cfg engine.Config, decks []engine.Deck, start func(engine.Config, []engine.Deck) (*engine.Game, error)) (*engine.Game, error) {
	tb.Helper()

	if cfg.Catalog == nil {
		cfg.Catalog = mustCatalog(tb)
	}
	commandersByTest := cfg.Format == 0 && !slices.ContainsFunc(decks, func(d engine.Deck) bool { return len(d.Commanders) > 0 })
	switch {
	case commandersByTest:
		cfg.Format = model.FormatNoCommander
	case cfg.Format == 0:
		cfg.Format = model.FormatCommander
	}
	g, err := start(cfg, decks)
	if err == nil && commandersByTest {
		engine.SetFormat(g, model.FormatCommander)
	}
	return g, err
}

// formatConfig returns the configuration of a game of the format, and the decks of its n players: each has Atraxa as their commander in a format with commanders, and no library.
func formatConfig(format model.Format, n int) (engine.Config, []engine.Deck) {
	decks := make([]engine.Deck, n)
	if format != model.FormatNoCommander {
		for p := range decks {
			decks[p].Commanders = []string{atraxa}
		}
	}
	return engine.Config{Format: format}, decks
}

// openingLibrary is the size of the libraries of the games of the tests of opening hands, large enough to draw several hands.
const openingLibrary = 40

// distinctCards returns the names of as many different cards as the libraries of those tests hold, so that a card can be told from the others by its name.
// They are written out, so that a card added to package cards changes none of those libraries.
func distinctCards() []string {
	return []string{
		"Hit the Mother Lode", "The Elder Dragon War", "Tangleweave Armor", "Ram Through", "Challenger Troll", "Ezuri's Predation", "Arachnogenesis", "Archfiend of Despair",
		"Plan for All Outcomes", "Minion of the Mighty", "Goldlust Triad", "Villainous Hideout", "Glorious Purpose", "Angelic Sleuth", "Anger", "Fateful Absence",
		"Search the Premises", "Wojek Investigator", "Merchant of Truth", "Astral Cornucopia", "Command Chair", "Lotus Cobra", "Qo'noS Quartermaster", "Ambulatory Reactor",
		"Path of Ancestry", "Aggravated Assault", "Combat Celebrant", "Ferocious Colonist", "Glory to the Empire!", "Galvanizing Tenor", "Own the Day", "Eon Hub",
		"Timeline Culler", "Nova Hellkite", "Lashwhip Predator", "Knight Luminary", "Gigastorm Titan", "Magnificent End", "Krosan Drover", "Walking Ballista",
	}
}

// packageCards returns the cards of package cards, for a test about all of them: a test of a rule plays with fixtures.
func packageCards() []*model.OracleCard {
	return cards.All()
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
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g
}

// picker chooses the options its function returns, by index, unless it returns nil, and everything else as DefaultChooser does.
type picker struct {
	engine.DefaultChooser

	pick func(v engine.PlayerView, c choices.Choice) []int
}

func (p picker) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, ok bool) {
	if chosen = p.pick(v, c); chosen != nil {
		return chosen, true
	}
	return p.DefaultChooser.Choose(v, c)
}

// indexes returns the indexes of the objects among the options of the choice, and -1 for one that isn't one.
func indexes(c choices.Choice, objects ...model.ObjectID) []int {
	chosen := []int{}
	for _, id := range objects {
		chosen = append(chosen, slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Object == id }))
	}
	return chosen
}

// oneEach returns the targets, one for each instance of the word "target".
func oneEach(targets ...model.Target) [][]model.Target {
	each := make([][]model.Target, len(targets))
	for i, t := range targets {
		each[i] = []model.Target{t}
	}
	return each
}

// mustLoseAsTheyPass puts player p, who has priority, at 0 life and has them pass, so that they lose before the next player receives priority (704.3, 704.5a).
// Where [mustLose] only performs the state-based actions, the game goes on from there.
func mustLoseAsTheyPass(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	engine.SetLife(g, p, 0)
	mustPass(t, g, p)
	if !g.HasLost(p) {
		t.Fatalf("HasLost(%d) at 0 life = false, want true", p)
	}
}

// passAll has every player pass priority once, in turn order.
func passAll(tb testing.TB, g *engine.Game) {
	tb.Helper()

	for range g.PlayerCount() {
		mustPass(tb, g, waitedOn(g))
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

	return newStockedGameFrom(t, engine.Config{Chooser: chooser})
}

// newStockedGameFrom is [newStockedGame] for a game of the config.
func newStockedGameFrom(t *testing.T, cfg engine.Config) *engine.Game {
	t.Helper()

	islands := []string{"Island", "Island", "Island", "Island", "Island"}
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = islands
	}
	return mustNewGameFrom(t, cfg, decks)
}

// passRound has every player still in the game pass priority once, which ends the current step.
func passRound(tb testing.TB, g *engine.Game) {
	tb.Helper()

	for p := range model.PlayerID(g.PlayerCount()) {
		if !g.HasLost(p) {
			mustPass(tb, g, waitedOn(g))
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
	passAll(t, g) // upkeep
	passAll(t, g) // draw
	if got := g.Step(); got != model.StepPrecombatMain {
		t.Fatalf("Step() = %v, want %v", got, model.StepPrecombatMain)
	}
	return g
}

// mustPlayIsland has the active player play an Island from their hand.
func mustPlayIsland(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	p := g.ActivePlayer()
	id, err := g.PlayLand(p, inHand(t, g, p, "Island"))
	if err != nil {
		t.Fatalf("PlayLand(%d, Island) returned unexpected error: %v", p, err)
	}
	return id
}

// mustCastWithManaInPool puts the card in the player's hand and the mana in their pool, then has them cast it.
func mustCastWithManaInPool(t *testing.T, g *engine.Game, p model.PlayerID, name string, mana ...model.Color) {
	t.Helper()

	mustCastWith(t, g, p, name, engine.CastChoices{}, mana...)
}

// mustCastWith puts the card in the player's hand and the mana in their pool, then has them cast it with the choices, and returns the spell it becomes.
func mustCastWith(tb testing.TB, g *engine.Game, p model.PlayerID, name string, choices engine.CastChoices, mana ...model.Color) model.ObjectID {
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

// mustPassUntil plays on until the step of the turn begins: every player passes priority, and declares no attackers or blockers when the game waits on them,
// but the creatures that must attack (508.1d), each with the first attack it may make.
func mustPassUntil(t *testing.T, g *engine.Game, turn int, s model.Step) {
	t.Helper()

	for g.Turn() < turn || g.Step() != s {
		if g.Turn() > turn {
			t.Fatalf("Turn() = %d, want %d to reach %v", g.Turn(), turn, s)
		}
		if p, ok := engine.DeclaringPlayer(g); ok && g.Step() == model.StepDeclareAttackers {
			attacks := requiredAttacks(g, p)
			if err := g.DeclareAttackers(p, attacks); err != nil {
				t.Fatalf("DeclareAttackers(%d, %+v) returned unexpected error: %v", p, attacks, err)
			}
			continue
		}
		if p, ok := engine.DeclaringPlayer(g); ok {
			if err := g.DeclareBlockers(p, nil); err != nil {
				t.Fatalf("DeclareBlockers(%d, nil) returned unexpected error: %v", p, err)
			}
			continue
		}
		mustPass(t, g, waitedOn(g))
	}
}

// requiredAttacks returns the first attack player p may make with each of their creatures that must attack (508.1d), none with the others.
func requiredAttacks(g *engine.Game, p model.PlayerID) []model.Attack {
	var attacks []model.Attack
	options := g.AttackOptions(p)
	for _, id := range g.Permanents(p) {
		if i := slices.IndexFunc(options, func(a model.Attack) bool { return a.Attacker == id }); i >= 0 && g.MustAttack(id) {
			attacks = append(attacks, options[i])
		}
	}
	return attacks
}

// controls reports whether player p controls the permanent.
func controls(g *engine.Game, p model.PlayerID, id model.ObjectID) bool {
	return slices.Contains(g.Permanents(p), id)
}

// names returns the names of the objects as the game, or what a player sees of it, reads them.
func names(g interface {
	Name(id model.ObjectID) string
}, ids []model.ObjectID) []string {
	var names []string
	for _, id := range ids {
		names = append(names, g.Name(id))
	}
	return names
}

// inHand returns an object with the name in the player's hand.
func inHand(t *testing.T, g *engine.Game, p model.PlayerID, name string) model.ObjectID {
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

	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	if got := g.Step(); got != model.StepDeclareAttackers {
		t.Fatalf("Step() = %v, want %v", got, model.StepDeclareAttackers)
	}
}

// mustDeclareAttackers has the active player declare the attacks.
func mustDeclareAttackers(t *testing.T, g *engine.Game, attacks ...model.Attack) {
	t.Helper()

	if err := g.DeclareAttackers(g.ActivePlayer(), attacks); err != nil {
		t.Fatalf("DeclareAttackers(%d, %+v) returned unexpected error: %v", g.ActivePlayer(), attacks, err)
	}
}

// mustDeclareBlockers has the defending player declare the blocks.
func mustDeclareBlockers(t *testing.T, g *engine.Game, p model.PlayerID, blocks ...model.Block) {
	t.Helper()

	if err := g.DeclareBlockers(p, blocks); err != nil {
		t.Fatalf("DeclareBlockers(%d, %+v) returned unexpected error: %v", p, blocks, err)
	}
}

// permanentNames returns the names of the permanents the player controls.
func permanentNames(g *engine.Game, p model.PlayerID) []string {
	return names(g, g.Permanents(p))
}

// atraxa is player 0's commander in the games mustNewCommanderGameInMainPhase starts.
const atraxa = "Atraxa, Praetors' Voice"

// atraxaCost returns the mana that pays Atraxa's mana cost, {G}{W}{U}{B}.
func atraxaCost() []model.Color {
	return []model.Color{model.ColorGreen, model.ColorWhite, model.ColorBlue, model.ColorBlack}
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
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g
}

// mustTapForMana has the player tap the permanent for mana.
func mustTapForMana(t *testing.T, g *engine.Game, p model.PlayerID, id model.ObjectID) {
	t.Helper()

	if err := g.TapForMana(p, id, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(%d, %d) returned unexpected error: %v", p, id, err)
	}
}

// allColors lists every type of mana (106.1b).
func allColors() []model.Color {
	return []model.Color{model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen, model.ColorColorless}
}

// fillHand puts cards into the hand of the player until it holds n.
func fillHand(g *engine.Game, p model.PlayerID, n int) {
	basics := []string{"Plains", "Island", "Swamp", "Mountain", "Forest"}
	for i := 0; len(g.Hand(p)) < n; i++ {
		engine.PutInHand(g, p, basics[i%len(basics)])
	}
}

// objectOptions returns the options that offer the objects, as the engine offers them to a choice of objects.
func objectOptions(ids []model.ObjectID) []choices.Option {
	options := make([]choices.Option, len(ids))
	for i, id := range ids {
		options[i] = choices.Option{Kind: choices.OptionKindObject, Object: id}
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
// catalog holds the cards of [mustCatalog] and the test's own: the player a test makes act is not always player 0.
func newPlayerGame(t *testing.T, player model.PlayerID, chooser engine.Chooser, own ...*model.OracleCard) *engine.Game {
	t.Helper()

	cfg := engine.Config{Chooser: chooser, Catalog: mustCatalog(t, own...)}
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, int(player)+1, model.StepPrecombatMain)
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
		passAll(t, g)
	}
	t.Fatalf("Stack() = %v, want it resolved", g.Stack())
}

// castWalker has player p cast the planeswalker from their hand with the mana and lets it resolve, and returns it.
func castWalker(t *testing.T, g *engine.Game, p model.PlayerID, name string, mana ...model.Color) model.ObjectID {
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
func castTeferi(t *testing.T, g *engine.Game, p model.PlayerID) model.ObjectID {
	t.Helper()

	return castWalker(t, g, p, teferi, model.ColorColorless, model.ColorWhite, model.ColorBlue)
}

// putWalker puts the planeswalker under player p's control with the loyalty counters it would have entered with, as a test sets up a game in a given state.
func putWalker(g *engine.Game, p model.PlayerID, name string, loyalty int) model.ObjectID {
	id := engine.PutOntoBattlefield(g, p, name)
	engine.PutCounters(g, id, model.CounterKindLoyalty, loyalty)
	return id
}

// offered returns the activations of the permanent that the actions of player p list, by the index of the ability.
func offered(g *engine.Game, p model.PlayerID, id model.ObjectID) map[int]engine.Action {
	actions := map[int]engine.Action{}
	for _, a := range g.Actions(p) {
		if a.Kind == engine.ActionKindActivate && a.Object == id {
			actions[engine.AbilityIndex(g, id, a.Ability)] = a
		}
	}
	return actions
}

// mustConcede has the player concede.
func mustConcede(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	if err := g.Concede(p); err != nil {
		t.Fatalf("Concede(%d) returned unexpected error: %v", p, err)
	}
}

// attackedByBears has player 0 attack players 1 and 2 with a Grizzly Bears each, which have Grizzly Bears to block with, and moves to the declare blockers step.
func attackedByBears(t *testing.T) *engine.Game {
	t.Helper()

	g := mustNewGameInMainPhase(t)
	first := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	second := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustPassUntil(t, g, 5, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: first, Defender: 1}, model.Attack{Attacker: second, Defender: 2})
	passAll(t, g)
	return g
}

// mustOpenDoor has player 0 sacrifice Door to Nothingness, with player target losing the game as the ability resolves.
func mustOpenDoor(t *testing.T, g *engine.Game, target model.PlayerID) {
	t.Helper()

	door := engine.PutOntoBattlefield(g, 0, "Door to Nothingness")
	for _, c := range allColors()[:5] {
		engine.AddMana(g, 0, c)
		engine.AddMana(g, 0, c)
	}
	if err := g.ActivateAbility(0, door, 1, engine.CastChoices{Targets: oneEach(model.TargetPlayer(target))}); err != nil {
		t.Fatalf("ActivateAbility(0, Door to Nothingness) returned unexpected error: %v", err)
	}
	passRound(t, g)
}

// proliferatingEverything chooses every permanent and player a proliferate offers (701.34a).
func proliferatingEverything() engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionProliferate {
			return nil
		}
		all := make([]int, len(c.Options))
		for i := range all {
			all[i] = i
		}
		return all
	}}
}

// mustCastFree has player 0 cast a new card of the definition, which costs nothing, and resolves it.
func mustCastFree(t *testing.T, g *engine.Game, card *model.OracleCard) {
	t.Helper()

	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, card), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// copyIt is a spell "Copy target spell", which calls after with the copy.
func copyIt(after func(ctx model.Ctx, made model.ObjectID)) *model.OracleCard {
	return instant("Copy It", model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, spells []model.ObjectID) {
		after(ctx, ctx.CopySpell(spells[0]))
	}))
}

// mustPass has player p, who has priority, pass it (117.3d).
func mustPass(tb testing.TB, g *engine.Game, p model.PlayerID) {
	tb.Helper()

	if err := g.PassPriority(p); err != nil {
		tb.Fatalf("PassPriority(%d) on turn %d, %v returned unexpected error: %v", p, g.Turn(), g.Step(), err)
	}
}

// waitedOn returns the player the game waits on, 0 once it is over.
func waitedOn(g *engine.Game) model.PlayerID {
	q, _ := g.Question()
	return q.Player
}

// mustChoose makes the choice the game waits for, as the player it waits on.
func mustChoose(t *testing.T, g *engine.Game, chosen ...int) {
	t.Helper()

	if err := g.Choose(waitedOn(g), chosen); err != nil {
		t.Fatalf("Choose(%d, %v) returned unexpected error: %v", waitedOn(g), chosen, err)
	}
}
