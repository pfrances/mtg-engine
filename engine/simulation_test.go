package engine_test

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/legality"
	"mtg-engine/model"
)

// This file plays whole Commander games, as a simulator that judges decks would: by a small agent whose random choices are those of the game's seed, with clones of the game played ahead.
// BenchmarkGame (bench_test.go) measures them (#106); TestSimulatedGameComesToItsEnd checks that a game of decks of its own, the regression game, is played to its end, and TestSimulatedGames, which the daily simulation runs, plays BenchmarkGame's games of other seeds.
// The harness is test-only for now: a simulator in a package of its own would take it over.
//
// Three engine bugs found by playing. #133: a cast refused after a choice the game waited for left the game waiting; it is fixed, and the decks hold cards with Phyrexian mana.
// #134: a cast that [engine.Action.Payable] allowed was refused by paying with priority; it is fixed, and the agent counts the casts the game still refuses (refusedCasts).
// #218: a spell whose additional cost sacrifices or chooses an object, as Embrace Oblivion's and Close Encounter's, was listed payable when there was none to name; it is fixed, and was most of refusedCasts.
// #222 was the agent's: it chose targets whose total cost it couldn't pay, as Charix, the Raging Isle, which a spell targeting costs {2} more, and the game rightly refused the cast; it now asks [engine.Game.CastCost] first.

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
			"Toxic Deluge",
			"Treasure Nabber",
			"Trinisphere",
			"Trumpeting Carnosaur",
			"Typhoid Rats",
			"Vampire Nighthawk",
			"Vedalken Orrery",
			"Void Winnower",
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
	"Garruk's Horde", "Gravity Sphere", "Lavinia, Azorius Renegade", "Light Up the Stage", "Liliana, the Last Hope",
	"Silver Surfer, Galactus's Herald", "Suppression Field", "Trumpeting Carnosaur", "Turn to Frog",
}

// simulationExcluded are cards no deck may hold: Walking Ballista, of which only the cost is modeled, so that it is a 0/0 whatever its X,
// and Omniscience, Humility and Opalescence, which were simply left out in #198. Toxic Deluge and Void Winnower were left out then too, when the agent gave no X and blocked nothing;
// Kellogg's deck holds them since the agent chooses X and blocks (#199).
var simulationExcluded = []string{ //nolint:gochecknoglobals // a read-only fixture of the simulation
	"Walking Ballista", "Omniscience", "Humility", "Opalescence",
}

var basicLands = [...]string{ //nolint:gochecknoglobals // a read-only lookup table
	model.ColorWhite: "Plains", model.ColorBlue: "Island", model.ColorBlack: "Swamp", model.ColorRed: "Mountain", model.ColorGreen: "Forest",
}

// library returns the deck's Commander library: its spells, in order, then basic lands of the deck's colors in turn.
func (d simulatedDeck) library() []string {
	library := make([]string, 0, commanderLibrarySize)
	library = append(library, d.spells...)
	for i := 0; len(library) < commanderLibrarySize; i++ {
		library = append(library, basicLands[d.colors[i%len(d.colors)]])
	}
	return library
}

