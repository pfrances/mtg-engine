package sim_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/legality"
	"mtg-engine/model"
)

// deckStream is the stream of the source of randomness a seed's decks are drawn from: any fixed one will do but the agent's, whose choices the decks would then follow.
const deckStream = 233

// deckPool is the cards the daily simulation draws decks from (#233): those the engine plays whole, and those it plays in part that the list the pool is given names, drawnPartlyWired for the simulation.
// It holds what simulatedDecks do without, nonbasic lands, cards cast in several ways and the cards of simulationExcluded, as the decks drawn are there to have every card meet the others.
type deckPool struct {
	commanders []poolCard // the cards that can lead a deck of the pool, sorted by name
	cards      []poolCard // every card but the basic lands, those of commanders included, sorted by name
	leftOut    []string   // the cards the engine plays only in part that the list doesn't name, sorted by name
}

// poolCard is a card of the pool, and the colors the commander of a deck that holds it has in its color identity.
type poolCard struct {
	name   string
	colors model.Colors
}

// fits reports whether the deck of the commander may hold the card: another card than the commander (903.5b), with no color the commander's color identity lacks (903.5c, 903.5d).
func (c poolCard) fits(commander poolCard) bool {
	return c.name != commander.name && c.colors&^commander.colors == 0
}

// newDeckPool returns the pool of the cards, the same whatever their order, with those of the partly wired ones that partlyWired names.
// A card leads a deck if it can be a player's only commander (903.3) and has a color in its color identity: a deck without one can't hold the basic lands the decks are filled with (903.5d),
// and too few cards fit it. Silver Surfer, Galactus's Herald is thus only in other commanders' decks.
func newDeckPool(all []*model.OracleCard, partlyWired []string) deckPool {
	var pool deckPool
	for _, card := range all {
		front := card.Front()
		if front.Supertypes.Has(model.SupertypeBasic) {
			continue
		}
		if len(card.Missing()) > 0 && !slices.Contains(partlyWired, front.Name) {
			pool.leftOut = append(pool.leftOut, front.Name)
			continue
		}
		c := poolCard{name: front.Name, colors: deckColors(card)}
		pool.cards = append(pool.cards, c)
		if front.CommanderRuleBroken(false, false) == "" && c.colors != 0 {
			pool.commanders = append(pool.commanders, c)
		}
	}
	byName := func(a, b poolCard) int { return strings.Compare(a.name, b.name) }
	slices.SortFunc(pool.commanders, byName)
	slices.SortFunc(pool.cards, byName)
	slices.Sort(pool.leftOut)
	return pool
}

var (
	reminderText = regexp.MustCompile(`\([^)]*\)`)
	textSymbol   = regexp.MustCompile(`\{[^}]*\}`)
)

// deckColors returns the colors the commander of a deck that holds the card has in its color identity: those of the card's own color identity (903.4),
// of which it reads the mana symbols of the rules text, reminder text left out (903.4c), and the back face and alternative characteristics (903.4d, 903.4e);
// and those of the mana its basic land types let it produce (903.5d), which Breeding Pool has in reminder text alone.
// TODO(#18): the color identity of the model has the mana cost and color indicator alone, and [legality.Check] with it.
func deckColors(card *model.OracleCard) model.Colors {
	faces := []model.CopiableValues{card.Front()}
	for _, form := range card.Forms() {
		faces = append(faces, form.Values)
	}
	var colors model.Colors
	for _, face := range faces {
		colors |= face.ColorIdentity()
		symbols := strings.Join(textSymbol.FindAllString(reminderText.ReplaceAllString(face.Oracle, ""), -1), "")
		for color := model.ColorWhite; color <= model.ColorGreen; color++ {
			if strings.Contains(symbols, color.String()) || face.Types.Has(model.CardTypeLand) && face.Subtypes.Has(basicLands[color]) {
				colors |= model.NewColors(color)
			}
		}
	}
	return colors
}

// simulationFixedEvery has one seed in that many of the daily simulation play simulatedDecks, and the others decks drawn from the catalog.
const simulationFixedEvery = 4

