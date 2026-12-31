package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	urDragon  = "The Ur-Dragon"
	nivMizzet = "Niv-Mizzet, the Firemind" // a Dragon whose mana cost has {2} generic
)

// eminence is where The Ur-Dragon's ability says it functions.
var eminence = model.NewZoneSet(model.ZoneCommand, model.ZoneBattlefield) //nolint:gochecknoglobals // a read-only value

// theUrDragon is The Ur-Dragon with its eminence alone, functioning in the zones it is said to, none being the usual ones (113.6).
func theUrDragon(zones model.ZoneSet) *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name:       urDragon,
		ManaCost:   model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1, model.ColorBlack: 1, model.ColorRed: 1, model.ColorGreen: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Dragon", "Avatar"),
		Power:      10, Toughness: 10,
		Abilities: []model.Ability{model.Static{
			Zones: zones,
			Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.AnnouncedCasting) bool {
				return c.Player == v.You() && c.Spell.ID != v.Source() && c.Spell.Subtypes.Has("Dragon")
			})}}},
		}},
	}), "flying and its attack trigger")
}

// TestRule113_6b_AnAbilityThatSaysItFunctionsInTheCommandZoneFunctionsThere checks eminence, "As long as The Ur-Dragon is in the command zone or on the
// battlefield, other Dragon spells you cast cost {1} less to cast": it functions from those zones only, for its owner, who is its "you" without a controller (109.5).
// An ability that says no zone doesn't function in the command zone (113.6).
func TestRule113_6b_AnAbilityThatSaysItFunctionsInTheCommandZoneFunctionsThere(t *testing.T) {
	t.Parallel()

	dragon := []engine.Commander{{Card: urDragon}}
	niv := []engine.Commander{{Card: nivMizzet}}
	cast := []string{nivMizzet}
	commander := func(yours, theirs []engine.Commander) []engine.PlayerStart {
		return []engine.PlayerStart{{Life: 40, Hand: cast, Commanders: yours}, {Life: 40, Commanders: theirs}}
	}
	other := func(yours engine.PlayerStart) []engine.PlayerStart { return []engine.PlayerStart{yours, {Life: 40}} }
	for _, tc := range []struct {
		name    string
		format  model.Format
		players []engine.PlayerStart
		board   []engine.Permanent
		says    model.ZoneSet
		want    int // the generic mana of player 0's Niv-Mizzet, {2} printed
	}{
		{name: "in_their_command_zone", format: model.FormatCommander, players: commander(dragon, niv), says: eminence, want: 1},
		{name: "on_the_battlefield", format: model.FormatNoCommander, players: other(engine.PlayerStart{Life: 40, Hand: cast}),
			board: []engine.Permanent{{Card: urDragon}}, says: eminence, want: 1},
		{name: "in_their_hand", format: model.FormatNoCommander, players: other(engine.PlayerStart{Life: 40, Hand: []string{nivMizzet, urDragon}}), says: eminence, want: 2},
		{name: "in_their_graveyard", format: model.FormatNoCommander, players: other(engine.PlayerStart{Life: 40, Hand: cast, Graveyard: []string{urDragon}}),
			says: eminence, want: 2},
		{name: "in_an_opponents_command_zone", format: model.FormatCommander, players: commander(niv, dragon), says: eminence, want: 2},
		{name: "in_their_command_zone_saying_no_zone", format: model.FormatCommander, players: commander(dragon, niv), want: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: tc.players, Battlefield: tc.board}
			g := mustStartAt(t, engine.Config{Format: tc.format, Catalog: mustCatalog(t, theUrDragon(tc.says))}, s)

			cost, err := g.CastCost(0, g.Hand(0)[0], engine.CastChoices{})
			if err != nil {
				t.Fatalf("CastCost(%s) returned unexpected error: %v", nivMizzet, err)
			}
			if got := cost.Cost.Mana.Generic; got != tc.want {
				t.Errorf("CastCost(%s) generic = %d, want %d", nivMizzet, got, tc.want)
			}
		})
	}
}

// TestRule601_2f_AnAbilityOfTheCommandZoneDoesntReduceItsOwnCardsCost checks "other Dragon spells": The Ur-Dragon cast from the command zone costs what it says.
func TestRule601_2f_AnAbilityOfTheCommandZoneDoesntReduceItsOwnCardsCost(t *testing.T) {
	t.Parallel()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
		{Life: 40, Commanders: []engine.Commander{{Card: urDragon}}}, {Life: 40, Commanders: []engine.Commander{{Card: nivMizzet}}},
	}}
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander, Catalog: mustCatalog(t, theUrDragon(eminence))}, s)

	cost, err := g.CastCost(0, g.CommandZone(0)[0], engine.CastChoices{})
	if err != nil {
		t.Fatalf("CastCost(%s) returned unexpected error: %v", urDragon, err)
	}
	if got := cost.Cost.Mana.Generic; got != 4 {
		t.Errorf("CastCost(%s) generic = %d, want 4", urDragon, got)
	}
}
