package sim_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/legality"
	"mtg-engine/model"
)

const (
	commanderPlayers     = 4
	commanderDeckSize    = 100                          // the cards of a Commander deck, its commanders included (903.5a, 702.124b)
	commanderLibrarySize = commanderDeckSize - 1        // the library of a deck with one commander
	maxSpells            = commanderLibrarySize * 5 / 8 // the most spells a library holds, the rest being basic lands
)

// simulatedDeck is a player's Commander deck (903.5): their commander, or the two a partner ability pairs (702.124a), and the cards of a library whose other cards are basic lands.
type simulatedDeck struct {
	commanders []string
	colors     []model.Color // the colors of the commanders' color identity, of which the deck has basic lands in turn
	spells     []string      // sorted by name, at most maxSpells; a deck drawn from the catalog has its nonbasic lands among them (see deckPool)
}

// simulatedDecks are the decks of the players. Only a deliberate change edits them, in a commit of its own saying that BenchmarkGame's numbers restart,
// so that a card added to the catalog leaves the seeded games as they are (#198).
var simulatedDecks = [commanderPlayers]simulatedDeck{ //nolint:gochecknoglobals // a read-only fixture of the simulation
	{
		commanders: []string{"Lavinia, Azorius Renegade"},
		colors:     []model.Color{model.ColorWhite, model.ColorBlue},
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
		commanders: []string{"Karador, Ghost Chieftain"},
		colors:     []model.Color{model.ColorWhite, model.ColorBlack, model.ColorGreen},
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
		commanders: []string{"Kellogg, Dangerous Mind"},
		colors:     []model.Color{model.ColorBlack, model.ColorRed},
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
		commanders: []string{"Elmar, Ulvenwald Informant"},
		colors:     []model.Color{model.ColorRed, model.ColorGreen},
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
// The decks drawn from the catalog hold them too (see drawnPartlyWired).
var simulationPartlyWired = []string{ //nolint:gochecknoglobals // a read-only fixture of the simulation
	"Berserk", "Bolas's Citadel", "Chameleon, Master of Disguise", "Charix, the Raging Isle", "Colossal Rattlewurm", "Elegy Acolyte", "Elmar, Ulvenwald Informant",
	"Garruk's Horde", "Gravity Sphere", "Lavinia, Azorius Renegade", "Light Up the Stage", "Liliana, the Last Hope",
	"Silver Surfer, Galactus's Herald", "Suppression Field", "Trumpeting Carnosaur", "Turn to Frog",
}

// drawnPartlyWired are the partly wired cards the decks drawn from the catalog hold (see deckPool): those of simulationPartlyWired, and others the fixed decks don't get (#379).
// Each is played without what catalog.Missing says it misses, which is an ability that doesn't happen or a choice not offered, and stops no game.
// A card that comes to be partly wired is left out of the drawn decks, which each run of the daily simulation logs, until it is named here or wired whole.
var drawnPartlyWired = slices.Concat(simulationPartlyWired, []string{ //nolint:gochecknoglobals // a read-only fixture of the simulation
	"Bedrock Tortoise", "Desert", "Hostage Taker", "Leyline of Sanctity", "Liliana, Death's Majesty", "Lurrus of the Dream-Den", "Master Biomancer", "Null Profusion",
	"Servant of the Scale", "Shatterskull Smashing", "Sophina, Spearsage Deserter", "The Ninth Doctor", "Valentin, Dean of the Vein", "Walking Ballista",
})

// simulationExcluded are cards no deck of simulatedDecks may hold: Walking Ballista, of which only the cost is modeled, so that it is a 0/0 whatever its X,
// and Omniscience, Humility and Opalescence, which were simply left out in #198. Toxic Deluge and Void Winnower were left out then too, when the agent gave no X and blocked nothing;
// Kellogg's deck holds them since the agent chooses X and blocks (#199).
var simulationExcluded = []string{ //nolint:gochecknoglobals // a read-only fixture of the simulation
	"Walking Ballista", "Omniscience", "Humility", "Opalescence",
}

var basicLands = [...]string{ //nolint:gochecknoglobals // a read-only lookup table
	model.ColorWhite: "Plains", model.ColorBlue: "Island", model.ColorBlack: "Swamp", model.ColorRed: "Mountain", model.ColorGreen: "Forest",
}

// designated returns the names of the deck's commanders.
func (d simulatedDeck) designated() string { return strings.Join(d.commanders, " and ") }

// librarySize returns how many cards the deck's library has: those of the deck but its commanders.
func (d simulatedDeck) librarySize() int { return commanderDeckSize - len(d.commanders) }

// library returns the deck's Commander library: its spells, in order, then basic lands of the deck's colors in turn.
func (d simulatedDeck) library() []string {
	library := make([]string, 0, d.librarySize())
	library = append(library, d.spells...)
	for i := 0; len(library) < d.librarySize(); i++ {
		library = append(library, basicLands[d.colors[i%len(d.colors)]])
	}
	return library
}

// String returns the deck's commanders, its spells and its basic lands, as a game's log names them.
func (d simulatedDeck) String() string {
	return fmt.Sprintf("%s with %s; and %d basic lands of %v", d.designated(), strings.Join(d.spells, "; "), d.librarySize()-len(d.spells), d.colors)
}

// mustSimulatedDecks returns the decks of simulatedDecks as the game takes them, each with its commanders and a Commander library, and stops the test if the decks have a fault, which TestSimulatedDecks lists.
func mustSimulatedDecks(tb testing.TB) []engine.Deck {
	tb.Helper()

	if faults := checkSimulatedDecks(tb, simulatedDecks[:]); len(faults) > 0 {
		tb.Fatalf("simulatedDecks have %d faults, listed by TestSimulatedDecks: %q", len(faults), faults)
	}
	return gameDecks(simulatedDecks)
}

// gameDecks returns the decks as the game takes them, each with its commanders and a Commander library.
func gameDecks(decks [commanderPlayers]simulatedDeck) []engine.Deck {
	taken := make([]engine.Deck, len(decks))
	for p, deck := range decks {
		taken[p] = engine.Deck{Commanders: deck.commanders, Library: deck.library()}
	}
	return taken
}

// checkSimulatedDecks returns every fault of the decks, one line each, whatever the games use:
// a break of the deck construction rules of Commander as package legality checks them, on the deck and its commanders
// (903.3 and 702.124a the commanders, 903.5a the size, 903.5b singleton, 903.5c the color identity, 903.5d the basic lands, and the Commander card list);
// a card the decks do without, which the decks drawn from the catalog hold (see deckPool): a land that isn't basic, a card with another way to cast it (split, Adventure, double-faced, prototype), or one of simulationExcluded;
// a card the engine plays only in part, commanders included, that isn't one of simulationPartlyWired;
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
		violations, err := legality.Check(legality.Commander, legality.Deck{Commanders: deck.commanders, Main: deck.library()}, catalog)
		if err != nil {
			tb.Fatalf("legality.Check(Commander, the deck of %s) returned unexpected error: %v", deck.designated(), err)
		}
		for _, v := range violations {
			if v.Rule == "" { // a card the catalog doesn't hold, which its reason names
				faults = append(faults, fmt.Sprintf("the deck of %s holds a card %s", deck.designated(), v.Reason))
				continue
			}
			faults = append(faults, fmt.Sprintf("the deck of %s breaks %s: %s %q", deck.designated(), v.Rule, v.Reason, v.Cards))
		}
		if len(deck.spells) > maxSpells {
			faults = append(faults, fmt.Sprintf("the deck of %s holds %d spells, want at most %d", deck.designated(), len(deck.spells), maxSpells))
		}
		if !slices.IsSorted(deck.spells) {
			faults = append(faults, fmt.Sprintf("the spells of the deck of %s aren't sorted by name", deck.designated()))
		}
		for _, name := range deck.spells {
			card, ok := oracle[name]
			switch {
			case !ok: // legality reports it
			case card.Front().Types.Has(model.CardTypeLand):
				faults = append(faults, fmt.Sprintf("the deck of %s holds %s, a land: the decks have basic ones", deck.designated(), name))
			case len(card.Forms()) > 0:
				faults = append(faults, fmt.Sprintf("the deck of %s holds %s, which has another way to cast it: the decks do without", deck.designated(), name))
			case slices.Contains(simulationExcluded, name):
				faults = append(faults, fmt.Sprintf("the deck of %s holds %s, one of simulationExcluded", deck.designated(), name))
			}
		}
		for _, name := range slices.Concat(deck.commanders, deck.spells) {
			if missing := catalog.Missing(name); len(missing) > 0 && !slices.Contains(simulationPartlyWired, name) {
				faults = append(faults, fmt.Sprintf("the deck of %s holds %s, which the engine plays only in part, not one of simulationPartlyWired: it misses %q", deck.designated(), name, missing))
			}
		}
	}
	return faults
}