// seededGame is the game TestSimulatedGames plays for a seed.
type seededGame struct {
	seed  uint64
	decks [commanderPlayers]simulatedDeck
}

// games returns the games of the n seeds from the first, in order. The game of a seed is the same whatever the first is, so that it is played again alone by its seed.
func (pool deckPool) games(first, n uint64) []seededGame {
	var games []seededGame
	for seed := first; seed < first+n; seed++ {
		games = append(games, seededGame{seed: seed, decks: pool.seedDecks(seed)})
	}
	return games
}

// play plays the game, alone and with clones (see playSimulatedGame), and logs its decks first.
func (g seededGame) play(tb testing.TB) simulatedGame {
	tb.Helper()

	for p, deck := range g.decks {
		tb.Logf("player %d plays %s", p, deck)
	}
	return playSimulatedGame(tb, g.seed, gameDecks(g.decks), simulationCheckEvery)
}

// seedDecks returns the decks of the game of the seed, which the seed alone tells, so that its game is played again without saying what decks it has:
// simulatedDecks every simulationFixedEvery seeds, and decks drawn from the pool otherwise.
func (pool deckPool) seedDecks(seed uint64) [commanderPlayers]simulatedDeck {
	if seed%simulationFixedEvery == 0 {
		return simulatedDecks
	}
	return pool.draw(seed)
}

// draw returns the decks of the seed, the same each time for the same cards: each with a commander no other has, and the cards that fit it, lands and cards with several forms included,
// as many as maxSpells allows drawn at random, or all of them if they are fewer. Basic lands of the commander's colors fill the library, as in simulatedDecks.
// A card added to the catalog, or one the engine comes to play whole, changes the decks of a seed: the commit a game was played at is the one to draw its decks again at.
func (pool deckPool) draw(seed uint64) (decks [commanderPlayers]simulatedDeck) {
	rng := rand.New(rand.NewPCG(seed, deckStream))
	for p, i := range rng.Perm(len(pool.commanders))[:commanderPlayers] {
		decks[p] = pool.drawDeck(rng, pool.commanders[i])
	}
	return decks
}

// drawDeck returns a deck of the commander, drawn by rng.
func (pool deckPool) drawDeck(rng *rand.Rand, commander poolCard) simulatedDeck {
	deck := simulatedDeck{commander: commander.name}
	for color := model.ColorWhite; color <= model.ColorGreen; color++ {
		if commander.colors.Has(color) {
			deck.colors = append(deck.colors, color)
		}
	}
	deck.spells = pool.fitting(commander)
	rng.Shuffle(len(deck.spells), func(i, j int) { deck.spells[i], deck.spells[j] = deck.spells[j], deck.spells[i] })
	deck.spells = deck.spells[:min(len(deck.spells), maxSpells)]
	slices.Sort(deck.spells)
	return deck
}

// fitting returns the cards of the pool the commander's deck may hold, sorted by name.
func (pool deckPool) fitting(commander poolCard) []string {
	var names []string
	for _, c := range pool.cards {
		if c.fits(commander) {
			names = append(names, c.name)
		}
	}
	return names
}

// TestRule903_4_DeckColorsAreThoseOfEveryPartOfTheCard checks the colors a commander needs for its deck to hold a card: the card's color identity (903.4), reminder text left out (903.4c),
// the back face (903.4d) and the alternative characteristics (903.4e) included, and the colors of mana its basic land types let it produce (903.5d).
func TestRule903_4_DeckColorsAreThoseOfEveryPartOfTheCard(t *testing.T) {
	t.Parallel()

	byName := map[string]*model.OracleCard{}
	for _, card := range cards.All() {
		byName[card.Front().Name] = card
	}
	for _, test := range []struct {
		card string
		want model.Colors
	}{
		{"Sol Ring", 0}, // {C} in its rules text
		{"Counterspell", model.NewColors(model.ColorBlue)},
		{"Dismember", model.NewColors(model.ColorBlack)},                        // {B/P}
		{"Castle Vantress", model.NewColors(model.ColorBlue)},                   // its rules text
		{"Breeding Pool", model.NewColors(model.ColorBlue, model.ColorGreen)},   // its basic land types
		{"Dryad Arbor", model.NewColors(model.ColorGreen)},                      // its color indicator
		{"Archangel Avacyn", model.NewColors(model.ColorWhite, model.ColorRed)}, // the color indicator of its back face
		{"Phyrexian Fleshgorger", model.NewColors(model.ColorBlack)},            // its prototype
		{"Far // Away", model.NewColors(model.ColorBlue, model.ColorBlack)},     // both halves
		{"Trinisphere", 0}, // {B} in reminder text alone
	} {
		card, ok := byName[test.card]
		if !ok {
			t.Errorf("the catalog has no %s", test.card)
			continue
		}
		if got := deckColors(card); got != test.want {
			t.Errorf("deckColors(%s) = %05b, want %05b", test.card, got>>model.ColorWhite, test.want>>model.ColorWhite)
		}
	}
}

