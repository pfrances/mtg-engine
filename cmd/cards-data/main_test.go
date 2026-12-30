package main

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// Scryfall's card objects of real cards, with the fields convert reads, as the bulk data words them.
const (
	cultivatorsCaravan = `{"name": "Cultivator's Caravan", "layout": "normal", "mana_cost": "{3}", "type_line": "Artifact — Vehicle", "oracle_text": "Crew 3", "power": "5", "toughness": "5",
		"colors": [], "cmc": 3.0, "color_identity": [], "keywords": ["Crew"]}`
	dismember = `{"name": "Dismember", "layout": "normal", "mana_cost": "{1}{B/P}{B/P}", "type_line": "Instant", "oracle_text": "Target creature gets -5/-5 until end of turn.",
		"colors": ["B"], "cmc": 3.0, "color_identity": ["B"], "keywords": []}`
	ninthDoctor = `{"name": "The Ninth Doctor", "layout": "normal", "mana_cost": "{1}{U}{R}", "type_line": "Legendary Creature — Time Lord Doctor", "oracle_text": "Haste",
		"power": "2", "toughness": "4", "colors": ["R", "U"], "cmc": 3.0, "color_identity": ["R", "U"], "keywords": ["Haste"]}`
	uurg = `{"name": "Uurg, Spawn of Turg", "layout": "normal", "mana_cost": "{B}{B}{G}", "type_line": "Legendary Creature — Frog Beast", "oracle_text": "Surveil 1.",
		"power": "*", "toughness": "5", "colors": ["B", "G"], "cmc": 3.0, "color_identity": ["B", "G"], "keywords": ["Surveil"]}`
	lumenClassFrigate = `{"name": "Lumen-Class Frigate", "layout": "normal", "mana_cost": "{1}{W}", "type_line": "Artifact — Spacecraft", "oracle_text": "Station",
		"power": "3", "toughness": "5", "colors": ["W"], "cmc": 2.0, "color_identity": ["W"], "keywords": ["Station"]}`
	archangelAvacyn = `{"name": "Archangel Avacyn // Avacyn, the Purifier", "layout": "transform", "cmc": 5.0, "color_identity": ["R", "W"], "keywords": ["Flying", "Transform"],
		"card_faces": [
			{"name": "Archangel Avacyn", "mana_cost": "{3}{W}{W}", "type_line": "Legendary Creature — Angel", "oracle_text": "Flying", "power": "4", "toughness": "4", "colors": ["W"]},
			{"name": "Avacyn, the Purifier", "mana_cost": "", "type_line": "Legendary Creature — Angel", "oracle_text": "Flying", "power": "6", "toughness": "5", "colors": ["R"], "color_indicator": ["R"]}]}`
	transguildCourier = `{"name": "Transguild Courier", "layout": "normal", "mana_cost": "{4}", "type_line": "Artifact Creature — Golem", "oracle_text": "Transguild Courier is all colors.",
		"power": "3", "toughness": "3", "colors": ["B", "G", "R", "U", "W"], "cmc": 4.0, "color_identity": ["B", "G", "R", "U", "W"], "keywords": []}`
	phyrexianFleshgorger = `{"name": "Phyrexian Fleshgorger", "layout": "prototype", "mana_cost": "{7}", "type_line": "Artifact Creature — Phyrexian Wurm",
		"oracle_text": "Prototype {1}{B}{B} — 3/3 (You may cast this spell with different mana cost, color, and size. It keeps its abilities and types.)\nMenace",
		"power": "7", "toughness": "5", "colors": [], "cmc": 7.0, "color_identity": ["B"], "keywords": ["Menace", "Prototype"]}`
	lurrus = `{"name": "Lurrus of the Dream-Den", "layout": "normal", "mana_cost": "{1}{W/B}{W/B}", "type_line": "Legendary Creature — Cat Nightmare", "oracle_text": "Lifelink",
		"power": "3", "toughness": "2", "colors": ["B", "W"], "cmc": 3.0, "color_identity": ["B", "W"], "keywords": ["Lifelink"]}`
	beseechTheQueen = `{"name": "Beseech the Queen", "layout": "normal", "mana_cost": "{2/B}{2/B}{2/B}", "type_line": "Sorcery", "colors": ["B"], "cmc": 6.0}`
	tamiyo          = `{"name": "Tamiyo, Compleated Sage", "layout": "normal", "mana_cost": "{2}{G}{G/U/P}{U}", "type_line": "Legendary Planeswalker — Tamiyo", "loyalty": "5", "colors": ["G", "U"], "cmc": 5.0}`
	ruinationGuide  = `{"name": "Ruination Guide", "layout": "normal", "mana_cost": "{2}{U}", "type_line": "Creature — Eldrazi Drone", "oracle_text": "Devoid",
		"power": "3", "toughness": "2", "colors": [], "cmc": 3.0, "color_identity": ["U"], "keywords": ["Devoid"]}`
)

