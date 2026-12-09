package engine_test

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/legality"
	"mtg-engine/model"
)

// This file plays whole Commander games, as a simulator that judges decks would: by a small deterministic agent, with clones of the game played ahead.
// BenchmarkGame (bench_test.go) measures them (#106); TestSimulatedGameComesToItsEnd checks that they are played.
// The harness is test-only for now: a simulator in a package of its own would take it over.
//
// Two engine bugs found by playing. #133: a cast refused after a choice the game waited for left the game waiting; it is fixed, and the decks hold cards with Phyrexian mana.
// #134: a cast that [engine.Action.Payable] allowed was refused by paying with priority; it is fixed, and the agent counts the casts the game still refuses (refusedCasts).

const (
	commanderPlayers     = 4
	commanderLibrarySize = 99 // a Commander deck is 100 cards, the commander apart (903.5a)
)

// simulationTurnCap is the turn at which a simulated game that nobody has won is given up: far beyond the turns the decks need to kill each other,
// so that a game that reaches it points at a game that doesn't come to an end (an engine limit, or a loop), which the benchmark reports.
const simulationTurnCap = 80

// simulatedDeck is a player's Commander deck (903.5): their commander, and the nonland cards of a library whose other cards are basic lands.
type simulatedDeck struct {
	commander string
	colors    []model.Color // the colors of the commander's color identity, of which the deck has basic lands in turn
	spells    []string      // sorted by name, at most maxSpells(commanderLibrarySize)
}

// maxSpells is the most spells a library of size cards holds: five eighths of it, the rest being basic lands.
func maxSpells(size int) int { return size * 5 / 8 }