// TestRule903_4_DeckColorsAreThePrintedColorIdentity checks the colors a commander needs for its deck to hold each card of the catalog against the color identity Scryfall gives the card (903.4),
// which also counts the colors of its basic land types (903.5d).
func TestRule903_4_DeckColorsAreThePrintedColorIdentity(t *testing.T) {
	t.Parallel()

	printed := mustPrintedColorIdentities(t)
	for _, card := range cards.All() {
		name := card.Front().Name
		want, ok := printed[name]
		if !ok {
			t.Errorf("cards/printed_gen.go has no %s", name)
			continue
		}
		if got := deckColors(card); got != want {
			t.Errorf("deckColors(%s) = %05b, want, as printed, %05b", name, got>>model.ColorWhite, want>>model.ColorWhite)
		}
	}
}

// mustPrintedColorIdentities returns the color identity Scryfall gives each card of the catalog, by the name the catalog has it under.
// It reads the source `task cards-data` generates, whose data package cards doesn't export.
func mustPrintedColorIdentities(tb testing.TB) map[string]model.Colors {
	tb.Helper()

	const path = "../cards/printed_gen.go"
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		tb.Fatalf("ParseFile(%s) returned unexpected error: %v", path, err)
	}
	identities := map[string]model.Colors{}
	ast.Inspect(file, func(n ast.Node) bool {
		entry, ok := n.(*ast.CaseClause) // case "Sol Ring": return printed{Name: "Sol Ring", …}, true
		if !ok || len(entry.List) != 1 || len(entry.Body) != 1 {
			return true
		}
		name, named := entry.List[0].(*ast.BasicLit)
		result, returns := entry.Body[0].(*ast.ReturnStmt)
		if !named || !returns {
			return true
		}
		card, ok := result.Results[0].(*ast.CompositeLit)
		if !ok {
			return false
		}
		if kind, ok := card.Type.(*ast.Ident); !ok || kind.Name != "printed" { // what is printed on a face
			return false
		}
		key, err := strconv.Unquote(name.Value)
		if err != nil {
			tb.Fatalf("Unquote(%s) returned unexpected error: %v", name.Value, err)
		}
		identities[key] = printedColorIdentity(card)
		return false
	})
	return identities
}

// printedColorIdentity returns the colors the ColorIdentity field of the generated literal names, none if it has no such field.
func printedColorIdentity(card *ast.CompositeLit) model.Colors {
	names := map[string]model.Color{
		"ColorWhite": model.ColorWhite, "ColorBlue": model.ColorBlue, "ColorBlack": model.ColorBlack, "ColorRed": model.ColorRed, "ColorGreen": model.ColorGreen,
	}
	var colors model.Colors
	for _, element := range card.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := field.Key.(*ast.Ident); !ok || key.Name != "ColorIdentity" {
			continue
		}
		ast.Inspect(field.Value, func(n ast.Node) bool {
			if selector, ok := n.(*ast.SelectorExpr); ok {
				if color, ok := names[selector.Sel.Name]; ok {
					colors |= model.NewColors(color)
				}
			}
			return true
		})
	}
	return colors
}

// drawnSeeds is how many seeds the tests of the drawn decks draw: enough for each commander to come up, whatever is added to the catalog.
const drawnSeeds = 128