// mustSimulatedDecks returns the decks of simulatedDecks as the game takes them, each with its commander and a Commander library, and stops the test if the decks have a fault, which TestSimulatedDecks lists.
func mustSimulatedDecks(tb testing.TB) []engine.Deck {
	tb.Helper()

	if faults := checkSimulatedDecks(tb, simulatedDecks[:]); len(faults) > 0 {
		tb.Fatalf("simulatedDecks have %d faults, listed by TestSimulatedDecks: %q", len(faults), faults)
	}
	decks := make([]engine.Deck, len(simulatedDecks))
	for p, deck := range simulatedDecks {
		decks[p] = engine.Deck{Commanders: []string{deck.commander}, Library: deck.library()}
	}
	return decks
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
		violations, err := legality.Check(legality.Commander, legality.Deck{Commanders: []string{deck.commander}, Main: deck.library()}, catalog)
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

// TestSimulatedDecks checks the decks BenchmarkGame and TestSimulatedGames play, in every run, as the benchmark doesn't run in CI (#198).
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
		{"an excluded card", simulatedDeck{commander: lavinia.commander, colors: lavinia.colors, spells: []string{"Brainstorm", "Humility"}}, 1},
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

// mustNewSimulatedGame starts the Commander game of the seed between players with the decks, checked as given, whose chooser is the default one, or waits for every choice.
func mustNewSimulatedGame(tb testing.TB, seed uint64, decks []engine.Deck, waits bool, checks engine.Checks) *engine.Game {
	tb.Helper()

	cfg := engine.Config{Format: engine.FormatCommander, Seed: seed, Catalog: mustCatalog(tb), Checks: checks}
	if waits {
		cfg.Chooser = deferring{}
	}
	g, err := engine.NewGame(cfg, decks)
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
	acts               int // acts of the agent in the game
	clones             int
	cloneActs          int // acts of the agent in the clones
	answers            int // choices answered, those the chooser waited for
	casts              int
	refusedCasts       int   // casts the game refused though the agent chose them, their total cost payable as [engine.Game.CastCost] said (#134, #222)
	unpayableChoices   int   // choices of a spell the agent dropped before casting, as [engine.Game.CastCost] said it couldn't pay their total cost (#222)
	refusedAttacks     int   // declarations of attackers the game refused, which the agent then declared again without one of them or with none
	refusedBlocks      int   // declarations of blockers the game refused, as one that gives a creature with menace one blocker: the agent then blocks with none
	refusedLargerX     int   // spells and abilities the game refused with X larger than the least value, which the agent then chose again at the least
	activations        int   // abilities activated
	refusedActivations int   // activations the game refused though [engine.Action.Payable] allowed them and the agent chose them
	responses          int   // spells cast and abilities activated while the stack wasn't empty
	otherModes         int   // modes chosen past the first ones the spell or ability needs, which were the only ones chosen before #199
	largerX            int   // spells cast and abilities activated with X larger than the least value it may have
	attackers          int   // creatures declared as attackers
	attackersOnWalkers int   // of them, those attacking a planeswalker
	blockers           int   // creatures declared as blockers
	firstRefusal       error // the first of what the game refused of the agent's choices, for the report of the game; nil if it refused none
}

func (s *playStats) add(o playStats) {
	s.acts += o.acts
	s.clones += o.clones
	s.cloneActs += o.cloneActs
	s.answers += o.answers
	s.casts += o.casts
	s.refusedCasts += o.refusedCasts
	s.unpayableChoices += o.unpayableChoices
	s.refusedAttacks += o.refusedAttacks
	s.refusedBlocks += o.refusedBlocks
	s.refusedLargerX += o.refusedLargerX
	s.activations += o.activations
	s.refusedActivations += o.refusedActivations
	s.responses += o.responses
	s.otherModes += o.otherModes
	s.largerX += o.largerX
	s.attackers += o.attackers
	s.attackersOnWalkers += o.attackersOnWalkers
	s.blockers += o.blockers
	if s.firstRefusal == nil {
		s.firstRefusal = o.firstRefusal
	}
}

// simulation plays a game by its agent, and counts what was done in stats.
type simulation struct {
	agent        *agent
	stopAfter    int // the turn after which the game is left as it is
	rolloutEvery int // the game is cloned as every turn that many begins, and the clone played to the end of the turn; 0 for never
	stats        playStats
}

// newSimulation returns a simulation whose agent's choices are those of the seed.
func newSimulation(seed uint64, stopAfter, rolloutEvery int) *simulation {
	s := &simulation{stopAfter: stopAfter, rolloutEvery: rolloutEvery}
	s.agent = newAgent(seed, &s.stats)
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
// The clone's agent starts as a copy of the game's, its source of randomness included, so the game goes on as it would have without the rollout.
func (s *simulation) rollout(g *engine.Game) error {
	ahead := newSimulation(0, g.Turn(), 0)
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

// The kinds of what goes wrong in a simulated game, each the first word of its fault: the daily simulation's reporter (cmd/simulation-report) titles its issues with it.
const (
	faultPanic         = "panic"          // the play panicked; the fault holds the stack
	faultCheck         = "check"          // a check of the game told of something during the play ([engine.Checks.Report]); the fault holds the stack it was told from
	faultError         = "error"          // play returned an error
	faultUnfinished    = "unfinished"     // more than one player is still in the game at simulationTurnCap: a loop, or an engine limit
	faultRefusedAttack = "refused-attack" // the game refused a declaration of attackers the agent chose
	faultDiverged      = "diverged"       // the game with clones played ahead came to another game than without them
)

// simulationRolloutEvery is how often the simulated games of the tests are cloned and the clone played ahead, in turns, as BenchmarkGame's clones variants do.
const simulationRolloutEvery = 3

// simulationCheckEvery is how many reads from each cache and fast path TestSimulatedGames's games make for each one they check ([engine.Checks.RecomputeEvery]).
// The count begins as the game does, the reads of its opening hands included.
// A game of four players reads the cached table some 500 times for each time it computes it, so that checking each read made its games tens of times slower.
// Measured before #248, with the layer cache the one cache checked, on seeds 1000 to 1015 at GOMAXPROCS=2, checking one read in 64 had them take about twice the time they took checking none (94 s against 44 s), one in 256 1.3 to 1.5 times;
// and with the cache left stale, by dropping the call that tells it of a change where counters are put, a permanent leaves the battlefield or effects end,
// one in 16, 64 and 256 failed the same seeds: a stale table stays so read after read, until the next change the cache is told of.
const simulationCheckEvery = 64

// simulationFault is what went wrong in a simulated game: its kind, and what the test reports of it after the kind.
type simulationFault struct {
	kind   string
	detail string
}

func (f simulationFault) String() string { return f.kind + ": " + f.detail }

// simulatedRun is a play of a simulated game: the game as the play left it, what was done in it, and what its checks told, or else the panic or error that stopped the play, nil if neither.
type simulatedRun struct {
	game    *engine.Game
	stats   playStats
	stopped *simulationFault
}

// simulatedGame is the game of a seed played twice by the agent, in a game that waits for each choice: alone, and with a clone played ahead every simulationRolloutEvery turns.
type simulatedGame struct {
	alone, withClones simulatedRun
}

// playSimulatedGame plays the game of the seed between players with the decks, alone and then with clones, checking one read in checkEvery from each cache and fast path
// ([engine.Checks.RecomputeEvery]), and the cards' data as their abilities create it, of which a game that doesn't check it leaves out what can't be created without a word ([engine.Checks.Cards]);
// the game with clones isn't played if the game alone was stopped.
// What a check tells is the fault of the play, of kind check, with the stack it was told from, logged as it is told; the game goes on as it would unchecked (#248).
func playSimulatedGame(tb testing.TB, seed uint64, decks []engine.Deck, checkEvery int) simulatedGame {
	tb.Helper()

	run := func(variant string, rolloutEvery int) simulatedRun {
		var g *engine.Game
		s := newSimulation(seed, simulationTurnCap, rolloutEvery)
		stopped := checkedPlay(tb, variant, checkEvery, func(checks engine.Checks) error {
			g = mustNewSimulatedGame(tb, seed, decks, true, checks)
			return s.play(g)
		})
		return simulatedRun{game: g, stats: s.stats, stopped: stopped}
	}
	game := simulatedGame{alone: run("alone", 0)}
	if game.alone.stopped == nil {
		game.withClones = run(fmt.Sprintf("with a clone every %d turns", simulationRolloutEvery), simulationRolloutEvery)
	}
	return game
}

// checkedPlay plays the game variant, which play starts with the checks it is given and plays: the cards' data checked as their abilities create it, and one read in checkEvery
// from each cache and fast path ([engine.Checks.RecomputeEvery]); and returns what stopped it, what the checks told first, as a fault of kind check, ahead of a panic or an error after it,
// nil if the play went to its end with nothing told.
func checkedPlay(tb testing.TB, variant string, checkEvery int, play func(engine.Checks) error) *simulationFault {
	tb.Helper()

	told := &finding{tb: tb}
	checks := engine.Checks{Cards: true, RecomputeEvery: checkEvery, Report: told.report}
	return told.stoppedBy(variant, played(variant, func() error { return play(checks) }))
}

// finding is what the checks of a simulated game tell ([engine.Checks.Report]): the first, with the stack it was told from, which the test's log shows as it is told,
// so that a game that hangs after it doesn't lose it. What they tell after it is dropped, as the game goes on as it would unchecked.
// Its report is safe for the clones of the game, which share it.
type finding struct {
	tb    testing.TB
	mu    sync.Mutex
	err   error
	stack []byte
}

// report keeps the first of what the checks tell, with its stack, and logs it, the stack first.
func (f *finding) report(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return
	}
	f.err, f.stack = err, debug.Stack()
	f.tb.Logf("%s\na check of the game told: %v", bytes.TrimSuffix(f.stack, []byte("\n")), err) // the error last, which the end of the log the daily simulation's issues give keeps
}

// stoppedBy returns what stopped the play of the game variant, which stopped, if it did, as the stop says: what the checks told, as a fault of kind check, if they told of something,
// as a panic or an error after it most likely follows from it; the stop otherwise. What the checks tell after it is called is not in what it returns.
func (f *finding) stoppedBy(variant string, stopped *simulationFault) *simulationFault {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err == nil {
		return stopped
	}
	return &simulationFault{kind: faultCheck, detail: fmt.Sprintf("playing the game %s: %v\n%s", variant, f.err, f.stack)}
}

// played runs the play of the game, and returns what stopped it: a panic, recovered and reported with its stack, or the error the play returned; nil if it went to its end.
func played(variant string, play func() error) (stopped *simulationFault) {
	defer func() {
		if r := recover(); r != nil {
			stopped = &simulationFault{kind: faultPanic, detail: fmt.Sprintf("playing the game %s: %v\n%s", variant, r, debug.Stack())}
		}
	}()
	if err := play(); err != nil {
		return &simulationFault{kind: faultError, detail: fmt.Sprintf("playing the game %s: %v", variant, err)}
	}
	return nil
}

// recovered returns the faults of the simulation of a seed, or the panic that stopped it out of the play of its game, as in setting the game up or judging it,
// recovered and reported with its stack, so that a panic fails the seed and not the run of every seed.
func recovered(simulate func() []simulationFault) (faults []simulationFault) {
	defer func() {
		if r := recover(); r != nil {
			faults = []simulationFault{{kind: faultPanic, detail: fmt.Sprintf("simulating the game: %v\n%s", r, debug.Stack())}}
		}
	}()
	return simulate()
}

// faults returns what went wrong in the game: what stopped a play, the game alone's first, the other then left unjudged;
// otherwise a game alone that didn't come to its end, a declaration of attackers refused in either play, and a game with clones that came to another game than alone.
// Menace refuses declarations of blockers, which the agent then makes with none: only a refused declaration of attackers is a fault.
func (sg simulatedGame) faults() []simulationFault {
	for _, run := range []simulatedRun{sg.alone, sg.withClones} {
		if run.stopped != nil {
			return []simulationFault{*run.stopped}
		}
	}
	var faults []simulationFault
	if g := sg.alone.game; alive(g) > 1 {
		faults = append(faults, simulationFault{kind: faultUnfinished, detail: fmt.Sprintf("%d players are still in the game alone on turn %d, want it to have come to an end", alive(g), g.Turn())})
	}
	if alone, clones := sg.alone.stats, sg.withClones.stats; alone.refusedAttacks != 0 || clones.refusedAttacks != 0 {
		faults = append(faults, simulationFault{kind: faultRefusedAttack, detail: fmt.Sprintf("declarations of attackers refused = %d alone and %d with clones, want none, the first refusal being %v",
			alone.refusedAttacks, clones.refusedAttacks, cmp.Or(alone.firstRefusal, clones.firstRefusal))})
	}
	if got, want := sg.withClones.game.Fingerprint(), sg.alone.game.Fingerprint(); got != want {
		faults = append(faults, simulationFault{kind: faultDiverged, detail: fmt.Sprintf("the game with clones played ahead came to another game than alone on turn %d\n%s\nwant\n%s", sg.withClones.game.Turn(), got, want)})
	}
	return faults
}

// logFirstRefusals logs the first of what the game refused of the agent's choices in each play, which isn't a fault (see playStats.refusedCasts) but a lead.
func logFirstRefusals(tb testing.TB, game simulatedGame) {
	tb.Helper()

	if err := game.alone.stats.firstRefusal; err != nil {
		tb.Logf("alone, the game refused: %v", err)
	}
	if err := game.withClones.stats.firstRefusal; err != nil {
		tb.Logf("with clones, the game refused: %v", err)
	}
}

// The agent's policy, in percent: how likely it is to act when it may, and to send a creature to combat (#199).
const (
	actAtSorcerySpeed  = 85 // in its main phase with the stack empty; it passes otherwise, keeping its mana for the other players' turns
	actInResponse      = 50 // when the top of the stack is another player's spell or ability
	actAtInstantSpeed  = 15 // at any other time it has priority
	attackChance       = 80 // for each creature that can attack; one that doesn't stays back to block
	attackWalkerChance = 35 // for an attacker, when an opponent controls a planeswalker: to attack one of them rather than a player
	blockChance        = 50 // for each block the creature it would block with is still free for
)

// chooseTries is how many times the agent makes the choices of a spell before it gives it up, when it can't pay the total cost of what it chose (#222).
const chooseTries = 3

// agentStream is the stream of the agent's source of randomness: any fixed one will do, the seed alone picks the game.
const agentStream = 199

// agent plays every player's turns by a seeded policy, so that the game of a seed is the same each time: it plays a land, then, as likely as the policy says, casts a spell or activates an ability
// it can pay for, chosen at random, at sorcery or at instant speed, with modes, X and targets chosen at random, targeting what isn't the player's where it can, each ability at most once a turn;
// it attacks with most of its creatures that can attack ([engine.Game.CanAttack]), at the opponent with the least life or at a planeswalker, and blocks with some of its creatures.
// It keeps what it saw of the turn and its source of randomness, so a clone of the game needs a copy of it.
type agent struct {
	turn      int
	failed    map[playable]bool // what the game refused since the step began, or that had no legal choice
	activated map[playable]bool // the abilities activated this turn, each once at most, so that the turn comes to its end
	step      engine.Step
	src       rand.PCG
	rng       *rand.Rand // reads src
	stats     *playStats
}

// playable is a card to play or cast, whose ability is -1, or an ability of a permanent to activate.
type playable struct {
	object  engine.ObjectID
	ability int
}

// newAgent returns an agent whose choices are those of the seed, which counts what it does in stats.
func newAgent(seed uint64, stats *playStats) *agent {
	a := &agent{src: *rand.NewPCG(seed, agentStream), stats: stats}
	a.rng = rand.New(&a.src)
	return a
}

// copyFrom has the agent be as the other is, for the clone of the game the other plays.
func (a *agent) copyFrom(o *agent) {
	a.turn, a.failed, a.activated, a.step = o.turn, maps.Clone(o.failed), maps.Clone(o.activated), o.step
	a.src = o.src
}

// beginTurn clears what the agent noted of the turn before, as a turn has just begun, and reports whether one has.
func (a *agent) beginTurn(g *engine.Game) bool {
	if g.Turn() == a.turn {
		return false
	}
	a.turn, a.failed, a.activated = g.Turn(), map[playable]bool{}, map[playable]bool{}
	return true
}

// refused counts in n what the game refused of the agent's choices, and keeps the error of the first refusal of all.
func (a *agent) refused(n *int, err error) {
	*n++
	if a.stats.firstRefusal == nil {
		a.stats.firstRefusal = err
	}
}

// act does what the player the game waits for does next, and reports whether there was one.
func (a *agent) act(g *engine.Game) bool {
	if p, ok := g.DeclaringPlayer(); ok {
		if g.Step() == engine.StepDeclareAttackers {
			return a.declareAttackers(g, p)
		}
		return a.declareBlockers(g, p)
	}
	p, ok := g.PriorityPlayer()
	if !ok {
		return false
	}
	if a.step != g.Step() {
		a.step, a.failed = g.Step(), map[playable]bool{}
	}
	if a.rng.IntN(100) < a.eagerness(g, p) && a.playOrCastOrActivate(g, p) {
		return true
	}
	g.PassPriority()
	return true
}

// declareAttackers declares attacks with most creatures the player controls that can attack, as [engine.Game.CanAttack] says, and have power,
// each at the opponent with the least life or at one of their opponents' planeswalkers, and reports whether a declaration was made. There is an opponent: the game is over otherwise.
// A declaration the game refuses is made again without each of the attackers in turn, and without any if none will do.
func (a *agent) declareAttackers(g *engine.Game, p engine.PlayerID) bool {
	var opponents []engine.PlayerID
	var walkers []engine.Attack // the opponents' planeswalkers, as attacks on them
	for q := range engine.PlayerID(g.PlayerCount()) {
		if q == p || g.HasLost(q) {
			continue
		}
		opponents = append(opponents, q)
		for _, id := range g.Permanents(q) {
			if o, _ := g.Object(id); o.Types.Has(engine.CardTypePlaneswalker) {
				walkers = append(walkers, engine.Attack{Defender: q, Planeswalker: id})
			}
		}
	}
	target := slices.MinFunc(opponents, func(x, y engine.PlayerID) int { return g.Life(x) - g.Life(y) })
	var attacks []engine.Attack
	for _, id := range g.Permanents(p) {
		if !g.CanAttack(id) || g.Power(id) <= 0 || a.rng.IntN(100) >= attackChance {
			continue
		}
		attack := engine.Attack{Defender: target}
		if len(walkers) > 0 && a.rng.IntN(100) < attackWalkerChance {
			attack = walkers[a.rng.IntN(len(walkers))]
		}
		attack.Attacker = id
		attacks = append(attacks, attack)
	}
	err := g.DeclareAttackers(p, attacks)
	if err == nil {
		a.attacked(attacks)
		return true
	}
	a.refused(&a.stats.refusedAttacks, err)
	for i := range attacks {
		without := slices.Delete(slices.Clone(attacks), i, i+1)
		if g.DeclareAttackers(p, without) == nil {
			a.attacked(without)
			return true
		}
	}
	return g.DeclareAttackers(p, nil) == nil
}

// attacked counts the attackers declared, and those of them that attack a planeswalker.
func (a *agent) attacked(attacks []engine.Attack) {
	a.stats.attackers += len(attacks)
	a.stats.attackersOnWalkers += len(slices.DeleteFunc(slices.Clone(attacks), func(at engine.Attack) bool { return at.Planeswalker == 0 }))
}

// declareBlockers declares some of the blocks the player may, each creature blocking once at most, and reports whether a declaration was made.
// A declaration that gives an attacker too few blockers, as one with menace, is refused, and the player blocks nothing.
func (a *agent) declareBlockers(g *engine.Game, p engine.PlayerID) bool {
	possible := g.BlockOptions(p)
	var blocks []engine.Block
	for _, i := range a.rng.Perm(len(possible)) {
		b := possible[i]
		if a.rng.IntN(100) < blockChance && !slices.ContainsFunc(blocks, func(o engine.Block) bool { return o.Blocker == b.Blocker }) {
			blocks = append(blocks, b)
		}
	}
	if err := g.DeclareBlockers(p, blocks); err != nil {
		a.refused(&a.stats.refusedBlocks, err)
		return g.DeclareBlockers(p, nil) == nil
	}
	a.stats.blockers += len(blocks)
	return true
}

// eagerness returns how likely player p is to act now, in percent.
func (a *agent) eagerness(g *engine.Game, p engine.PlayerID) int {
	stack := g.Stack()
	main := g.Step() == engine.StepPrecombatMain || g.Step() == engine.StepPostcombatMain
	switch {
	case main && g.ActivePlayer() == p && len(stack) == 0:
		return actAtSorcerySpeed
	case len(stack) > 0:
		if c, ok := g.Controller(stack[len(stack)-1]); ok && c != p {
			return actInResponse
		}
	}
	return actAtInstantSpeed
}

// playOrCastOrActivate has the player play a land, or else cast a spell or activate an ability they can pay for, chosen at random, and reports whether one was.
func (a *agent) playOrCastOrActivate(g *engine.Game, p engine.PlayerID) bool {
	actions := g.Actions(p)
	for _, act := range actions {
		if key := (playable{act.Object, -1}); act.Kind == engine.ActionKindPlayLand && !a.failed[key] {
			if _, err := g.PlayLandAs(p, act.Object, act.Way.Form); err == nil {
				return true
			}
			a.failed[key] = true
		}
	}
	actions = slices.DeleteFunc(actions, func(act engine.Action) bool {
		key := playable{act.Object, -1}
		if act.Kind == engine.ActionKindActivate {
			key.ability = act.Ability
		}
		return act.Kind == engine.ActionKindPass || act.Kind == engine.ActionKindPlayLand || !act.Payable || a.failed[key] || a.activated[key]
	})
	responding := len(g.Stack()) > 0
	for _, i := range a.rng.Perm(len(actions)) {
		act := actions[i]
		var done bool
		if act.Kind == engine.ActionKindActivate {
			done = a.activate(g, p, act)
		} else {
			done = a.cast(g, p, act)
		}
		if done {
			if responding {
				a.stats.responses++
			}
			return true
		}
	}
	return false
}

// activate has the player activate the ability as the action says, at most once a turn, and reports whether it was activated.
func (a *agent) activate(g *engine.Game, p engine.PlayerID, act engine.Action) bool {
	options := func(choices engine.CastChoices) engine.Options {
		return g.ActivationOptions(p, act.Object, act.Ability, choices)
	}
	activate := func(choices engine.CastChoices) error { return g.ActivateAbility(p, act.Object, act.Ability, choices) }
	done, err := a.put(g, p, act, options, func(engine.CastChoices) bool { return true }, activate) // no activation cost reads the targets (#222)
	if done {
		a.activated[playable{act.Object, act.Ability}] = true
		a.stats.activations++
	}
	if err != nil {
		a.refused(&a.stats.refusedActivations, err)
	}
	return done
}

// cast has the player cast the card as the action says, and reports whether it was cast.
func (a *agent) cast(g *engine.Game, p engine.PlayerID, act engine.Action) bool {
	cast := g.CastSpell
	if slices.Contains(g.CommandZone(p), act.Object) {
		cast = g.CastCommander
	}
	options := func(choices engine.CastChoices) engine.Options { return g.CastOptions(p, act.Object, choices) }
	payable := func(choices engine.CastChoices) bool {
		total, err := g.CastCost(p, act.Object, choices)
		return err != nil || total.Payable // a refusal is the cast's to return, and is counted
	}
	done, err := a.put(g, p, act, options, payable, func(choices engine.CastChoices) error { return cast(p, act.Object, choices) })
	if done {
		a.stats.casts++
	}
	if err != nil {
		a.refused(&a.stats.refusedCasts, err)
	}
	return done
}

// put has the player put the spell or ability of the action on the stack by do, with the choices made among its options, and reports whether it was put there,
// or else the error of the game's refusal, rather than there being no legal choice. Its X, if its cost has one, is chosen at random up to half the permanents the player controls
// above its least value; an X the game refuses, as one the player can't pay, is tried again at its least value.
// Choices whose total cost the player can't pay, as payable tells before do, are made again: at the least X, then avoiding their targets where there are others, chooseTries times in all,
// after which the player gives the action up, which the game didn't refuse (#222).
func (a *agent) put(g *engine.Game, p engine.PlayerID, act engine.Action, options func(engine.CastChoices) engine.Options, payable func(engine.CastChoices) bool, do func(engine.CastChoices) error) (done bool, refusal error) {
	key := playable{act.Object, -1}
	paid := 1             // the object of a spell's additional cost, if it has one
	var xs engine.XValues // every value: only a spell's X is limited by the rules about casting
	if act.Kind == engine.ActionKindActivate {
		key.ability, paid = act.Ability, act.Cost.SacrificeN.N
		if act.Cost.TapUntapped != nil {
			paid = 1
		}
	} else {
		xs = act.X
	}
	least := xs.Min()
	x := least
	if act.Cost.HasX() {
		if larger := least + a.rng.IntN(len(g.Permanents(p))/2+1); xs.Has(larger) {
			x = larger
		}
	}
	avoid := map[engine.Target]bool{} // the targets of choices the player couldn't pay for
	for tries := 0; ; {
		choices := engine.CastChoices{X: x}
		if act.Kind == engine.ActionKindCast {
			choices.Proposal = act.Proposal
		}
		o := options(choices)
		if act.Kind == engine.ActionKindCast {
			paid = min(len(o.Paid), paid)
		}
		other, ok := a.choose(g, p, o, paid, avoid, &choices)
		if !ok {
			a.failed[key] = true
			return false, nil
		}
		if !payable(choices) {
			a.stats.unpayableChoices++
			if tries++; tries == chooseTries {
				a.failed[key] = true
				return false, nil
			}
			if x != least {
				x = least
				continue
			}
			for _, ts := range choices.Targets {
				for _, t := range ts {
					avoid[t] = true
				}
			}
			continue
		}
		if err := do(choices); err != nil {
			if x != least {
				a.stats.refusedLargerX++
				x = least
				continue
			}
			a.failed[key] = true
			return false, err
		}
		a.stats.otherModes += other
		if x != least {
			a.stats.largerX++
		}
		return true, nil
	}
}

// choose chooses among the options of a spell or ability: as many modes as it needs or more, at random, for each target candidates at random, those that aren't the player's where there are any,
// of those the ones not to avoid where there are any, and paid of what its cost names, at random. It reports whether there is a legal choice, and how many of the modes chosen are past the first ones it needs.
func (a *agent) choose(g *engine.Game, p engine.PlayerID, options engine.Options, paid int, avoid map[engine.Target]bool, choices *engine.CastChoices) (other int, ok bool) {
	need := max(options.Least, 1)
	if len(options.Modes) < need || len(options.Paid) < paid {
		return 0, false
	}
	modes := options.Modes[:1]
	if len(options.Modes) > 1 || options.Modes[0].Text != "" {
		most := min(max(options.Most, need), len(options.Modes))
		picked := a.rng.Perm(len(options.Modes))[:need+a.rng.IntN(most-need+1)]
		slices.Sort(picked) // in the order printed
		modes = make([]engine.ModeOption, len(picked))
		for i, j := range picked {
			modes[i] = options.Modes[j]
			choices.Modes = append(choices.Modes, options.Modes[j].Mode)
			if j >= need {
				other++
			}
		}
	}
	for _, m := range modes {
		for _, t := range m.Targets {
			candidates := slices.Clone(t.Candidates)
			a.rng.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
			slices.SortStableFunc(candidates, func(x, y engine.Target) int { // the ones to avoid last
				switch {
				case avoid[x] == avoid[y]:
					return 0
				case avoid[x]:
					return 1
				}
				return -1
			})
			var targets []engine.Target
			for _, c := range candidates {
				if len(targets) < min(max(t.Least, 1), t.Most) && !a.mine(g, p, c) {
					targets = append(targets, c)
				}
			}
			for _, c := range candidates {
				if len(targets) < t.Least && !slices.Contains(targets, c) {
					targets = append(targets, c)
				}
			}
			choices.Targets = append(choices.Targets, targets)
		}
	}
	for _, i := range a.rng.Perm(len(options.Paid))[:paid] {
		choices.Paid = append(choices.Paid, options.Paid[i])
	}
	return other, true
}

// mine reports whether the target is the player or what they control.
func (a *agent) mine(g *engine.Game, p engine.PlayerID, t engine.Target) bool {
	if t.Object == 0 {
		return t.Player == p
	}
	c, ok := g.Controller(t.Object)
	return ok && c == p
}

// regressionDecks are the decks of TestSimulatedGameComesToItsEnd, the regression game: two 40-card decks spelled out card by card, of their own, so that only a change to how cards are played or to the agent's policy changes the game,
// not a deliberate edit of BenchmarkGame's decks (simulatedDecks). Their cards are plain ones the engine plays whole, and among them creatures to attack and block with,
// abilities to activate (Myr Galvanizer's, the equip abilities, Drana's), removal, and a way to lose life other than combat damage (Exsanguinate).
var regressionDecks = [...]engine.Deck{ //nolint:gochecknoglobals // a read-only fixture of the regression game
	{
		Commanders: []string{"Thalia, Guardian of Thraben"},
		Library: []string{
			"Arcane Signet", "Colossus Hammer", "Darksteel Myr", "Darksteel Myr", "Fellwar Stone", "Glorious Anthem", "Myr Galvanizer", "Path to Exile",
			"Path to Exile", "Porcelain Legionnaire", "Porcelain Legionnaire", "Serra Angel", "Serra Angel", "Serra Angel", "Sol Ring", "Swiftfoot Boots",
			"Swords to Plowshares", "Swords to Plowshares", "Thought Vessel", "Vengeful Townsfolk", "Vengeful Townsfolk", "Youthful Knight", "Youthful Knight", "Youthful Knight",
			"Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains",
			"Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains",
		},
	},
	{
		Commanders: []string{"Drana, Kalastria Bloodchief"},
		Library: []string{
			"Arcane Signet", "Colossus Hammer", "Darksteel Myr", "Darksteel Myr", "Dauthi Horror", "Dauthi Horror", "Demonic Tutor", "Diabolic Edict",
			"Exsanguinate", "Fellwar Stone", "Heartless Act", "Heartless Act", "Lightning Greaves", "Myr Galvanizer", "Phyrexian Arena", "Sol Ring",
			"Thought Vessel", "Typhoid Rats", "Typhoid Rats", "Vampire Nighthawk", "Vampire Nighthawk", "Vampire Nighthawk", "Zulaport Cutthroat", "Zulaport Cutthroat",
			"Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp",
			"Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp",
		},
	},
}

// TestRegressionDecksArePlayedWhole checks that the engine plays every card of the regression game whole, so that the game doesn't lean on a card played only in part.
func TestRegressionDecksArePlayedWhole(t *testing.T) {
	t.Parallel()

	catalog := mustCatalog(t)
	for _, deck := range regressionDecks {
		for _, name := range slices.Concat(deck.Commanders, deck.Library) {
			if missing := catalog.Missing(name); len(missing) > 0 {
				t.Errorf("Missing(%q) = %q, want the card played whole", name, missing)
			}
		}
	}
}

// TestSimulatedGameComesToItsEnd plays the regression game to its end: a seeded game between regressionDecks, the same game with and without clones played ahead, in a game that waits for each choice (#106).
// The game checks the layer cache on each read, which is slow, so it is a small one, of two players with 40-card decks, as it is the one whole game whose clones are compared with it in every run.
// The game changes when how its cards are played or the agent's policy changes, which is what it is there to show, but not when BenchmarkGame's decks do.
// Its seed is 23: of seeds 0 to 30, the game of 23 is one of the fastest (1.7 s on a developer's machine) whose game without clones casts, activates, attacks and blocks, several times each,
// and is won by damage, and whose declarations of attackers the game accepts; what the agent chooses of the rest is checked by the tests of the agent,
// from positions that fix it: responses, modes past the first, attacks on a planeswalker (#199).
func TestSimulatedGameComesToItsEnd(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("plays whole games, which takes seconds")
	}

	const seed = 23 // a game that casts, activates, attacks and blocks and is won by damage
	game := playSimulatedGame(t, seed, regressionDecks[:], 1)
	logFirstRefusals(t, game)
	faults := game.faults()
	for _, f := range faults {
		t.Error(f)
	}
	if len(faults) > 0 {
		t.FailNow() // what follows reads a game played to its end
	}

	g, own, stats := game.withClones.game, game.alone.stats, game.withClones.stats
	if _, won := g.Winner(); !won {
		t.Errorf("the game ended in a draw, want a winner")
	}
	if !lostByDamage(g) {
		t.Errorf("no player has lost with no life left, want the game to be won by damage, not by decking")
	}
	// The game itself, without its clones, casts, activates, attacks and blocks (#199).
	for _, kind := range []struct {
		name string
		n    int
	}{
		{"casts", own.casts},
		{"activations", own.activations},
		{"attackers", own.attackers},
		{"blockers", own.blockers},
	} {
		if kind.n == 0 {
			t.Errorf("the game without clones played no %s, want some", kind.name)
		}
	}
	if stats.clones == 0 || stats.cloneActs == 0 {
		t.Errorf("played %d clones for %d acts, want some", stats.clones, stats.cloneActs)
	}
	if stats.answers == 0 {
		t.Errorf("answered %d choices, want the game to have waited for some", stats.answers)
	}
}

// TestSimulatedGames plays BenchmarkGame's games of other seeds, as many as MTG_SIMULATION_SEEDS says from the seed MTG_SIMULATION_FIRST_SEED (0 if unset), each in a subtest named after its seed,
// and fails a seed whose game has a fault: four players with simulatedDecks, the game played alone and with clones, checked as the regression game is (see simulatedGame.faults),
// but for its caches and fast paths, of which it checks one read in simulationCheckEvery.
// It is skipped unless MTG_SIMULATION_SEEDS is set: random seeds find faults that have nothing to do with the change at hand, so they are played by the daily simulation
// (.github/workflows/simulation.yml), whose reporter (cmd/simulation-report) opens an issue per fault, titled by its kind. What the games did over all seeds is logged.
// docs/testing.md says how to play the game of a seed again, and the reporter's issues say it of the seeds they name.
func TestSimulatedGames(t *testing.T) {
	t.Parallel()

	n, first, err := simulationSeeds(os.Getenv("MTG_SIMULATION_SEEDS"), os.Getenv("MTG_SIMULATION_FIRST_SEED"))
	if err != nil {
		t.Fatalf("reading the variables of the simulation: %v", err)
	}
	if n == 0 || testing.Short() {
		t.Skip("plays whole games of random seeds, which the daily simulation does: set MTG_SIMULATION_SEEDS to play them")
	}

	decks := mustSimulatedDecks(t)
	var mu sync.Mutex
	var total playStats
	t.Cleanup(func() { // after the games of every seed
		t.Logf("over %d games without clones: %d casts, %d activations, %d attackers, %d blockers; %d casts refused, %d choices of spells dropped as unpayable",
			n, total.casts, total.activations, total.attackers, total.blockers, total.refusedCasts, total.unpayableChoices)
	})
	for seed := first; seed < first+n; seed++ {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) {
			t.Parallel()

			faults := recovered(func() []simulationFault {
				game := playSimulatedGame(t, seed, decks, simulationCheckEvery)
				logFirstRefusals(t, game)
				mu.Lock()
				total.add(game.alone.stats)
				mu.Unlock()
				return game.faults()
			})
			for _, f := range faults {
				t.Error(f)
			}
		})
	}
}