// TestSimulatedDecks checks the decks BenchmarkGame plays, and TestSimulatedGames for some seeds, in every run, as the benchmark doesn't run in CI (#198).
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
		return simulatedDeck{commanders: []string{"Kellogg, Dangerous Mind"}, colors: []model.Color{model.ColorBlack, model.ColorRed}, spells: spells}
	}
	elmar := func(spells ...string) simulatedDeck {
		return simulatedDeck{commanders: []string{"Elmar, Ulvenwald Informant"}, colors: []model.Color{model.ColorRed, model.ColorGreen}, spells: spells}
	}
	// Lavinia's deck at its fullest, and a card that fits it and isn't in it, so that one more makes more spells than a deck holds.
	lavinia := simulatedDecks[0]
	extra := slices.DeleteFunc([]string{"Sol Ring", "Thought Vessel", "Swiftfoot Boots"}, func(name string) bool { return slices.Contains(lavinia.spells, name) })
	if len(lavinia.spells) != maxSpells || len(extra) == 0 {
		t.Fatalf("simulatedDecks[0] has %d spells, and %q of the cards that fit it aren't in it, want %d spells and a card", len(lavinia.spells), extra, maxSpells)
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
		{"an excluded card", simulatedDeck{commanders: lavinia.commanders, colors: lavinia.colors, spells: []string{"Brainstorm", "Humility"}}, 1},
		{"an off-color card", kellogg("Brainstorm", "Demonic Tutor"), 1},
		{"a duplicate", kellogg("Demonic Tutor", "Demonic Tutor"), 1},
		{"a card missing from the catalog", kellogg("Black Lotus", "Demonic Tutor"), 1},
		{"a partly wired card", elmar("Bedrock Tortoise", "Sol Ring"), 1},
		{"a partly wired card of simulationPartlyWired", kellogg("Demonic Tutor", "Liliana, the Last Hope"), 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := checkSimulatedDecks(t, []simulatedDeck{test.deck}); len(got) != test.want {
				t.Errorf("checkSimulatedDecks(the deck of %s with %d spells) = %q, want %d faults", test.deck.designated(), len(test.deck.spells), got, test.want)
			}
		})
	}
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
