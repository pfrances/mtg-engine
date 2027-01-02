package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// decliner declines the actions an instruction says its player may do, and makes every other choice as [engine.DefaultChooser] does.
type decliner struct {
	engine.DefaultChooser

	declined []model.Action
}

func (d decliner) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, ok bool) {
	if slices.Contains(d.declined, c.Purpose.Action) {
		return nil, true
	}
	return d.DefaultChooser.Choose(v, c)
}

// TestCommanderSpockCastsOrPutsTheTopCardOrDrawsIt checks "reveal the top card of your library. You may cast that card without paying its mana cost if that spell's mana value
// is equal to or less than the number of differently named lands you control. If it's a land card, you may put it onto the battlefield tapped. If that card is still
// on top of your library, draw a card." (201.2b).
func TestCommanderSpockCastsOrPutsTheTopCardOrDrawsIt(t *testing.T) {
	t.Parallel()

	noCast := decliner{declined: []model.Action{model.ActionCast}}
	noPut := decliner{declined: []model.Action{model.ActionPutOntoBattlefield}}
	for _, tc := range []struct {
		name    string
		lands   []string
		top     string
		chooser engine.Chooser
		hand    []string
		entered []string // the permanents the card became
	}{
		{name: "mana_value_of_differently_named_lands", lands: []string{"Island", "Forest"}, top: "Grizzly Bears", entered: []string{"Grizzly Bears"}},
		{name: "lands_of_one_name", lands: []string{"Island", "Island"}, top: "Grizzly Bears", hand: []string{"Grizzly Bears"}},
		{name: "mana_value_above", lands: []string{"Island", "Forest", "Swamp"}, top: "Hill Giant", hand: []string{"Hill Giant"}},
		{name: "declined_cast", lands: []string{"Island", "Forest"}, top: "Grizzly Bears", chooser: noCast, hand: []string{"Grizzly Bears"}},
		{name: "land", top: "Mountain", entered: []string{"Mountain"}},
		{name: "declined_land", top: "Mountain", chooser: noPut, hand: []string{"Mountain"}},
		{name: "declined_adventure", lands: []string{"Island", "Forest", "Swamp"}, top: "Midgar, City of Mako", chooser: noCast, entered: []string{"Midgar, City of Mako"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			battlefield := []engine.Permanent{{Card: "Commander Spock"}}
			for _, land := range tc.lands {
				battlefield = append(battlefield, engine.Permanent{Card: land})
			}
			g := mustGameChoosingAt(t, tc.chooser, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Plains", tc.top)}, {Life: 20}},
				Battlefield: battlefield,
			})

			mustAttackWithFirstAndResolve(t, g)

			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.hand)
			}
			permanents := g.Permanents(0)[1+len(tc.lands):]
			if got := names(g, permanents); !slices.Equal(got, tc.entered) {
				t.Fatalf("new permanents of player 0 = %q, want %q", got, tc.entered)
			}
			for _, id := range permanents {
				if o, _ := g.Object(id); o.Tapped != o.Types.Has(model.CardTypeLand) {
					t.Errorf("%s is tapped = %t, want the land alone tapped", mustObject(t, g, id).Name, o.Tapped)
				}
			}
		})
	}
}

// TestCommanderSpockOffersTheSpellOfALandCardWithAnAdventure checks "You may cast that card without paying its mana cost if that spell's mana value is equal to or less than
// the number of differently named lands you control.", a sentence of its own: Midgar is a land card, and Reactor Raid a spell it can be cast as (716.3a).
func TestCommanderSpockOffersTheSpellOfALandCardWithAnAdventure(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Plains", "Midgar, City of Mako")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Commander Spock"}, {Card: "Forest"}, {Card: "Island"}, {Card: "Swamp"}},
	})

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: g.Permanents(0)[0], Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Commander Spock) returned unexpected error: %v", err)
	}
	passRound(t, g)

	if got, want := names(g, g.Stack()), []string{"Reactor Raid"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("len(Hand(0)) = %d, want 0: the card is no longer on top of the library", got)
	}
}

// TestCommanderSpockRevealsTheTopCardAsItEnters checks "Whenever Commander Spock enters or attacks".
func TestCommanderSpockRevealsTheTopCardAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Commander Spock"}, Library: engine.NewLibrary("Plains", "Mountain")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Forest"}, {Card: "Plains"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}},
	})

	mustCastFromHandAndResolve(t, g)

	permanents := g.Permanents(0)
	if got := mustObject(t, g, permanents[len(permanents)-1]).Name; got != "Mountain" {
		t.Errorf("the last permanent of player 0 is %s, want Mountain", got)
	}
}