// Cards no Scryfall card object is needed for to be refused: each is a real card's object changed in the one field that makes the model unable to hold it.
const (
	siege       = `{"name": "Invasion of Zendikar", "layout": "battle", "mana_cost": "{3}{G}", "type_line": "Battle — Siege", "defense": "7", "colors": ["G"], "cmc": 4.0}`
	oddPower    = `{"name": "Test Creature", "layout": "normal", "mana_cost": "{2}", "type_line": "Artifact Creature — Construct", "power": "1+*", "toughness": "1+*", "colors": [], "cmc": 2.0}`
	unknownType = `{"name": "Test Card", "layout": "normal", "mana_cost": "{2}", "type_line": "Conspiracy", "colors": [], "cmc": 2.0}`
	malformed   = `{"name": "Test Card", "layout": "normal", "mana_cost": "{2", "type_line": "Instant", "colors": [], "cmc": 2.0}`
	fractional  = `{"name": "Test Card", "layout": "normal", "mana_cost": "{2}", "type_line": "Instant", "colors": [], "cmc": 0.5}`
)

func decode(t *testing.T, object string) scryfallCard {
	t.Helper()

	var c scryfallCard
	if err := json.Unmarshal([]byte(object), &c); err != nil {
		t.Fatalf("decoding the card object: %v", err)
	}
	return c
}

// cost returns the mana cost of the symbols, which a parsed cost holds in maps that are never nil.
func cost(generic int, symbols, phyrexian map[string]int) manaCost {
	m := manaCost{symbols: map[string]int{}, phyrexian: map[string]int{}, hybrid: map[string]int{}, generic: generic}
	maps.Copy(m.symbols, symbols)
	maps.Copy(m.phyrexian, phyrexian)
	return m
}

// hybridCost returns the mana cost of the generic mana and the hybrid symbols.
func hybridCost(generic int, hybrid map[string]int) manaCost {
	m := cost(generic, nil, nil)
	maps.Copy(m.hybrid, hybrid)
	return m
}

