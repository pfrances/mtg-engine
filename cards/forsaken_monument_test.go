package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestForsakenMonumentBoostsColorlessCreatures checks that Forsaken Monument gives +2/+2 to the colorless creatures its controller controls, and to no other.
func TestForsakenMonumentBoostsColorlessCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Forsaken Monument"}, {Card: "Darksteel Myr"}, {Card: "Grizzly Bears"}, {Card: "Darksteel Myr", Owner: 1, EnteredUnder: 1},
		},
	})
	mine, theirs := g.Permanents(0), g.Permanents(1)

	for _, tc := range []struct {
		name             string
		id               model.ObjectID
		power, toughness int
	}{
		{name: "my Darksteel Myr", id: mine[1], power: 2, toughness: 3},
		{name: "my Grizzly Bears", id: mine[2], power: 2, toughness: 2},
		{name: "an opponent's Darksteel Myr", id: theirs[0], power: 0, toughness: 1},
	} {
		if got := mustObject(t, g, tc.id).Power; got != tc.power {
			t.Errorf("Power of %s = %d, want %d", tc.name, got, tc.power)
		}
		if got := mustObject(t, g, tc.id).Toughness; got != tc.toughness {
			t.Errorf("Toughness of %s = %d, want %d", tc.name, got, tc.toughness)
		}
	}
}

// TestForsakenMonumentAddsAColorlessMana checks that a permanent its controller taps for {C} adds one more {C}, however much it adds, at once (605.1b, 605.4a, 106.12a),
// and that neither mana of another type nor an opponent's tapping does.
func TestForsakenMonumentAddsAColorlessMana(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		card   string
		player model.PlayerID
		index  int
		color  model.Color
		want   model.Mana
	}{
		{name: "two colorless", card: "Sol Ring", want: model.Mana{model.ColorColorless: 3}},
		{name: "green", card: "Forest", want: model.Mana{model.ColorGreen: 1}},
		{name: "no mana", card: "Astral Cornucopia", index: 1, color: model.ColorBlue, want: model.Mana{}},
		{name: "an opponent's colorless", card: "Sol Ring", player: 1, want: model.Mana{model.ColorColorless: 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Active: tc.player, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Forsaken Monument"}, {Card: tc.card, Owner: tc.player, EnteredUnder: tc.player}},
			})
			source := g.Permanents(tc.player)[len(g.Permanents(tc.player))-1]

			if err := g.TapForMana(tc.player, source, engine.ManaChoice{Ability: tc.index, Color: tc.color}); err != nil {
				t.Fatalf("TapForMana(%d, %s) returned unexpected error: %v", tc.player, tc.card, err)
			}

			for color, want := range tc.want {
				if got := mustPlayer(t, g, tc.player).ManaPool[model.Color(color)]; got != want {
					t.Errorf("Player(%d).ManaPool[%v] = %d, want %d", tc.player, model.Color(color), got, want)
				}
			}
			if got := len(g.Stack()); got != 0 {
				t.Errorf("len(Stack()) = %d, want 0", got)
			}
		})
	}
}

// TestForsakenMonumentManaPaysASpell checks that the game counts Forsaken Monument's {C} as it pays a cost, so that Sol Ring alone casts a colorless spell of {3}
// (601.2g), and that the spell gains its controller 2 life.
func TestForsakenMonumentManaPaysASpell(t *testing.T) {
	t.Parallel()

	monument := engine.Permanent{Card: "Forsaken Monument"}
	for _, tc := range []struct {
		name     string
		spell    string
		beside   []engine.Permanent
		wantCast bool
		wantLife int
	}{
		{name: "a colorless spell", spell: "Commander's Sphere", beside: []engine.Permanent{monument}, wantCast: true, wantLife: 22},
		{name: "with no monument", spell: "Commander's Sphere", wantLife: 20},
		{name: "a green spell", spell: "Cultivate", beside: []engine.Permanent{monument, {Card: "Forest"}}, wantCast: true, wantLife: 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{tc.spell}}, {Life: 20}},
				Battlefield: append([]engine.Permanent{{Card: "Sol Ring"}}, tc.beside...),
			})

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

			if (err == nil) != tc.wantCast {
				t.Fatalf("CastSpell(0, %s) returned error %v, want cast = %t", tc.spell, err, tc.wantCast)
			}
			mustResolveStack(t, g)
			if got := mustPlayer(t, g, 0).Life; got != tc.wantLife {
				t.Errorf("Player(0).Life = %d, want %d", got, tc.wantLife)
			}
		})
	}
}

// TestForsakenMonumentManaIsNotTheSourceManasKind checks that Forsaken Monument's {C} carries none of what the mana that triggered it does: Ambulatory Reactor's,
// which pays for artifacts alone, comes with one that pays for Grizzly Bears (106.6, 605.1b).
func TestForsakenMonumentManaIsNotTheSourceManasKind(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		beside   []engine.Permanent
		wantCast bool
	}{
		{name: "with the monument", beside: []engine.Permanent{{Card: "Forsaken Monument"}}, wantCast: true},
		{name: "with no monument"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Grizzly Bears"}}, {Life: 20}},
				Battlefield: append([]engine.Permanent{{Card: "Forest"}, {Card: "Ambulatory Reactor"}}, tc.beside...),
			})

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

			if (err == nil) != tc.wantCast {
				t.Errorf("CastSpell(0, Grizzly Bears) returned error %v, want cast = %t", err, tc.wantCast)
			}
		})
	}
}
