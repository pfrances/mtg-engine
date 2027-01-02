package engine_test

// Revealing a card (701.20a), as the reveal lands ask as they enter (614.1c), on Port Town.

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// revealing is the chooser of players who reveal the first card they are offered if reveal, and decline otherwise; it records the choices to reveal it is asked.
func revealing(reveal bool, asked *[]choices.Choice) picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionReveal {
			return nil
		}
		*asked = append(*asked, c)
		if reveal {
			return []int{0}
		}
		return []int{}
	}}
}

// optionObjects returns the objects the options of the choice are.
func optionObjects(c choices.Choice) []model.ObjectID {
	var objects []model.ObjectID
	for _, o := range c.Options {
		objects = append(objects, o.Object)
	}
	return objects
}

// TestRule701_20a_AsARevealLandEntersItsControllerMayRevealACard checks 614.1c, 614.12a, 701.20a, 701.20b: Port Town, played, asks its controller as it enters to reveal
// a Plains or Island card of their hand, and no other card, theirs or an opponent's. One revealed, it enters untapped and the card stays in their hand; none revealed, it enters tapped.
func TestRule701_20a_AsARevealLandEntersItsControllerMayRevealACard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		hand    []string
		reveal  bool
		offered []string
		tapped  bool
	}{
		{name: "revealed", hand: []string{"Mountain", "Plains", "Island"}, reveal: true, offered: []string{"Plains", "Island"}, tapped: false},
		{name: "declined", hand: []string{"Mountain", "Plains"}, reveal: false, offered: []string{"Plains"}, tapped: true},
		{name: "none_to_reveal", hand: []string{"Mountain"}, reveal: true, offered: nil, tapped: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []choices.Choice
			g := mustStartAt(t, engine.Config{Chooser: revealing(tc.reveal, &asked)}, engine.Start{Turn: 1, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
				{Life: 20, Hand: append([]string{"Port Town"}, tc.hand...)},
				{Life: 20, Hand: []string{"Island"}},
			}})
			id := inHand(t, g, 0, "Port Town")

			permanent, err := g.PlayLand(0, id)
			if err != nil {
				t.Fatalf("PlayLand(Port Town) returned unexpected error: %v", err)
			}

			var offered []string
			for _, c := range asked {
				if c.Player != 0 || c.Object != id || c.Least != 0 || c.Most != 1 {
					t.Errorf("choice to reveal = %+v, want one of player 0 about the card played, of at most one card", c)
				}
				offered = append(offered, names(g, optionObjects(c))...)
			}
			if len(asked) > 1 || !slices.Equal(offered, tc.offered) {
				t.Errorf("choices to reveal = %+v, offering %q; want one offering %q", asked, offered, tc.offered)
			}
			if got, _ := g.IsTapped(permanent); got != tc.tapped {
				t.Errorf("IsTapped(Port Town) = %t, want %t", got, tc.tapped)
			}
			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.hand) {
				t.Errorf("Hand(0) = %q, want %q: a card revealed stays there (701.20b)", got, tc.hand)
			}
		})
	}
}

// seizeLands is a test sorcery that puts an opponent's hand onto the battlefield under its controller's control:
//
//	Put all cards from your opponent's hand onto the battlefield under your control.
func seizeLands(how model.Entering) *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: "Seize Lands",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.PutOntoBattlefield(how, ctx.Hand(1-ctx.You(), model.ObjectFilter{})...)
			})},
		},
	})
}

// TestRule110_2a_ARevealLandsControllerRevealsFromTheirOwnHand checks 614.1c, 110.2a: an opponent's Port Town put onto the battlefield under a player's control asks that player,
// about the cards of their hand, not its owner's. Put onto the battlefield tapped, it asks all the same, as the effect still applies.
func TestRule110_2a_ARevealLandsControllerRevealsFromTheirOwnHand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		how    model.Entering
		tapped bool
	}{
		{name: "put", how: model.Entering{}, tapped: false},
		{name: "put_tapped", how: model.Entering{Tapped: true}, tapped: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []choices.Choice
			cfg := engine.Config{Chooser: revealing(true, &asked), Catalog: mustCatalog(t, seizeLands(tc.how))}
			g := mustStartAt(t, cfg, engine.Start{Turn: 1, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
				{Life: 20, Hand: []string{"Plains"}},
				{Life: 20, Hand: []string{"Port Town"}},
			}})
			plains := inHand(t, g, 0, "Plains")

			mustCastWithManaInPool(t, g, 0, "Seize Lands")
			passAll(t, g)

			if len(asked) != 1 || asked[0].Player != 0 || !slices.Equal(optionObjects(asked[0]), []model.ObjectID{plains}) {
				t.Fatalf("choices to reveal = %+v, want one of player 0, of their Plains", asked)
			}
			towns := g.Permanents(0)
			if got := names(g, towns); !slices.Equal(got, []string{"Port Town"}) {
				t.Fatalf("Permanents(0) = %q, want Port Town", got)
			}
			if got, _ := g.IsTapped(towns[0]); got != tc.tapped {
				t.Errorf("IsTapped(Port Town) = %t, want %t", got, tc.tapped)
			}
		})
	}
}

// TestRule614_1c_ARevealLandLeavingTheBattlefieldAsksNothing checks 614.1c: the effect is about Port Town entering, so destroyed, it asks its controller to reveal nothing.
func TestRule614_1c_ARevealLandLeavingTheBattlefieldAsksNothing(t *testing.T) {
	t.Parallel()

	destroyLands := model.Sorcery(model.CopiableValues{Name: "Destroy Lands",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Destroy(ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)})...)
			})},
		},
	})
	var asked []choices.Choice
	cfg := engine.Config{Chooser: revealing(true, &asked), Catalog: mustCatalog(t, destroyLands)}
	g := mustStartAt(t, cfg, engine.Start{
		Turn: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Plains"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Port Town"}},
	})

	mustCastWithManaInPool(t, g, 0, "Destroy Lands")
	passAll(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Port Town") {
		t.Fatalf("Graveyard(0) = %q, want Port Town destroyed", got)
	}
	if len(asked) != 0 {
		t.Errorf("choices to reveal = %+v, want none", asked)
	}
}