// simulationSeeds reads the variables of the daily simulation: how many games it plays, none if unset, and the seed of the first, 0 if unset;
// set, they must name at least one game, and no seed past the last one.
func simulationSeeds(seeds, first string) (n, from uint64, err error) {
	if seeds == "" {
		return 0, 0, nil
	}
	if n, err = strconv.ParseUint(seeds, 10, 64); err != nil {
		return 0, 0, fmt.Errorf("MTG_SIMULATION_SEEDS: %w", err)
	}
	if n == 0 {
		return 0, 0, errors.New("MTG_SIMULATION_SEEDS is 0, want at least one game")
	}
	if first != "" {
		if from, err = strconv.ParseUint(first, 10, 64); err != nil {
			return 0, 0, fmt.Errorf("MTG_SIMULATION_FIRST_SEED: %w", err)
		}
	}
	if n > math.MaxUint64-from {
		return 0, 0, fmt.Errorf("MTG_SIMULATION_FIRST_SEED %d leaves fewer than MTG_SIMULATION_SEEDS %d seeds up to the last one", from, n)
	}
	return n, from, nil
}

// agentSeeds is how many seeds the tests of the agent's chances play a position under: each from a clone of the position, so that only the agent's choices differ.
const agentSeeds = 40

// agentStart returns the start of a four-player game on turn 5, player 0's, as the step begins, each player at 20 life with Islands to draw and an empty hand,
// with the permanents on the battlefield: each under its owner's control since their turn began, so none is summoning sick.
func agentStart(step engine.Step, battlefield ...engine.Permanent) engine.Start {
	players := make([]engine.PlayerStart, 4)
	for p := range players {
		players[p] = engine.PlayerStart{Life: 20, Library: []string{"Island", "Island", "Island", "Island", "Island"}}
	}
	return engine.Start{Turn: 5, Active: 0, Step: step, Players: players, Battlefield: battlefield}
}

