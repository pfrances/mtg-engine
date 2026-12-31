package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// lastCard is [engine.DefaultChooser], which casts the last of the cards it may cast rather than the first.
type lastCard struct{ engine.DefaultChooser }

func (l lastCard) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action == model.ActionCast && c.Options[0].Kind == choices.OptionKindObject {
		return []int{len(c.Options) - 1}, true
	}
	return l.DefaultChooser.Choose(v, c)
}

// offering is the [engine.Chooser] it holds, [engine.DefaultChooser] for none, which keeps the names of the cards it is first asked to cast one of.
type offering struct {
	engine.Chooser

	offered *[]string
}

func (o offering) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action == model.ActionCast && c.Options[0].Kind == choices.OptionKindObject && *o.offered == nil {
		for _, option := range c.Options {
			card, _ := v.Object(option.Object)
			*o.offered = append(*o.offered, card.Name)
		}
	}
	if o.Chooser == nil {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return o.Chooser.Choose(v, c)
}

// uhuraGame is a game of player 0's main phase with Uhura and the lands on their side, the library the opponent's, the last card on top.
func uhuraGame(t *testing.T, chooser engine.Chooser, lands, library []string) *engine.Game {
	t.Helper()

	// The opponent's Mountain is no name of a land her controller controls.
	battlefield := []engine.Permanent{{Card: "Lieutenant Nyota Uhura"}, {Card: "Mountain", Owner: 1, EnteredUnder: 1}}
	for _, land := range lands {
		battlefield = append(battlefield, engine.Permanent{Card: land})
	}
	return mustGameChoosingAt(t, chooser, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary(library...)},
		},
		Battlefield: battlefield,
	})
}

// activateUhura has player 0 activate "{4}, {T}: Target opponent exiles ..." at the player.
func activateUhura(t *testing.T, g *engine.Game, target model.PlayerID) error {
	t.Helper()

	uhura := mustPermanentNamed(t, g, 0, "Lieutenant Nyota Uhura").ID
	return g.ActivateAbility(0, uhura, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(target)}}})
}