// TestRule903_5_DrawnDecksAreCommanderDecks checks that each deck drawn is a Commander deck: its commander (903.3), its 100 cards (903.5a), no two of a name but basic lands (903.5b),
// within the commander's color identity (903.5c, 903.5d), and no card the engine plays only in part that drawnPartlyWired doesn't name;
// that it has the basic lands to cast its cards, of each of its commander's colors; and that the decks of a game have commanders of their own.
func TestRule903_5_DrawnDecksAreCommanderDecks(t *testing.T) {
	t.Parallel()

	catalog, pool, colors := mustCatalog(t), newDeckPool(cards.All(), drawnPartlyWired), map[string]model.Colors{}
	for _, card := range cards.All() {
		colors[card.Front().Name] = deckColors(card)
	}
	for seed := range uint64(drawnSeeds) {
		commanders := map[string]bool{}
		for _, deck := range pool.draw(seed) {
			commanders[deck.commander] = true
			violations, err := legality.Check(legality.Commander, legality.Deck{Commanders: []string{deck.commander}, Main: deck.library()}, catalog)
			if err != nil {
				t.Fatalf("legality.Check(Commander, the deck of %s) returned unexpected error: %v", deck.commander, err)
			}
			commander, _ := catalog.Card(deck.commander)
			for _, v := range violations {
				// TODO(#18): legality.Check takes Archangel Avacyn's color identity for white alone, without its red back face: deckColors checks its deck below.
				if (v.Rule == "903.5c" || v.Rule == "903.5d") && commander.ColorIdentity() != colors[deck.commander] {
					continue
				}
				t.Errorf("seed %d: the deck of %s breaks %s: %s %q", seed, deck.commander, v.Rule, v.Reason, v.Cards)
			}
			if !slices.IsSorted(deck.spells) {
				t.Errorf("seed %d: the cards of the deck of %s = %q, want them sorted by name", seed, deck.commander, deck.spells)
			}
			lands := map[string]int{}
			for _, name := range deck.library() {
				if colors[name]&^colors[deck.commander] != 0 {
					t.Errorf("seed %d: the deck of %s holds %s, outside its color identity", seed, deck.commander, name)
				}
				if missing := catalog.Missing(name); len(missing) > 0 && !slices.Contains(drawnPartlyWired, name) {
					t.Errorf("seed %d: the deck of %s holds %s, which the engine plays only in part, without %q", seed, deck.commander, name, missing)
				}
				if slices.Contains(basicLands[:], name) {
					lands[name]++
				}
			}
			n, least := colors[deck.commander].Count(), commanderLibrarySize-maxSpells
			if len(lands) != n {
				t.Errorf("seed %d: the deck of %s has the basic lands %v, want %d kinds", seed, deck.commander, lands, n)
			}
			for name, got := range lands {
				if want := least / n; got < want {
					t.Errorf("seed %d: the deck of %s has %d %s, want at least %d", seed, deck.commander, got, name, want)
				}
			}
		}
		if len(commanders) != commanderPlayers {
			t.Errorf("seed %d: the decks have %d commanders, want %d", seed, len(commanders), commanderPlayers)
		}
	}
}

// TestRule903_5c_EachCardFitsTheCommandersWhoseColorIdentityHasItsColors checks the cards a deck is drawn from, for each commander: every card of the pool but the commander
// whose colors, as Scryfall has its color identity, are all in the commander's (903.5c), and no other.
func TestRule903_5c_EachCardFitsTheCommandersWhoseColorIdentityHasItsColors(t *testing.T) {
	t.Parallel()

	pool, printed := newDeckPool(cards.All(), drawnPartlyWired), mustPrintedColorIdentities(t)
	for _, commander := range pool.commanders {
		var want []string
		for _, c := range pool.cards {
			if c.name != commander.name && printed[c.name]&^printed[commander.name] == 0 {
				want = append(want, c.name)
			}
		}
		if got := pool.fitting(commander); !slices.Equal(got, want) {
			t.Errorf("fitting(%s) = %q, want %q", commander.name, got, want)
		}
	}
}

