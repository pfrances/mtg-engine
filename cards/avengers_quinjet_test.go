package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAvengersQuinjetPutsOnlyAHeroCreatureCardOfTheHandOntoTheBattlefield checks "Whenever this Vehicle enters ..., choose one — You may put a Hero creature
// card from your hand onto the battlefield.".
func TestAvengersQuinjetPutsOnlyAHeroCreatureCardOfTheHandOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chooser engine.Chooser
		want    int
	}{
		{"taken", engine.DefaultChooser{}, 1},
		{"declined", decliner{declined: []model.Action{model.ActionPutOntoBattlefield}}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, test.chooser, mainPhase([]string{"Avengers Quinjet", "Grizzly Bears", "Director Nick Fury"}, forests(5)...))

			mustCastAndResolve(t, g, "Avengers Quinjet")

			if got := countNamed(g, 0, "Director Nick Fury"); got != test.want {
				t.Errorf("Director Nick Fury permanents = %d, want %d", got, test.want)
			}
			if got := countNamed(g, 0, "Grizzly Bears"); got != 0 {
				t.Errorf("Grizzly Bears permanents = %d, want 0", got)
			}
		})
	}
}

// TestAvengersQuinjetReturnsOnlyAHeroCreatureCardOfItsGraveyard checks "Return target Hero creature card from your graveyard to your hand.".
func TestAvengersQuinjetReturnsOnlyAHeroCreatureCardOfItsGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Avengers Quinjet"}, forests(5)...)
	s.Players[0].Graveyard = []string{"Director Nick Fury", "Grizzly Bears"}
	s.Players[1].Graveyard = []string{"The Thing"}
	g := mustGameChoosingAt(t, choosingMode(1), s)

	mustCastAndResolve(t, g, "Avengers Quinjet")

	mustInHand(t, g, "Director Nick Fury")
	if got := names(g, g.Graveyard(0)); len(got) != 1 || got[0] != "Grizzly Bears" {
		t.Errorf("Graveyard(0) = %q, want only Grizzly Bears", got)
	}
}

// TestAvengersQuinjetFindsNoTargetOutsideItsOwnHeroCreatureCards checks "Hero creature card from your graveyard": neither a Bear of its controller's nor an
// opponent's Hero.
func TestAvengersQuinjetFindsNoTargetOutsideItsOwnHeroCreatureCards(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Avengers Quinjet"}, forests(5)...)
	s.Players[0].Graveyard = []string{"Grizzly Bears"}
	s.Players[1].Graveyard = []string{"The Thing"}
	g := mustGameChoosingAt(t, choosingMode(1), s)

	mustCastAndResolve(t, g, "Avengers Quinjet")

	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("len(Hand(0)) = %d, want 0", got)
	}
}

// TestAvengersQuinjetTriggersAsItAttacksOnceCrewedWithPower3 checks "Flying", "Whenever this Vehicle ... attacks" and "Crew 3".
func TestAvengersQuinjetTriggersAsItAttacksOnceCrewedWithPower3(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Director Nick Fury"}, permanentsNamed("Avengers Quinjet", "Grizzly Bears", "Hill Giant")...)
	g := mustGameAt(t, s)
	quinjet := mustPermanentNamed(t, g, 0, "Avengers Quinjet")
	const crew = 2
	choices := engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Grizzly Bears").ID}}
	if err := g.ActivateAbility(0, quinjet.ID, crew, choices); err == nil {
		t.Errorf("ActivateAbility(crew with a power of 2) returned no error, want it refused")
	}
	choices.Paid = []model.ObjectID{mustPermanentNamed(t, g, 0, "Hill Giant").ID}
	mustActivate(t, g, "Avengers Quinjet", crew, choices)
	mustResolveStack(t, g)
	if !mustPermanentNamed(t, g, 0, "Avengers Quinjet").Keywords.Has(model.KeywordFlying) {
		t.Errorf("Avengers Quinjet doesn't have flying")
	}

	mustAttackWith(t, g, []string{"Avengers Quinjet"}, []model.PlayerID{1})

	if got := countNamed(g, 0, "Director Nick Fury"); got != 1 {
		t.Errorf("Director Nick Fury permanents = %d, want 1: the attack triggered the ability", got)
	}
}

// TestAvengersQuinjetReturnsNoHeroCardThatIsNoCreature checks "Hero creature card": a Hero card of another type stays.
func TestAvengersQuinjetReturnsNoHeroCardThatIsNoCreature(t *testing.T) {
	t.Parallel()

	// No printed card of the catalog is a Hero and no creature.
	relic := model.Permanent(model.CopiableValues{
		Name: "Test Hero Relic", Types: model.NewTypeSet(model.CardTypeKindred, model.CardTypeArtifact), Subtypes: model.ListOf("Hero"),
	})
	s := mainPhase([]string{"Avengers Quinjet"}, forests(5)...)
	s.Players[0].Graveyard = []string{"Test Hero Relic"}
	g := mustGameChoosingWith(t, choosingMode(1), s, relic)

	mustCastAndResolve(t, g, "Avengers Quinjet")

	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("Hand(0) = %q, want it empty", names(g, g.Hand(0)))
	}
}