// agentGame starts the game at the start, with every check.
func agentGame(t *testing.T, s engine.Start) *engine.Game {
	t.Helper()

	return mustStartAt(t, engine.Config{}, s)
}

// owned returns the permanents of the cards, owned by player p, who controls them.
func owned(p engine.PlayerID, names ...string) []engine.Permanent {
	permanents := make([]engine.Permanent, len(names))
	for i, name := range names {
		permanents[i] = engine.Permanent{Card: name, Owner: p, EnteredUnder: p}
	}
	return permanents
}

// times returns the name n times.
func times(n int, name string) []string { return slices.Repeat([]string{name}, n) }

// castAction returns the action of player 0 that casts the card of their hand with the name, and stops the test unless it is payable.
func castAction(t *testing.T, g *engine.Game, name string) engine.Action {
	t.Helper()

	for _, act := range g.Actions(0) {
		if o, _ := g.Object(act.Object); act.Kind == engine.ActionKindCast && o.Name == name && act.Payable {
			return act
		}
	}
	t.Fatalf("Actions(0) = %+v, want a cast of %s that is payable", g.Actions(0), name)
	return engine.Action{}
}

// playTurn has the agent of the seed play the game to the end of its turn, and returns what it did.
func playTurn(t *testing.T, g *engine.Game, seed uint64) playStats {
	t.Helper()

	s := newSimulation(seed, g.Turn(), 0)
	if err := s.play(g); err != nil {
		t.Fatalf("seed %d: play() returned unexpected error: %v", seed, err)
	}
	return s.stats
}