// simulatedDecks are the decks of the players. Only a deliberate change edits them, in a commit of its own saying that BenchmarkGame's numbers restart,
// so that a card added to the catalog leaves the seeded games as they are (#198).
var simulatedDecks = [commanderPlayers]simulatedDeck{ //nolint:gochecknoglobals // a read-only fixture of the simulation
	{
		commander: "Lavinia, Azorius Renegade",
		colors:    []model.Color{model.ColorWhite, model.ColorBlue},
		spells: []string{
			"Adept Watershaper",
			"Arcane Signet",
			"Archmage's Charm",
			"Aura Graft",
			"Avacyn, Angel of Hope",
			"Blighted Agent",
			"Borne Upon a Wind",
			"Brainstorm",
			"Chameleon, Master of Disguise",
			"Charix, the Raging Isle",
			"Chromatic Lantern",
			"Confiscate",
			"Control Magic",
			"Coppercoat Vanguard",
			"Corrupted Resolve",
			"Counterspell",
			"Crashing Tide",
			"Curiosity Crafter",
			"Drannith Magistrate",
			"Dress Down",
			"Fencing Ace",
			"Flux Channeler",
			"Galerider Sliver",
			"Gigastorm Titan",
			"Glorious Anthem",
			"Grand Abolisher",
			"Grim Monolith",
			"Hope Charm",
			"Hullbreaker Horror",
			"Impulse",
			"Inexorable Tide",
			"Infinity Formula",
			"Ishai, Ojutai Dragonspeaker",
			"Knight Luminary",
			"Lightning Greaves",
			"Linvala, Keeper of Silence",
			"Lumen-Class Frigate",
			"Magnificent End",
			"Metastatic Evangel",
			"Myr Galvanizer",
			"Norn's Decree",
			"Path to Exile",
			"Ponder",
			"Porcelain Legionnaire",
			"Preordain",
			"Reject Imperfection",
			"Rout",
			"Rule of Law",
			"Rune of Flight",
			"Serra Angel",
			"Silence",
			"Skrelv, Defector Mite",
			"Sol Ring",
			"Stop Cold",
			"Suppression Field",
			"Swords to Plowshares",
			"Teferi, Time Raveler",
			"Thalia, Guardian of Thraben",
			"Thrummingbird",
			"Training Grounds",
			"Turn to Frog",
		},
	},
	{
		commander: "Karador, Ghost Chieftain",
		colors:    []model.Color{model.ColorWhite, model.ColorBlack, model.ColorGreen},
		spells: []string{
			"Adept Watershaper",
			"Anguished Unmaking",
			"Arcane Signet",
			"Assassin's Trophy",
			"Avacyn, Angel of Hope",
			"Berserk",
			"Birds of Paradise",
			"Bloated Contaminator",
			"Bolas's Citadel",
			"Breena, the Demagogue",
			"Champion of Lambholt",
			"Chromatic Lantern",
			"Close Encounter",
			"Collective Unconscious",
			"Colossal Rattlewurm",
			"Contaminant Grafter",
			"Coppercoat Vanguard",
			"Dauthi Horror",
			"Demonic Tutor",
			"Diabolic Edict",
			"Diplomatic Relations",
			"Dismember",
			"Drana, Kalastria Bloodchief",
			"Drannith Magistrate",
			"Drown in Ichor",
			"Elegy Acolyte",
			"Embrace Oblivion",
			"Evolution Sage",
			"Farseek",
			"Fell Gravship",
			"Fencing Ace",
			"Fynn, the Fangbearer",
			"Gaddock Teeg",
			"Galactic Wayfarer",
			"Garruk's Horde",
			"Giant Spider",
			"Gladecover Scout",
			"Glorious Anthem",
			"Grand Abolisher",
			"Grim Monolith",
			"Harmonious Grovestrider",
			"Heartless Act",
			"Heroic Intervention",
			"Hope Charm",
			"Infinity Formula",
			"Jaheira, Friend of the Forest",
			"Knight Luminary",
			"Krosan Drover",
			"Kudo, King Among Bears",
			"Lashwhip Predator",
			"Lightning Greaves",
			"Liliana, the Last Hope",
			"Norn's Decree",
			"Phyrexian Arena",
			"Sol Ring",
			"Swords to Plowshares",
			"Thalia, Guardian of Thraben",
			"Vampire Nighthawk",
			"Venerated Rotpriest",
			"Vraska, Betrayal's Sting",
			"Zulaport Cutthroat",
		},
	},
	{
		commander: "Kellogg, Dangerous Mind",
		colors:    []model.Color{model.ColorBlack, model.ColorRed},
		spells: []string{
			"Act of Treason",
			"Arcane Signet",
			"Boggart Brute",
			"Bolas's Citadel",
			"Chromatic Lantern",
			"Colossus Hammer",
			"Contagion Engine",
			"Darksteel Myr",
			"Dauthi Horror",
			"Demonic Tutor",
			"Diabolic Edict",
			"Dismember",
			"Drana, Kalastria Bloodchief",
			"Drown in Ichor",
			"Earthbind",
			"Elegy Acolyte",
			"Embrace Oblivion",
			"Fell Gravship",
			"Fellwar Stone",
			"Fire Whip",
			"Gravity Sphere",
			"Grenzo, Havoc Raiser",
			"Grim Monolith",
			"Heartless Act",
			"Hill Giant",
			"Ichor Rats",
			"Khorvath Brightflame",
			"Light Up the Stage",
			"Lightning Greaves",
			"Liliana, the Last Hope",
			"Mutual Destruction",
			"Myr Galvanizer",
			"Nightmare",
			"Nova Hellkite",
			"Nyxborn Rollicker",
			"Pestilent Syphoner",
			"Phyresis Outbreak",
			"Phyrexian Arena",
			"Rograkh, Son of Rohgahh",
			"Silver Surfer, Galactus's Herald",
			"Sol Ring",
			"Supernatural Stamina",
			"Swiftfoot Boots",
			"Thought Vessel",
			"Timeline Culler",
			"Treasure Nabber",
			"Trinisphere",
			"Trumpeting Carnosaur",
			"Typhoid Rats",
			"Vampire Nighthawk",
			"Vedalken Orrery",
			"Vraska's Fall",
			"Vraska, Betrayal's Sting",
			"Zulaport Cutthroat",
		},
	},
	{
		commander: "Elmar, Ulvenwald Informant",
		colors:    []model.Color{model.ColorRed, model.ColorGreen},
		spells: []string{
			"Act of Treason",
			"Arcane Signet",
			"Berserk",
			"Birds of Paradise",
			"Bloated Contaminator",
			"Bloodbraid Elf",
			"Boggart Brute",
			"Champion of Lambholt",
			"Chromatic Lantern",
			"Close Encounter",
			"Collective Unconscious",
			"Colossal Dreadmaw",
			"Colossal Rattlewurm",
			"Contagion Engine",
			"Contaminant Grafter",
			"Darksteel Myr",
			"Diplomatic Relations",
			"Earthbind",
			"Evolution Sage",
			"Farseek",
			"Fire Whip",
			"Fynn, the Fangbearer",
			"Galactic Wayfarer",
			"Garruk's Horde",
			"Giant Spider",
			"Gladecover Scout",
			"Glistener Elf",
			"Gravity Sphere",
			"Grenzo, Havoc Raiser",
			"Grim Monolith",
			"Grizzly Bears",
			"Harmonious Grovestrider",
			"Heroic Intervention",
			"Hill Giant",
			"Infectious Bite",
			"Jaheira, Friend of the Forest",
			"Khorvath Brightflame",
			"Krosan Drover",
			"Lashwhip Predator",
			"Light Up the Stage",
			"Lightning Greaves",
			"Llanowar Elves",
			"Myr Galvanizer",
			"Nature's Lore",
			"Nova Hellkite",
			"Nyxborn Rollicker",
			"Raised by Giants",
			"Rograkh, Son of Rohgahh",
			"Silhana Ledgewalker",
			"Silver Surfer, Galactus's Herald",
			"Sol Ring",
			"Susan Foreman",
			"Swiftfoot Boots",
			"Thought Vessel",
			"Three Visits",
			"Treasure Nabber",
			"Trinisphere",
			"Trumpeting Carnosaur",
			"Vedalken Orrery",
			"Venerated Rotpriest",
			"Vorinclex, Monstrous Raider",
		},
	},
}