// TestDrawnDecksVary checks that the draws favor no card: every commander leads a deck of some seed, and the decks a commander with more cards than a deck holds gets from two seeds differ.
func TestDrawnDecksVary(t *testing.T) {
	t.Parallel()

	pool := newDeckPool(cards.All(), drawnPartlyWired)
	led := map[string]bool{}
	for seed := range uint64(drawnSeeds) {
		for _, deck := range pool.draw(seed) {
			led[deck.commander] = true
		}
	}
	for _, c := range pool.commanders {
		if !led[c.name] {
			t.Errorf("%s leads no deck of %d seeds", c.name, drawnSeeds)
		}
		if len(pool.fitting(c)) <= maxSpells+1 {
			continue // too few decks to draw for two seeds to differ for sure
		}
		one, other := pool.drawDeck(rand.New(rand.NewPCG(1, deckStream)), c), pool.drawDeck(rand.New(rand.NewPCG(2, deckStream)), c)
		if slices.Equal(one.spells, other.spells) {
			t.Errorf("the decks of %s drawn from seeds 1 and 2 both hold %q, want other cards", c.name, one.spells)
		}
	}
}

// TestDrawnDecksAreTheSeeds checks that a seed draws the same decks each time, whatever the order of the catalog, so that its game is played again, and that another seed draws others (#233).
func TestDrawnDecksAreTheSeeds(t *testing.T) {
	t.Parallel()

	reversed := cards.All()
	slices.Reverse(reversed)
	pool, again := newDeckPool(cards.All(), drawnPartlyWired), newDeckPool(reversed, drawnPartlyWired)
	for seed := range uint64(drawnSeeds) {
		decks := fmt.Sprint(pool.draw(seed))
		if got := fmt.Sprint(again.draw(seed)); got != decks {
			t.Errorf("draw(%d) from the catalog reversed = %s, want, as from the catalog, %s", seed, got, decks)
		}
		if got := fmt.Sprint(pool.draw(seed + 1)); got == decks {
			t.Errorf("draw(%d) = draw(%d) = %s, want other decks", seed+1, seed, got)
		}
	}
}

// TestDrawnDecksHoldThePartlyWiredCardsOfTheirList checks the partly wired cards the drawn decks play (#379): the list names those of simulationPartlyWired and others,
// each once, each a card of the catalog the engine plays only in part, so that a card wired whole leaves the list; and the pool holds every one.
func TestDrawnDecksHoldThePartlyWiredCardsOfTheirList(t *testing.T) {
	t.Parallel()

	catalog, pool := mustCatalog(t), newDeckPool(cards.All(), drawnPartlyWired)
	held := map[string]bool{}
	for _, c := range pool.cards {
		held[c.name] = true
	}
	for _, name := range slices.Concat(simulationPartlyWired, []string{"Hostage Taker", "Lurrus of the Dream-Den", "The Ninth Doctor"}) {
		if !held[name] {
			t.Errorf("the pool has no %s, want it drawn", name)
		}
	}
	seen := map[string]bool{}
	for _, name := range drawnPartlyWired {
		if seen[name] {
			t.Errorf("drawnPartlyWired names %s twice", name)
		}
		seen[name] = true
		if len(catalog.Missing(name)) == 0 {
			t.Errorf("Missing(%q) = none, want drawnPartlyWired to name partly wired cards alone", name)
		}
		if !held[name] {
			t.Errorf("the pool has no %s, of drawnPartlyWired", name)
		}
	}
}