// TestAgentRespondsToAnotherPlayersSpell checks that player 1, who has priority with another player's Grizzly Bears on the stack and holds a Counterspell they can pay for, responds
// far more often than the one in so many times they would act at any other time they have priority (actAtInstantSpeed), as the policy has it (#199):
// the turn played on from there gives them that one chance to respond.
func TestAgentRespondsToAnotherPlayersSpell(t *testing.T) {
	t.Parallel()

	s := agentStart(engine.StepPrecombatMain, slices.Concat(owned(0, "Forest", "Forest"), owned(1, "Island", "Island"))...)
	s.Players[0].Hand = []string{"Grizzly Bears"}
	s.Players[1].Hand = []string{"Counterspell"}
	g := agentGame(t, s)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	g.PassPriority()
	if p, ok := g.PriorityPlayer(); !ok || p != 1 {
		t.Fatalf("PriorityPlayer() = %d, %t, want player 1 with priority", p, ok)
	}

	responded := 0
	for seed := range uint64(agentSeeds) {
		responded += playTurn(t, g.Clone(), seed).responses
	}
	if responded <= agentSeeds/4 {
		t.Errorf("responses of the agent over %d seeds = %d, want more than a quarter of them", agentSeeds, responded)
	}
}

// TestAgentChoosesModesPastTheFirst checks that player 0, who holds Archmage's Charm and three Islands with no spell to counter on the stack, chooses its second mode, Target player draws two cards, in some games,
// and its third, to gain control of a permanent with mana value 1 or less, in others, and that the game accepts what it chooses (#199).
func TestAgentChoosesModesPastTheFirst(t *testing.T) {
	t.Parallel()

	s := agentStart(engine.StepPrecombatMain, slices.Concat(owned(0, times(3, "Island")...), owned(1, "Llanowar Elves"))...)
	s.Players[0].Hand = []string{"Archmage's Charm"}
	g := agentGame(t, s)

	var total playStats
	for seed := range uint64(agentSeeds) {
		total.add(playTurn(t, g.Clone(), seed))
	}
	if total.casts == 0 || total.refusedCasts != 0 {
		t.Errorf("casts over %d seeds = %d with %d refused, want some cast and none refused, refusing %v", agentSeeds, total.casts, total.refusedCasts, total.firstRefusal)
	}
	if total.otherModes == 0 {
		t.Errorf("modes past the first over %d seeds = %d, want some", agentSeeds, total.otherModes)
	}
}