// simulationPartlyWired are the cards the engine plays only in part (model.PartlyWired) that the decks hold on purpose (#178): the decks measure the engine,
// and were frozen with these cards (#200), so their games stay comparable; a game plays each without what catalog.Missing says it misses.
// A deck that gets another partly wired card, or a card of a deck that becomes one, is a fault until it is named here.
var simulationPartlyWired = []string{ //nolint:gochecknoglobals // a read-only fixture of the simulation
	"Berserk", "Bolas's Citadel", "Chameleon, Master of Disguise", "Charix, the Raging Isle", "Colossal Rattlewurm", "Elegy Acolyte", "Elmar, Ulvenwald Informant",
	"Garruk's Horde", "Gravity Sphere", "Grenzo, Havoc Raiser", "Knight Luminary", "Lavinia, Azorius Renegade", "Light Up the Stage", "Liliana, the Last Hope",
	"Raised by Giants", "Silver Surfer, Galactus's Herald", "Suppression Field", "Trumpeting Carnosaur", "Turn to Frog",
}

// simulationExcluded are cards no deck may hold: what they do waits on an X, a choice or a response that the agent never gives (#199).
// Toxic Deluge is one: the agent casts it with X = 0, so its -X/-X and its life payment never happen.
// Skrelv, Defector Mite isn't: the color it has a player choose is in an activated ability, which the agent never activates (#199), so it never meets that choice, and its other abilities run.
var simulationExcluded = []string{ //nolint:gochecknoglobals // a read-only fixture of the simulation
	"Walking Ballista", "Void Winnower", "Omniscience", "Humility", "Opalescence", "Toxic Deluge",
}

var basicLands = [...]string{ //nolint:gochecknoglobals // a read-only lookup table
	model.ColorWhite: "Plains", model.ColorBlue: "Island", model.ColorBlack: "Swamp", model.ColorRed: "Mountain", model.ColorGreen: "Forest",
}