// TestDeckPoolLeavesOutWhatNoDeckMayHold checks which cards of a catalog of a few the pool has: no basic land, which a deck is filled with, nor Walking Ballista, which the engine plays only in part,
// but Liliana, the Last Hope and Silver Surfer, which the list given names; and which lead a deck: Thalia and Grenzo, not Liliana, no creature (903.3), nor Silver Surfer, whose deck could hold no basic land (903.5d).
// Thalia's deck then holds the few cards that fit it, each once, Thalia not among them (903.5b), and Plains up to 99 cards (903.5a).
func TestDeckPoolLeavesOutWhatNoDeckMayHold(t *testing.T) {
	t.Parallel()

	few := []string{
		"Walking Ballista", "Thalia, Guardian of Thraben", "Sol Ring", "Silver Surfer, Galactus's Herald", "Plains", "Liliana, the Last Hope", "Humility", "Grenzo, Havoc Raiser", "Breeding Pool",
	}
	pool := newDeckPool(slices.DeleteFunc(cards.All(), func(card *model.OracleCard) bool { return !slices.Contains(few, card.Front().Name) }), []string{"Liliana, the Last Hope", "Silver Surfer, Galactus's Herald"})
	names := func(of []poolCard) (names []string) {
		for _, c := range of {
			names = append(names, c.name)
		}
		return names
	}
	if got, want := names(pool.commanders), []string{"Grenzo, Havoc Raiser", "Thalia, Guardian of Thraben"}; !slices.Equal(got, want) {
		t.Fatalf("the commanders of the pool of %q = %q, want %q", few, got, want)
	}
	wantCards := []string{
		"Breeding Pool", "Grenzo, Havoc Raiser", "Humility", "Liliana, the Last Hope", "Silver Surfer, Galactus's Herald", "Sol Ring", "Thalia, Guardian of Thraben",
	}
	if got := names(pool.cards); !slices.Equal(got, wantCards) {
		t.Errorf("the cards of the pool of %q = %q, want %q", few, got, wantCards)
	}
	if want := []string{"Walking Ballista"}; !slices.Equal(pool.leftOut, want) {
		t.Errorf("the pool of %q leaves out %q, want %q", few, pool.leftOut, want)
	}
	deck := pool.drawDeck(rand.New(rand.NewPCG(1, deckStream)), pool.commanders[1])
	want := slices.Concat([]string{"Humility", "Silver Surfer, Galactus's Herald", "Sol Ring"}, times(96, "Plains"))
	if got := deck.library(); !slices.Equal(got, want) {
		t.Errorf("the library drawn for Thalia = %q, want %q", got, want)
	}
}

// TestGamesPlayTheFixedDecksToo checks that a run of the daily simulation plays simulatedDecks for one seed in simulationFixedEvery, whatever its first seed, and the decks the others draw (#233).
func TestGamesPlayTheFixedDecksToo(t *testing.T) {
	t.Parallel()

	const first, n = 49665893676, 60 // a run's id, as the daily simulation gives its first seed
	pool := newDeckPool(cards.All(), drawnPartlyWired)
	fixed := 0
	for i, game := range pool.games(first, n) {
		if want := uint64(first + i); game.seed != want {
			t.Errorf("games(%d, %d)[%d] has seed %d, want %d", first, n, i, game.seed, want)
		}
		switch got := fmt.Sprint(game.decks); got {
		case fmt.Sprint(simulatedDecks):
			fixed++
		case fmt.Sprint(pool.draw(game.seed)):
		default:
			t.Errorf("the game of seed %d has the decks %s, want simulatedDecks or the decks drawn", game.seed, got)
		}
	}
	if want := n / simulationFixedEvery; fixed != want {
		t.Errorf("games(%d, %d) have simulatedDecks for %d seeds, want %d", first, n, fixed, want)
	}
}

// TestGamesAreTheirSeeds checks that the game of a seed has the same decks in a run of many seeds as alone, which is how the daily simulation's issues have it played again (#233).
func TestGamesAreTheirSeeds(t *testing.T) {
	t.Parallel()

	const first, n = 49665893677, 8 // an odd first seed: the fixed decks are the seeds', not those of the run's first
	pool := newDeckPool(cards.All(), drawnPartlyWired)
	games := pool.games(first, n)
	if len(games) != n {
		t.Fatalf("games(%d, %d) returned %d games, want %d", first, n, len(games), n)
	}
	for _, game := range games {
		alone := pool.games(game.seed, 1)
		if got, want := fmt.Sprint(alone), fmt.Sprint([]seededGame{game}); got != want {
			t.Errorf("games(%d, 1) = %s, want, as from %d, %s", game.seed, got, first, want)
		}
	}
}