// TestAgentChoosesTargetsItCanPayFor checks that player 0, who casts Diplomatic Relations with three lands, listed payable at {2}{G}, targets another creature of player 1
// rather than Charix, the Raging Isle, at which it would cost {4}{G}, and gives the cast up, with no refusal of the game counted, when Charix is the only one (#222).
// The agent casts it once for each seed, as a turn played on would cast it again in each step.
func TestAgentChoosesTargetsItCanPayFor(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		bears     bool // whether player 1 controls a creature besides Charix
		wantCasts int
		// The choices dropped as unpayable: at Charix, at most one a seed when the next targets the other creature, and every try when Charix is alone.
		leastUnpayable, mostUnpayable int
	}{
		{name: "another_creature", bears: true, wantCasts: agentSeeds, leastUnpayable: 1, mostUnpayable: agentSeeds},
		{name: "Charix_alone", wantCasts: 0, leastUnpayable: agentSeeds * chooseTries, mostUnpayable: agentSeeds * chooseTries},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			battlefield := slices.Concat(owned(0, "Grizzly Bears", "Forest", "Mountain", "Mountain"), owned(1, "Charix, the Raging Isle"))
			if tc.bears {
				battlefield = append(battlefield, owned(1, "Grizzly Bears")...)
			}
			s := agentStart(engine.StepPrecombatMain, battlefield...)
			s.Players[0].Hand = []string{"Diplomatic Relations"}
			g := agentGame(t, s)
			cast := castAction(t, g, "Diplomatic Relations")

			var total playStats
			for seed := range uint64(agentSeeds) {
				var stats playStats
				a, c := newAgent(seed, &stats), g.Clone()
				a.beginTurn(c) // what the game refuses is noted for the turn
				a.cast(c, 0, cast)
				total.add(stats)
			}
			if total.casts != tc.wantCasts || total.refusedCasts != 0 {
				t.Errorf("casts over %d seeds = %d with %d refused, want %d and none refused, refusing %v", agentSeeds, total.casts, total.refusedCasts, tc.wantCasts, total.firstRefusal)
			}
			if n := total.unpayableChoices; n < tc.leastUnpayable || n > tc.mostUnpayable {
				t.Errorf("choices dropped as unpayable over %d seeds = %d, want %d to %d", agentSeeds, n, tc.leastUnpayable, tc.mostUnpayable)
			}
		})
	}
}

// TestAgentMakesAsManyChoicesWhateverTheX checks that player 0, who casts Shatterskull Smashing, {X}{R}{R}, with two Mountains and six creatures at Charix, the Raging Isle, the only creature of player 1,
// at which it costs {2} more whatever X, drops chooseTries choices in each game, the X it chose first counted among them, and casts nothing (#222).
// The agent casts it once for each seed, as a turn played on would cast it again in each main phase.
func TestAgentMakesAsManyChoicesWhateverTheX(t *testing.T) {
	t.Parallel()

	s := agentStart(engine.StepPrecombatMain, slices.Concat(owned(0, times(6, "Grizzly Bears")...), owned(0, "Mountain", "Mountain"), owned(1, "Charix, the Raging Isle"))...)
	s.Players[0].Hand = []string{"Shatterskull Smashing"}
	g := agentGame(t, s)
	cast := castAction(t, g, "Shatterskull Smashing")

	var total playStats
	for seed := range uint64(agentSeeds) {
		var stats playStats
		a, c := newAgent(seed, &stats), g.Clone()
		a.beginTurn(c)
		a.cast(c, 0, cast)
		total.add(stats)
	}
	if total.casts != 0 || total.refusedCasts != 0 || total.unpayableChoices != agentSeeds*chooseTries {
		t.Errorf("over %d seeds: casts = %d, refused = %d, choices dropped as unpayable = %d; want none cast, none refused and %d dropped",
			agentSeeds, total.casts, total.refusedCasts, total.unpayableChoices, agentSeeds*chooseTries)
	}
}