// library returns the deck's library of size cards: at most five eighths of them spells, taken one in so many through the whole list, then basic lands of the deck's colors in turn.
// A Commander library holds every spell, in order; a smaller one, as TestSimulatedGameComesToItsEnd's, still draws from the whole alphabet rather than its first names.
func (d simulatedDeck) library(size int) []string {
	n := min(len(d.spells), maxSpells(size))
	library := make([]string, 0, size)
	for i := range n {
		library = append(library, d.spells[i*len(d.spells)/n])
	}
	for i := 0; len(library) < size; i++ {
		library = append(library, basicLands[d.colors[i%len(d.colors)]])
	}
	return library
}

// mustSimulatedLibraries returns the libraries of the first players decks of simulatedDecks, of size cards each, and stops the test if the decks have a fault, which TestSimulatedDecks lists.
func mustSimulatedLibraries(tb testing.TB, players, size int) [][]string {
	tb.Helper()

	if faults := checkSimulatedDecks(tb, simulatedDecks[:]); len(faults) > 0 {
		tb.Fatalf("simulatedDecks have %d faults, listed by TestSimulatedDecks: %q", len(faults), faults)
	}
	libraries := make([][]string, players)
	for p, deck := range simulatedDecks[:players] {
		libraries[p] = deck.library(size)
	}
	return libraries
}

// checkSimulatedDecks returns every fault of the decks, one line each, whatever the games use:
// a break of the deck construction rules of Commander as package legality checks them, on the deck of 99 cards and its commander
// (903.3 the commander, 903.5a the size, 903.5b singleton, 903.5c the color identity, 903.5d the basic lands, and the Commander card list);
// a card the agent doesn't play, which is a land (the decks have basic ones), a card with another way to cast it (split, Adventure, modal double-faced: the agent casts the front only), or one of simulationExcluded;
// a card the engine plays only in part, commander included, that isn't one of simulationPartlyWired;
// and more spells than maxSpells allows, or spells out of order, which would change the libraries without a word.
func checkSimulatedDecks(tb testing.TB, decks []simulatedDeck) []string {
	tb.Helper()

	catalog := mustCatalog(tb)
	oracle := map[string]*model.OracleCard{}
	for _, card := range cards.All() {
		oracle[card.Front().Name] = card
	}
	var faults []string
	for _, deck := range decks {
		violations, err := legality.Check(legality.Commander, legality.Deck{Commanders: []string{deck.commander}, Main: deck.library(commanderLibrarySize)}, catalog)
		if err != nil {
			tb.Fatalf("legality.Check(Commander, the deck of %s) returned unexpected error: %v", deck.commander, err)
		}
		for _, v := range violations {
			if v.Rule == "" { // a card the catalog doesn't hold, which its reason names
				faults = append(faults, fmt.Sprintf("the deck of %s holds a card %s", deck.commander, v.Reason))
				continue
			}
			faults = append(faults, fmt.Sprintf("the deck of %s breaks %s: %s %q", deck.commander, v.Rule, v.Reason, v.Cards))
		}
		if limit := maxSpells(commanderLibrarySize); len(deck.spells) > limit {
			faults = append(faults, fmt.Sprintf("the deck of %s holds %d spells, want at most %d", deck.commander, len(deck.spells), limit))
		}
		if !slices.IsSorted(deck.spells) {
			faults = append(faults, fmt.Sprintf("the spells of the deck of %s aren't sorted by name", deck.commander))
		}
		for _, name := range deck.spells {
			card, ok := oracle[name]
			switch {
			case !ok: // legality reports it
			case card.Front().Types.Has(model.CardTypeLand):
				faults = append(faults, fmt.Sprintf("the deck of %s holds %s, a land: the decks have basic ones", deck.commander, name))
			case len(card.Forms()) > 0:
				faults = append(faults, fmt.Sprintf("the deck of %s holds %s, which has another way to cast it: the agent casts the front only", deck.commander, name))
			case slices.Contains(simulationExcluded, name):
				faults = append(faults, fmt.Sprintf("the deck of %s holds %s, one of simulationExcluded", deck.commander, name))
			}
		}
		for _, name := range append([]string{deck.commander}, deck.spells...) {
			if missing := catalog.Missing(name); len(missing) > 0 && !slices.Contains(simulationPartlyWired, name) {
				faults = append(faults, fmt.Sprintf("the deck of %s holds %s, which the engine plays only in part, not one of simulationPartlyWired: it misses %q", deck.commander, name, missing))
			}
		}
	}
	return faults
}