// TestConvertReadsWhatTheModelHolds checks the printed data of cards that stress the conversion: Phyrexian symbols, a subtype with a space, a "*" power, a Spacecraft's power and toughness box, a Vehicle's power and toughness,
// a back face's color indicator, a prototype, and hybrid mana.
func TestConvertReadsWhatTheModelHolds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		object string
		want   card
	}{
		{
			name: "Phyrexian mana", object: dismember,
			want: card{
				name: "Dismember", layout: "normal", manaValue: 3, colorIdentity: []string{"B"},
				faces: []face{{name: "Dismember", manaCost: cost(1, nil, map[string]int{"B": 2}), types: []string{"Instant"}, oracle: "Target creature gets -5/-5 until end of turn."}},
			},
		},
		{
			name: "subtype with a space", object: ninthDoctor,
			want: card{
				name: "The Ninth Doctor", layout: "normal", manaValue: 3, colorIdentity: []string{"R", "U"}, keywords: []string{"Haste"},
				faces: []face{{
					name: "The Ninth Doctor", manaCost: cost(1, map[string]int{"U": 1, "R": 1}, nil), supertypes: []string{"Legendary"}, types: []string{"Creature"},
					subtypes: []string{"Time Lord", "Doctor"}, power: 2, toughness: 4, oracle: "Haste",
				}},
			},
		},
		{
			name: "star power", object: uurg,
			want: card{
				name: "Uurg, Spawn of Turg", layout: "normal", manaValue: 3, colorIdentity: []string{"B", "G"}, keywords: []string{"Surveil"},
				faces: []face{{
					name: "Uurg, Spawn of Turg", manaCost: cost(0, map[string]int{"B": 2, "G": 1}, nil), supertypes: []string{"Legendary"}, types: []string{"Creature"},
					subtypes: []string{"Frog", "Beast"}, toughness: 5, oracle: "Surveil 1.",
				}},
			},
		},
		{
			name: "Spacecraft power and toughness box", object: lumenClassFrigate,
			want: card{
				name: "Lumen-Class Frigate", layout: "normal", manaValue: 2, colorIdentity: []string{"W"}, keywords: []string{"Station"}, box: &[2]int{3, 5},
				faces: []face{{
					name: "Lumen-Class Frigate", manaCost: cost(1, map[string]int{"W": 1}, nil), types: []string{"Artifact"}, subtypes: []string{"Spacecraft"},
					oracle: "Station", box: &[2]int{3, 5},
				}},
			},
		},
		{
			name: "Vehicle power and toughness", object: cultivatorsCaravan,
			want: card{
				name: "Cultivator's Caravan", layout: "normal", manaValue: 3, keywords: []string{"Crew"},
				faces: []face{{name: "Cultivator's Caravan", manaCost: cost(3, nil, nil), types: []string{"Artifact"}, subtypes: []string{"Vehicle"}, power: 5, toughness: 5, oracle: "Crew 3"}},
			},
		},
		{
			name: "back face color indicator", object: archangelAvacyn,
			want: card{
				name: "Archangel Avacyn // Avacyn, the Purifier", layout: "transform", manaValue: 5, colorIdentity: []string{"R", "W"}, keywords: []string{"Flying", "Transform"},
				faces: []face{
					{
						name: "Archangel Avacyn", manaCost: cost(3, map[string]int{"W": 2}, nil), supertypes: []string{"Legendary"}, types: []string{"Creature"},
						subtypes: []string{"Angel"}, power: 4, toughness: 4, oracle: "Flying",
					},
					{
						name: "Avacyn, the Purifier", manaCost: cost(0, nil, nil), supertypes: []string{"Legendary"}, types: []string{"Creature"},
						subtypes: []string{"Angel"}, power: 6, toughness: 5, colorIndicator: []string{"R"}, oracle: "Flying",
					},
				},
			},
		},
		{
			name: "colors its own ability defines are no color indicator", object: transguildCourier,
			want: card{
				name: "Transguild Courier", layout: "normal", manaValue: 4, colorIdentity: []string{"B", "G", "R", "U", "W"},
				faces: []face{{
					name: "Transguild Courier", manaCost: cost(4, nil, nil), types: []string{"Artifact", "Creature"}, subtypes: []string{"Golem"}, power: 3, toughness: 3,
					oracle: "Transguild Courier is all colors.",
				}},
			},
		},
		{
			name: "prototype", object: phyrexianFleshgorger,
			want: card{
				name: "Phyrexian Fleshgorger", layout: "prototype", manaValue: 7, colorIdentity: []string{"B"}, keywords: []string{"Menace", "Prototype"},
				prototype: &prototype{manaCost: cost(1, map[string]int{"B": 2}, nil), power: 3, toughness: 3},
				faces: []face{{
					name: "Phyrexian Fleshgorger", manaCost: cost(7, nil, nil), types: []string{"Artifact", "Creature"}, subtypes: []string{"Phyrexian", "Wurm"}, power: 7, toughness: 5,
					oracle: "Prototype {1}{B}{B} — 3/3 (You may cast this spell with different mana cost, color, and size. It keeps its abilities and types.)\nMenace",
				}},
			},
		},
		{
			name: "hybrid mana", object: lurrus,
			want: card{
				name: "Lurrus of the Dream-Den", layout: "normal", manaValue: 3, colorIdentity: []string{"B", "W"}, keywords: []string{"Lifelink"},
				faces: []face{{
					name: "Lurrus of the Dream-Den", manaCost: hybridCost(1, map[string]int{"W/B": 2}), supertypes: []string{"Legendary"}, types: []string{"Creature"},
					subtypes: []string{"Cat", "Nightmare"}, power: 3, toughness: 2, oracle: "Lifelink",
				}},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			c := decode(t, tc.object)
			got, err := convert(c)
			if err != nil {
				t.Fatalf("convert(%q) returned unexpected error: %v", c.Name, err)
			}
			if diff := cmp.Diff(tc.want, got, cmp.AllowUnexported(card{}, face{}, manaCost{}, prototype{}), cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("convert(%q) mismatch (-want +got):\n%s", c.Name, diff)
			}
		})
	}
}

// TestConvertRefusesWhatTheModelCannotHold checks that the printed data the model has no field for is an error, and isn't generated as something else: a monocolored hybrid symbol,
// a hybrid Phyrexian one, a devoid card's colors, a defense, a power that isn't a number or "*", a type the model doesn't have, a mana cost it can't read, and a mana value that isn't whole.
func TestConvertRefusesWhatTheModelCannotHold(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		object string
	}{
		{name: "monocolored hybrid mana", object: beseechTheQueen},
		{name: "hybrid Phyrexian mana", object: tamiyo},
		{name: "devoid", object: ruinationGuide},
		{name: "defense", object: siege},
		{name: "power that isn't a number", object: oddPower},
		{name: "unknown type", object: unknownType},
		{name: "malformed mana cost", object: malformed},
		{name: "fractional mana value", object: fractional},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got, err := convert(decode(t, tc.object)); err == nil {
				t.Errorf("convert(%s) = %+v, want an error", tc.name, got)
			}
		})
	}
}

// TestRenderWritesHybridManaSymbols checks that the generated Go names the model's symbol for each hybrid symbol of a cost, with its count (107.4e).
func TestRenderWritesHybridManaSymbols(t *testing.T) {
	t.Parallel()

	m := hybridCost(1, map[string]int{"G/U": 1, "W/B": 2})
	const want = "model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolWB: 2, model.HybridSymbolGU: 1}, Generic: 1}"
	if got := m.goExpr(); got != want {
		t.Errorf("goExpr() = %s, want %s", got, want)
	}
}