// TestAgentChoosesALargerX checks that player 0, who has Toxic Deluge in hand with three Swamps and six creatures, casts it with an X above 0 in some games, and that the game accepts it (#199).
func TestAgentChoosesALargerX(t *testing.T) {
	t.Parallel()

	s := agentStart(engine.StepPrecombatMain, owned(0, slices.Concat(times(6, "Grizzly Bears"), times(3, "Swamp"))...)...)
	s.Players[0].Hand = []string{"Toxic Deluge"}
	g := agentGame(t, s)

	var total playStats
	for seed := range uint64(agentSeeds) {
		total.add(playTurn(t, g.Clone(), seed))
	}
	if total.refusedCasts != 0 || total.refusedLargerX != 0 {
		t.Errorf("casts refused over %d seeds = %d, with X above 0 = %d, want none, refusing %v", agentSeeds, total.refusedCasts, total.refusedLargerX, total.firstRefusal)
	}
	if total.largerX == 0 {
		t.Errorf("casts with X above 0 over %d seeds = %d, want some", agentSeeds, total.largerX)
	}
}

// TestAgentCastsAtTheLeastXWhatItCantPayALargerXFor checks that player 0, who has Stroke of Genius in hand with three Islands and six creatures, casts it in every game,
// at X = 0 where the X it chose first is more than the Islands pay, with no refusal of the game counted (#222).
// The agent casts it once for each seed, as a turn played on might not cast it in every game.
func TestAgentCastsAtTheLeastXWhatItCantPayALargerXFor(t *testing.T) {
	t.Parallel()

	s := agentStart(engine.StepPrecombatMain, owned(0, slices.Concat(times(6, "Grizzly Bears"), times(3, "Island"))...)...)
	s.Players[0].Hand = []string{"Stroke of Genius"}
	g := agentGame(t, s)
	cast := castAction(t, g, "Stroke of Genius")

	var total playStats
	for seed := range uint64(agentSeeds) {
		var stats playStats
		a, c := newAgent(seed, &stats), g.Clone()
		a.beginTurn(c)
		a.cast(c, 0, cast)
		total.add(stats)
	}
	if total.casts != agentSeeds || total.refusedCasts != 0 || total.refusedLargerX != 0 || total.largerX != 0 {
		t.Errorf("over %d seeds: casts = %d, refused = %d, with X above 0 = %d, refused with X above 0 = %d; want all cast at X = 0 and none refused",
			agentSeeds, total.casts, total.refusedCasts, total.largerX, total.refusedLargerX)
	}
}

// TestAgentAttacksAPlaneswalker checks that player 0, whose Grizzly Bears has been under their control since the turn began, attacks the Liliana, the Last Hope that player 1 controls
// in some games and player 1 in others, and that the game accepts what it declares (#199).
func TestAgentAttacksAPlaneswalker(t *testing.T) {
	t.Parallel()

	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.Counters{}.With(model.CounterKindLoyalty, 3)}
	g := agentGame(t, agentStart(engine.StepDeclareAttackers, engine.Permanent{Card: "Grizzly Bears"}, liliana))

	var total playStats
	for seed := range uint64(agentSeeds) {
		total.add(playTurn(t, g.Clone(), seed))
	}
	if total.refusedAttacks != 0 {
		t.Errorf("declarations refused over %d seeds = %d, want none, refusing %v", agentSeeds, total.refusedAttacks, total.firstRefusal)
	}
	if total.attackersOnWalkers == 0 || total.attackersOnWalkers >= total.attackers {
		t.Errorf("attackers on the planeswalker over %d seeds = %d of %d attackers, want some of them but not all", agentSeeds, total.attackersOnWalkers, total.attackers)
	}
}

// TestRule302_6_AgentAttacksWithNoCreatureItGainedControlOfThisTurn checks 302.6, 508.1a: on turn 5, player 0 takes player 1's Grenzo, Havoc Raiser, which player 1 has controlled since their turn,
// with Control Magic, so it is summoning sick for player 0; the agent declares attackers with their Grizzly Bears alone, and the game refuses none of its declarations,
// where seed 2005 of the daily simulation attacked with a Grenzo taken so.
func TestRule302_6_AgentAttacksWithNoCreatureItGainedControlOfThisTurn(t *testing.T) {
	t.Parallel()

	s := agentStart(engine.StepPrecombatMain, slices.Concat(owned(1, "Grenzo, Havoc Raiser"), owned(0, "Grizzly Bears"), owned(0, times(4, "Island")...))...)
	s.Players[0].Hand = []string{"Control Magic"}
	g := agentGame(t, s)
	grenzo := engine.ObjectID(1) // the first permanent of the start
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]engine.Target{{engine.TargetObject(grenzo)}}}); err != nil {
		t.Fatalf("CastSpell(0, Control Magic at Grenzo) returned unexpected error: %v", err)
	}
	for g.Step() != engine.StepDeclareAttackers { // Control Magic resolves, then the players pass in the main phase and the beginning of combat
		g.PassPriority()
	}
	if o, _ := g.Object(grenzo); o.Controller != 0 {
		t.Fatalf("Object(Grenzo).Controller = %d, want player 0", o.Controller)
	}

	var total playStats
	for seed := range uint64(agentSeeds) {
		total.add(playTurn(t, g.Clone(), seed))
	}
	if total.refusedAttacks != 0 {
		t.Errorf("declarations refused over %d seeds = %d, want none, refusing %v", agentSeeds, total.refusedAttacks, total.firstRefusal)
	}
	if total.attackers == 0 {
		t.Errorf("attackers over %d seeds = 0, want the Bears in some games", agentSeeds)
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

// TestSimulatedGameFaults gives the checks of a simulated game plays of every kind, and checks the kinds of the faults it reports,
// the first word of each, which the daily simulation's reporter (cmd/simulation-report) titles its issues with.
func TestSimulatedGameFaults(t *testing.T) {
	t.Parallel()

	// going is a game that goes on; won is a game that player 0 has won, the other players having no life left; won again is the same game, and another one that player 0 has won with a creature more.
	going := func(t *testing.T) *engine.Game {
		t.Helper()

		return agentGame(t, agentStart(engine.StepPrecombatMain))
	}
	wonWith := func(battlefield ...engine.Permanent) func(*testing.T) *engine.Game {
		return func(t *testing.T) *engine.Game {
			t.Helper()

			s := agentStart(engine.StepPrecombatMain, battlefield...)
			for p := 1; p < len(s.Players); p++ {
				s.Players[p].Life = 0
			}
			return agentGame(t, s)
		}
	}
	won, wonWithACreature := wonWith(), wonWith(engine.Permanent{Card: "Grizzly Bears"})
	stopped := &simulationFault{kind: faultError, detail: "playing the game: refused"}

	for _, test := range []struct {
		name              string
		alone, withClones func(*testing.T) *engine.Game
		aloneStats        playStats
		clonesStats       playStats
		aloneStopped      *simulationFault
		clonesStopped     *simulationFault
		want              []string
	}{
		{name: "sound", alone: won, withClones: won},
		{name: "unfinished", alone: going, withClones: going, want: []string{faultUnfinished}},
		{name: "refused_attack_alone", alone: won, withClones: won, aloneStats: playStats{refusedAttacks: 1}, want: []string{faultRefusedAttack}},
		{name: "refused_attack_with_clones", alone: won, withClones: won, clonesStats: playStats{refusedAttacks: 2}, want: []string{faultRefusedAttack}},
		{name: "refused_blocks", alone: won, withClones: won, aloneStats: playStats{refusedBlocks: 1}},
		{name: "diverged", alone: won, withClones: wonWithACreature, want: []string{faultDiverged}},
		{name: "unfinished_and_diverged", alone: going, withClones: won, want: []string{faultUnfinished, faultDiverged}},
		{name: "stopped_alone", alone: going, withClones: won, aloneStopped: stopped, want: []string{faultError}},
		{name: "stopped_with_clones", alone: going, withClones: won, clonesStopped: stopped, want: []string{faultError}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			game := simulatedGame{
				alone:      simulatedRun{game: test.alone(t), stats: test.aloneStats, stopped: test.aloneStopped},
				withClones: simulatedRun{game: test.withClones(t), stats: test.clonesStats, stopped: test.clonesStopped},
			}
			var got []string
			for _, f := range game.faults() {
				got = append(got, f.kind)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("faults() of kinds %q, want %q", got, test.want)
			}
		})
	}
}