// TestSimulatedDecks checks the decks BenchmarkGame and TestSimulatedGameComesToItsEnd play, in every run, as the benchmark doesn't run in CI (#198).
func TestSimulatedDecks(t *testing.T) {
	t.Parallel()

	for _, fault := range checkSimulatedDecks(t, simulatedDecks[:]) {
		t.Error(fault)
	}
}

// TestSimulatedDecksFaults gives checkSimulatedDecks a deck with each kind of fault, which it reports once, and a sound one, which it doesn't (#198).
func TestSimulatedDecksFaults(t *testing.T) {
	t.Parallel()

	kellogg := func(spells ...string) simulatedDeck {
		return simulatedDeck{commander: "Kellogg, Dangerous Mind", colors: []model.Color{model.ColorBlack, model.ColorRed}, spells: spells}
	}
	elmar := func(spells ...string) simulatedDeck {
		return simulatedDeck{commander: "Elmar, Ulvenwald Informant", colors: []model.Color{model.ColorRed, model.ColorGreen}, spells: spells}
	}
	// Lavinia's deck at its fullest, and a card that fits it and isn't in it, so that one more makes more spells than a deck holds.
	lavinia := simulatedDecks[0]
	extra := slices.DeleteFunc([]string{"Sol Ring", "Thought Vessel", "Swiftfoot Boots"}, func(name string) bool { return slices.Contains(lavinia.spells, name) })
	if len(lavinia.spells) != maxSpells(commanderLibrarySize) || len(extra) == 0 {
		t.Fatalf("simulatedDecks[0] has %d spells, and %q of the cards that fit it aren't in it, want %d spells and a card", len(lavinia.spells), extra, maxSpells(commanderLibrarySize))
	}
	tooMany := lavinia
	tooMany.spells = slices.Sorted(slices.Values(append(slices.Clone(lavinia.spells), extra[0])))

	for _, test := range []struct {
		name string
		deck simulatedDeck
		want int
	}{
		{"sound", kellogg("Demonic Tutor", "Dismember", "Sol Ring"), 0},
		{"unsorted", kellogg("Sol Ring", "Demonic Tutor"), 1},
		{"too many spells", tooMany, 1},
		{"a land", kellogg("Ancient Tomb", "Demonic Tutor"), 1},
		{"a card with forms", kellogg("Demonic Tutor", "Phyrexian Fleshgorger"), 1},
		{"an excluded card", kellogg("Demonic Tutor", "Toxic Deluge"), 1},
		{"an off-color card", kellogg("Brainstorm", "Demonic Tutor"), 1},
		{"a duplicate", kellogg("Demonic Tutor", "Demonic Tutor"), 1},
		{"a card missing from the catalog", kellogg("Black Lotus", "Demonic Tutor"), 1},
		{"a partly wired card", elmar("Bedrock Tortoise", "Sol Ring"), 1},
		{"a partly wired card of simulationPartlyWired", kellogg("Demonic Tutor", "Liliana, the Last Hope"), 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := checkSimulatedDecks(t, []simulatedDeck{test.deck}); len(got) != test.want {
				t.Errorf("checkSimulatedDecks(the deck of %s with %d spells) = %q, want %d faults", test.deck.commander, len(test.deck.spells), got, test.want)
			}
		})
	}
}

// mustNewSimulatedGame starts the game of the seed with the libraries, whose chooser is the default one, or waits for every choice.
func mustNewSimulatedGame(tb testing.TB, seed uint64, libraries [][]string, waits bool) *engine.Game {
	tb.Helper()

	cfg := engine.Config{Format: engine.FormatCommander, Seed: seed, Catalog: mustCatalog(tb), Players: make([]engine.PlayerConfig, len(libraries))}
	if waits {
		cfg.Chooser = deferring{}
	}
	for p, library := range libraries {
		cfg.Players[p] = engine.PlayerConfig{Commanders: []string{simulatedDecks[p].commander}, Library: library}
	}
	g, err := engine.NewGame(cfg)
	if err != nil {
		tb.Fatalf("NewGame() returned unexpected error: %v", err)
	}
	return g
}