// TestLieutenantNyotaUhuraCastsAnInstantOrSorceryOfThoseExiled checks "Target opponent exiles the top X cards of their library, where X is the number of differently named
// lands you control. You may cast an instant or sorcery spell from among them without paying its mana cost. Then that player puts the rest on the bottom of their library
// in a random order.". Faithful Mending gains its caster 2 life as it resolves.
func TestLieutenantNyotaUhuraCastsAnInstantOrSorceryOfThoseExiled(t *testing.T) {
	t.Parallel()

	twoNames := []string{"Island", "Island", "Island", "Forest"}
	threeNames := []string{"Island", "Island", "Forest", "Swamp"}
	for name, tc := range map[string]struct {
		chooser   engine.Chooser
		lands     []string
		library   []string // the opponent's, the last card on top
		life      int
		graveyard []string // the opponent's
		exile     []string
		bottom    []string // what is put under the rest of their library, sorted
		unmoved   []string // what stays on top of it
		offered   []string // the cards to choose one of to cast, the top one first
	}{
		"an instant": {
			lands: twoNames, library: []string{"Plains", "Grizzly Bears", "Faithful Mending"},
			life: 22, graveyard: []string{"Faithful Mending"}, bottom: []string{"Grizzly Bears"}, unmoved: []string{"Plains"}, offered: []string{"Faithful Mending"},
		},
		"one of two": {
			lands: threeNames, library: []string{"Plains", "Mountain", "Faithful Mending", "Faithful Mending"},
			life: 22, graveyard: []string{"Faithful Mending"}, bottom: []string{"Faithful Mending", "Mountain"}, unmoved: []string{"Plains"}, offered: []string{"Faithful Mending", "Faithful Mending"},
		},
		"as many cards as names": {
			lands: []string{"Island", "Island", "Island", "Island"}, library: []string{"Faithful Mending", "Grizzly Bears"},
			life: 20, bottom: []string{"Grizzly Bears"}, unmoved: []string{"Faithful Mending"},
		},
		"no instant or sorcery": {
			lands: twoNames, library: []string{"Plains", "Grizzly Bears", "Mountain"},
			life: 20, bottom: []string{"Grizzly Bears", "Mountain"}, unmoved: []string{"Plains"},
		},
		"one that can't be cast": {
			lands: twoNames, library: []string{"Plains", "Faithful Mending", "Negate"},
			life: 22, graveyard: []string{"Faithful Mending"}, bottom: []string{"Negate"}, unmoved: []string{"Plains"}, offered: []string{"Negate", "Faithful Mending"},
		},
		"declined": {
			chooser: decliner{declined: []model.Action{model.ActionCast}}, lands: twoNames, library: []string{"Plains", "Grizzly Bears", "Faithful Mending"},
			life: 20, bottom: []string{"Faithful Mending", "Grizzly Bears"}, unmoved: []string{"Plains"}, offered: []string{"Faithful Mending"},
		},
		// Reactor Raid is the sorcery Midgar, a land card, can be cast as (716.3a); the card is exiled as it resolves (716.3d).
		"the sorcery of a land card": {
			chooser: lastCard{}, lands: twoNames, library: []string{"Plains", "Midgar, City of Mako", "Faithful Mending"},
			life: 20, exile: []string{"Midgar, City of Mako"}, bottom: []string{"Faithful Mending"}, unmoved: []string{"Plains"}, offered: []string{"Faithful Mending", "Midgar, City of Mako"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var offered []string
			g := uhuraGame(t, offering{Chooser: tc.chooser, offered: &offered}, tc.lands, tc.library)

			if err := activateUhura(t, g, 1); err != nil {
				t.Fatalf("ActivateAbility(Uhura) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if !slices.Equal(offered, tc.offered) {
				t.Errorf("offered to cast one of %q, want %q", offered, tc.offered)
			}
			if got := mustPlayer(t, g, 0).Life; got != tc.life {
				t.Errorf("Player(0).Life = %d, want %d", got, tc.life)
			}
			if got := names(g, g.Graveyard(1)); !slices.Equal(got, tc.graveyard) {
				t.Errorf("Graveyard(1) = %q, want %q", got, tc.graveyard)
			}
			if got := names(g, g.Exile()); !slices.Equal(got, tc.exile) {
				t.Errorf("Exile() = %q, want %q", got, tc.exile)
			}
			library := names(g, g.Library(1))
			if len(library) != len(tc.bottom)+len(tc.unmoved) {
				t.Fatalf("Library(1) = %q, want %q under %q", library, tc.bottom, tc.unmoved)
			}
			bottom := slices.Sorted(slices.Values(library[:len(tc.bottom)]))
			if !slices.Equal(bottom, tc.bottom) || !slices.Equal(library[len(tc.bottom):], tc.unmoved) {
				t.Errorf("Library(1), bottom first = %q, want %q under %q", library, tc.bottom, tc.unmoved)
			}
		})
	}
}

// TestLieutenantNyotaUhuraCastsTheHalfOfASplitCardThatCanBeCast checks a split card one half of which has no legal target: the other half is cast (601.2c, 709.3).
// With Uhura gone in response no creature is left for Far, and Away targets a player.
func TestLieutenantNyotaUhuraCastsTheHalfOfASplitCardThatCanBeCast(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Far // Away"), Hand: []string{"Path to Exile"}},
		},
		Battlefield: []engine.Permanent{
			{Card: "Lieutenant Nyota Uhura"}, {Card: "Plains", Owner: 1, EnteredUnder: 1},
			{Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Forest"},
		},
	})
	uhura := mustPermanentNamed(t, g, 0, "Lieutenant Nyota Uhura").ID

	if err := activateUhura(t, g, 1); err != nil {
		t.Fatalf("ActivateAbility(Uhura) returned unexpected error: %v", err)
	}
	g.PassPriority()
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(uhura)}}}); err != nil {
		t.Fatalf("CastSpell(Path to Exile) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Library(1)); len(got) != 0 {
		t.Errorf("Library(1) = %q, want Far // Away cast as Away", got)
	}
}

// TestLieutenantNyotaUhuraTargetsAnOpponent checks "Target opponent": her controller can't be targeted (115.1).
func TestLieutenantNyotaUhuraTargetsAnOpponent(t *testing.T) {
	t.Parallel()

	g := uhuraGame(t, nil, []string{"Island", "Island", "Island", "Forest"}, []string{"Plains"})

	if err := activateUhura(t, g, 0); err == nil {
		t.Errorf("ActivateAbility(Uhura, player 0) returned no error, want one")
	}
}