// TestPlayedStops checks what stops the play of a simulated game: a panic, recovered and reported with the stack of the function that panicked, or an error; and nothing for a game played to its end.
func TestPlayedStops(t *testing.T) {
	t.Parallel()

	panicking := func() error { panic("a stale cache") } //nolint:forbidigo // the panic the test recovers
	if got := played("alone", panicking); got == nil || got.kind != faultPanic || !strings.Contains(got.detail, "TestPlayedStops") {
		t.Errorf("played(a panicking play) = %+v, want a fault of kind %q with the stack of TestPlayedStops", got, faultPanic)
	}
	failing := func() error { return errors.New("the game neither ended nor let a player act") }
	if got := played("alone", failing); got == nil || got.kind != faultError {
		t.Errorf("played(a play that returns an error) = %+v, want a fault of kind %q", got, faultError)
	}
	if got := played("alone", func() error { return nil }); got != nil {
		t.Errorf("played(a play to the end) = %+v, want nil", got)
	}
}

// TestRecoveredStops checks that a panic anywhere in the simulation of a seed, out of the play of its game too, as in setting the game up or judging it,
// is reported as a fault of kind panic with the stack of the function that panicked, so that the other seeds go on and the reporter reads it; and that the faults are returned otherwise.
func TestRecoveredStops(t *testing.T) {
	t.Parallel()

	judging := func() []simulationFault { panic("a game judged that wasn't played") } //nolint:forbidigo // the panic the test recovers, out of played
	if got := recovered(judging); len(got) != 1 || got[0].kind != faultPanic || !strings.Contains(got[0].detail, "TestRecoveredStops") {
		t.Errorf("recovered(a panicking simulation) = %+v, want one fault of kind %q with the stack of TestRecoveredStops", got, faultPanic)
	}
	want := []simulationFault{{kind: faultUnfinished, detail: "on turn 40"}}
	if got := recovered(func() []simulationFault { return want }); !slices.Equal(got, want) {
		t.Errorf("recovered(a simulation with faults) = %+v, want %+v", got, want)
	}
}

// TestFindingKeepsTheFirst checks what is kept of what a simulated game's checks tell ([engine.Checks.Report], #248): the first, with the stack of the function that told it,
// logged as it is told, the report after the stack, so that a game that hangs after it doesn't lose it from the end of its log; and not what they tell after it, as the game goes on as it would unchecked.
func TestFindingKeepsTheFirst(t *testing.T) {
	t.Parallel()

	log := &loggingTB{TB: t}
	told := &finding{tb: log}
	tellStale := func() { told.report(errors.New("a stale table")) }
	tellStale()
	told.report(errors.New("a second stale table"))

	got := told.stoppedBy("alone", nil)
	if got == nil || got.kind != faultCheck || !strings.Contains(got.detail, "a stale table") || strings.Contains(got.detail, "a second") || !strings.Contains(got.detail, "TestFindingKeepsTheFirst") {
		t.Errorf("stoppedBy(alone, nil) after two reports = %+v, want a fault of kind %q of the first, with the stack of TestFindingKeepsTheFirst", got, faultCheck)
	}
	if len(log.logs) != 1 || !strings.Contains(log.logs[0], "TestFindingKeepsTheFirst") || !strings.HasSuffix(log.logs[0], "a check of the game told: a stale table") {
		t.Errorf("logged %q, want the first report alone, with its stack, the report last", log.logs)
	}
}

// loggingTB keeps what is logged to it.
type loggingTB struct {
	testing.TB

	logs []string
}

func (l *loggingTB) Logf(format string, args ...any) {
	l.logs = append(l.logs, fmt.Sprintf(format, args...))
}

// TestFindingStopsThePlay checks what stopped the play of a simulated game (#248): what its checks told during it, if they told of something, rather than a panic or an error after it,
// which most likely follows from it; the panic or error otherwise, and nothing for a play that went to its end with nothing told.
func TestFindingStopsThePlay(t *testing.T) {
	t.Parallel()

	stopped := &simulationFault{kind: faultError, detail: "playing the game alone: the game neither ended nor let a player act"}
	for _, test := range []struct {
		name     string
		told     bool
		stopped  *simulationFault
		wantKind string // "" for nothing
	}{
		{name: "nothing"},
		{name: "stopped", stopped: stopped, wantKind: faultError},
		{name: "told", told: true, wantKind: faultCheck},
		{name: "told_then_stopped", told: true, stopped: stopped, wantKind: faultCheck},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			told := &finding{tb: t}
			if test.told {
				told.report(errors.New("a stale table"))
			}
			got := told.stoppedBy("alone", test.stopped)
			var kind string
			if got != nil {
				kind = got.kind
			}
			if kind != test.wantKind {
				t.Errorf("stoppedBy(alone, %+v) = %+v, want kind %q (\"\" for none)", test.stopped, got, test.wantKind)
			}
		})
	}
}

// TestCheckedPlayStopsOnWhatTheChecksTell checks that a simulated game is played with the cards' data checked and one read in checkEvery from each cache and fast path,
// and that what its checks tell during the play is its fault, of kind check, so that the daily simulation reports it (#248, #261).
func TestCheckedPlayStopsOnWhatTheChecksTell(t *testing.T) {
	t.Parallel()

	var given engine.Checks
	got := checkedPlay(t, "alone", simulationCheckEvery, func(checks engine.Checks) error {
		given = checks
		checks.Report(errors.New("a stale table"))
		return nil
	})
	if !given.Cards || given.RecomputeEvery != simulationCheckEvery || given.Replay {
		t.Errorf("checkedPlay(every %d) played with %+v, want the cards and one read in %d checked", simulationCheckEvery, given, simulationCheckEvery)
	}
	if got == nil || got.kind != faultCheck || !strings.Contains(got.detail, "a stale table") {
		t.Errorf("checkedPlay(a play whose checks tell of a stale table) = %+v, want a fault of kind %q", got, faultCheck)
	}
}

// TestSimulationSeeds checks how the daily simulation's variables are read: how many games, none when unset, and the seed of the first, 0 when unset.
func TestSimulationSeeds(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		seeds     string
		first     string
		wantSeeds uint64
		wantFirst uint64
	}{
		{name: "unset", wantSeeds: 0, wantFirst: 0},
		{name: "seeds", seeds: "30", wantSeeds: 30, wantFirst: 0},
		{name: "seeds_from_a_first", seeds: "5", first: "16841234567", wantSeeds: 5, wantFirst: 16841234567},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			seeds, first, err := simulationSeeds(test.seeds, test.first)
			if err != nil {
				t.Fatalf("simulationSeeds(%q, %q) returned unexpected error: %v", test.seeds, test.first, err)
			}
			if seeds != test.wantSeeds || first != test.wantFirst {
				t.Errorf("simulationSeeds(%q, %q) = %d, %d, want %d, %d", test.seeds, test.first, seeds, first, test.wantSeeds, test.wantFirst)
			}
		})
	}
}

// TestSimulationSeedsRejectsWhatIsNotACount checks that variables of the daily simulation that aren't a count of games, at least one, from a first seed with as many after it,
// fail the test rather than play no game or other games.
func TestSimulationSeedsRejectsWhatIsNotACount(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		seeds string
		first string
	}{
		{name: "seeds", seeds: "many"},
		{name: "first", seeds: "5", first: "-1"},
		{name: "no_game", seeds: "0"},
		{name: "past_the_last_seed", seeds: "2", first: "18446744073709551615"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if seeds, first, err := simulationSeeds(test.seeds, test.first); err == nil {
				t.Errorf("simulationSeeds(%q, %q) = %d, %d, nil, want an error", test.seeds, test.first, seeds, first)
			}
		})
	}
}