// deferring has every choice waited for, as a simulator that answers them itself does: the game then does again the acts it kept (see [engine.Game.Answer]).
type deferring struct{}

func (deferring) Choose(*engine.Game, engine.Choice) (chosen []int, now bool) { return nil, false }

// playStats counts what a played game did.
type playStats struct {
	acts         int // acts of the agent in the game
	clones       int
	cloneActs    int // acts of the agent in the clones
	answers      int // choices answered, those the chooser waited for
	casts        int
	refusedCasts int // casts the game refused though the agent chose them (#134)
	attackers    int // creatures declared as attackers
}

func (s *playStats) add(o playStats) {
	s.acts += o.acts
	s.clones += o.clones
	s.cloneActs += o.cloneActs
	s.answers += o.answers
	s.casts += o.casts
	s.refusedCasts += o.refusedCasts
	s.attackers += o.attackers
}

// simulation plays a game by its agent, and counts what was done in stats.
type simulation struct {
	agent        *agent
	stopAfter    int // the turn after which the game is left as it is
	rolloutEvery int // the game is cloned as every turn that many begins, and the clone played to the end of the turn; 0 for never
	stats        playStats
}

func newSimulation(stopAfter, rolloutEvery int) *simulation {
	s := &simulation{stopAfter: stopAfter, rolloutEvery: rolloutEvery}
	s.agent = &agent{stats: &s.stats}
	return s
}

// play has the agent play the game until it ends or the turn is past stopAfter; a game that neither ends nor lets a player act is an error, in a clone as in the game.
func (s *simulation) play(g *engine.Game) error {
	if err := s.answerAll(g); err != nil {
		return err
	}
	for alive(g) > 1 && g.Turn() <= s.stopAfter {
		if s.agent.beginTurn(g) && s.rolloutEvery > 0 && g.Turn()%s.rolloutEvery == 0 {
			if err := s.rollout(g); err != nil {
				return err
			}
		}
		if !s.agent.act(g) {
			return fmt.Errorf("the game neither ended nor let a player act on turn %d", g.Turn())
		}
		s.stats.acts++
		if err := s.answerAll(g); err != nil {
			return err
		}
	}
	return nil
}

// answerAll answers the choices the game waits for, as the default chooser would.
func (s *simulation) answerAll(g *engine.Game) error {
	for c, ok := g.Waiting(); ok; c, ok = g.Waiting() {
		chosen, _ := engine.DefaultChooser{}.Choose(g, c)
		if err := g.Answer(chosen); err != nil {
			return err
		}
		s.stats.answers++
	}
	return nil
}

// rollout plays a clone of the game to the end of the turn, as a simulator that looks ahead does, before the game goes on.
func (s *simulation) rollout(g *engine.Game) error {
	ahead := newSimulation(g.Turn(), 0)
	ahead.agent.copyFrom(s.agent)
	if err := ahead.play(g.Clone()); err != nil {
		return fmt.Errorf("playing a clone: %w", err)
	}
	ahead.stats.cloneActs, ahead.stats.acts, ahead.stats.clones = ahead.stats.acts, 0, 1
	s.stats.add(ahead.stats)
	return nil
}

// alive returns the players who haven't lost.
func alive(g *engine.Game) (n int) {
	for p := range engine.PlayerID(g.PlayerCount()) {
		if !g.HasLost(p) {
			n++
		}
	}
	return n
}

// agent plays a player's turn simply: it plays a land, casts what it can pay, most expensive first, with every creature that has been under its control since the turn began attacking the opponent
// with the least life, and blocks nothing. It has no randomness, so that a game is the same each time; it keeps what it saw of the turn, so a clone of the game needs a copy of it.
type agent struct {
	turn   int
	before map[engine.ObjectID]bool // the permanents there were as the turn began, which aren't summoning sick (302.6)
	failed map[engine.ObjectID]bool // the cards a cast was refused for since the step began
	step   engine.Step
	stats  *playStats
}

// copyFrom has the agent be as the other is, for the clone of the game the other plays.
func (a *agent) copyFrom(o *agent) {
	a.turn, a.before, a.failed, a.step = o.turn, o.before, maps.Clone(o.failed), o.step
}

// beginTurn notes the permanents of a turn that has just begun, and reports whether it has.
func (a *agent) beginTurn(g *engine.Game) bool {
	if g.Turn() == a.turn {
		return false
	}
	a.turn, a.before, a.failed = g.Turn(), map[engine.ObjectID]bool{}, map[engine.ObjectID]bool{}
	for p := range engine.PlayerID(g.PlayerCount()) {
		for _, id := range g.Permanents(p) {
			a.before[id] = true
		}
	}
	return true
}

// act does what the player the game waits for does next, and reports whether there was one.
func (a *agent) act(g *engine.Game) bool {
	if p, ok := g.DeclaringPlayer(); ok {
		var attacks []engine.Attack
		if g.Step() == engine.StepDeclareAttackers {
			attacks = a.attacks(g, p)
		}
		declare := func(attacks []engine.Attack) error {
			if g.Step() != engine.StepDeclareAttackers {
				return g.DeclareBlockers(p, nil)
			}
			return g.DeclareAttackers(p, attacks)
		}
		if declare(attacks) != nil { // a creature that can't attack, as one that came under control with haste or changed control
			return declare(nil) == nil
		}
		a.stats.attackers += len(attacks)
		return true
	}
	p, ok := g.PriorityPlayer()
	if !ok {
		return false
	}
	if a.step != g.Step() {
		a.step, a.failed = g.Step(), map[engine.ObjectID]bool{}
	}
	main := g.Step() == engine.StepPrecombatMain || g.Step() == engine.StepPostcombatMain
	if main && g.ActivePlayer() == p && len(g.Stack()) == 0 && a.playOrCast(g, p) {
		return true
	}
	g.PassPriority()
	return true
}

// attacks sends every creature the player controls that was under their control as the turn began, and untapped, at the opponent with the least life.
// There is one: the game is over otherwise.
func (a *agent) attacks(g *engine.Game, p engine.PlayerID) []engine.Attack {
	var opponents []engine.PlayerID
	for q := range engine.PlayerID(g.PlayerCount()) {
		if q != p && !g.HasLost(q) {
			opponents = append(opponents, q)
		}
	}
	target := slices.MinFunc(opponents, func(x, y engine.PlayerID) int { return g.Life(x) - g.Life(y) })
	var attacks []engine.Attack
	for _, id := range g.Permanents(p) {
		if tapped, _ := g.IsTapped(id); a.before[id] && !tapped && g.Power(id) > 0 {
			attacks = append(attacks, engine.Attack{Attacker: id, Defender: target})
		}
	}
	return attacks
}

// playOrCast has the player play a land, or else cast the most expensive card they can pay for, and reports whether one was.
func (a *agent) playOrCast(g *engine.Game, p engine.PlayerID) bool {
	actions := g.Actions(p)
	for _, act := range actions {
		if act.Kind == engine.ActionKindPlayLand && !a.failed[act.Object] {
			if _, err := g.PlayLandAs(p, act.Object, act.Way.Form); err == nil {
				return true
			}
			a.failed[act.Object] = true
		}
	}
	casts := slices.DeleteFunc(actions, func(act engine.Action) bool {
		return act.Kind != engine.ActionKindCast || !act.Payable || a.failed[act.Object]
	})
	slices.SortStableFunc(casts, func(x, y engine.Action) int { return y.Cost.Mana.ManaValue() - x.Cost.Mana.ManaValue() })
	for _, act := range casts {
		choices := engine.CastChoices{Proposal: act.Proposal, X: act.X.Min()}
		if !a.choose(g, p, act.Object, &choices) {
			a.failed[act.Object] = true
			continue
		}
		cast := g.CastSpell
		if slices.Contains(g.CommandZone(p), act.Object) {
			cast = g.CastCommander
		}
		err := cast(p, act.Object, choices)
		if err != nil {
			a.failed[act.Object] = true
			a.stats.refusedCasts++
			continue
		}
		a.stats.casts++
		return true
	}
	return false
}

// choose chooses the modes and targets of the spell: the first modes it must have, and for each target the candidates that aren't the player's, if there are any. It reports whether there is a legal choice.
func (a *agent) choose(g *engine.Game, p engine.PlayerID, id engine.ObjectID, choices *engine.CastChoices) bool {
	options := g.CastOptions(p, id, *choices)
	need := max(options.Least, 1)
	if len(options.Modes) < need {
		return false
	}
	if len(options.Modes) == 1 && options.Modes[0].Text == "" {
		need = 1
	} else {
		for _, m := range options.Modes[:need] {
			choices.Modes = append(choices.Modes, m.Mode)
		}
	}
	for _, m := range options.Modes[:need] {
		for _, t := range m.Targets {
			var targets []engine.Target
			for _, c := range t.Candidates {
				if len(targets) < max(t.Least, 1) && !a.mine(g, p, c) {
					targets = append(targets, c)
				}
			}
			for _, c := range t.Candidates {
				if len(targets) < t.Least && !slices.Contains(targets, c) {
					targets = append(targets, c)
				}
			}
			choices.Targets = append(choices.Targets, targets)
		}
	}
	return true
}

// mine reports whether the target is the player or what they control.
func (a *agent) mine(g *engine.Game, p engine.PlayerID, t engine.Target) bool {
	if t.Object == 0 {
		return t.Player == p
	}
	c, ok := g.Controller(t.Object)
	return ok && c == p
}

// TestSimulatedGameComesToItsEnd plays a seeded game of two players with 40-card decks to its end, the same game with and without clones played ahead, in a game that waits for each choice (#106).
// The game checks the layer cache on each read, which is slow, so it is a small one: its decks are the first two of BenchmarkGame's with 25 spells each,
// taken one in so many through the whole list (see simulatedDeck.library), so that the game reaches cards from A to Z rather than the first names, as it is the one whole game whose clones are compared with it.
// Of the cards BenchmarkGame's decks were chosen for, the game holds Lavinia's Teferi, Time Raveler, Stop Cold, Skrelv and Thrummingbird, and Karador's Thalia, Phyrexian Arena and Venerated Rotpriest.
func TestSimulatedGameComesToItsEnd(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("plays whole games, which takes seconds")
	}

	libraries := mustSimulatedLibraries(t, 2, 40)
	play := func(rolloutEvery int) (*engine.Game, playStats) {
		g := mustNewSimulatedGame(t, 0, libraries, true)
		s := newSimulation(simulationTurnCap, rolloutEvery)
		if err := s.play(g); err != nil {
			t.Fatalf("play() with a clone every %d turns returned unexpected error: %v", rolloutEvery, err)
		}
		return g, s.stats
	}

	alone, _ := play(0)
	g, stats := play(3)

	if alive(g) > 1 {
		t.Fatalf("%d players are still in the game on turn %d, want it to have come to an end", alive(g), g.Turn())
	}
	if _, won := g.Winner(); !won {
		t.Errorf("the game ended in a draw, want a winner")
	}
	if !lostByDamage(g) {
		t.Errorf("no player has lost with no life left, want the game to be won by damage, not by decking")
	}
	if stats.casts == 0 || stats.attackers == 0 {
		t.Errorf("played %d casts and %d attackers, want some", stats.casts, stats.attackers)
	}
	if stats.clones == 0 || stats.cloneActs == 0 {
		t.Errorf("played %d clones for %d acts, want some", stats.clones, stats.cloneActs)
	}
	if stats.answers == 0 {
		t.Errorf("answered %d choices, want the game to have waited for some", stats.answers)
	}
	if got, want := engine.Fingerprint(g), engine.Fingerprint(alone); got != want {
		t.Errorf("the game with clones played ahead came to\n%s, want what it comes to without them\n%s", got, want)
	}
}

// lostByDamage reports whether a player has lost the game with no life left.
func lostByDamage(g *engine.Game) bool {
	for p := range engine.PlayerID(g.PlayerCount()) {
		if g.HasLost(p) && g.Life(p) <= 0 {
			return true
		}
	}
	return false
}
