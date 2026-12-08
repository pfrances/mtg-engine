package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// manaLeakOnBears has player 0, who controls the lands, cast Grizzly Bears ({1}{G}), the game tapping two of their lands for it, and player 1 counter it with Mana Leak,
// which resolves. The players choose with the chooser; nil is DefaultChooser. It returns the game and player 0's lands.
func manaLeakOnBears(t *testing.T, chooser engine.Chooser, lands ...string) (*engine.Game, []engine.ObjectID) {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, chooser)
	var ids []engine.ObjectID
	for _, name := range lands {
		ids = append(ids, engine.PutOntoBattlefield(g, 0, name))
	}
	if err := g.CastSpell(0, engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	bears := g.Stack()[0]
	g.PassPriority() // player 1 receives priority
	mustCastWith(t, g, 1, "Mana Leak", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, engine.ColorBlue, engine.ColorColorless)
	passAll(g) // Mana Leak resolves
	return g, ids
}

// asksToPayMana returns a chooser that answers whether to pay mana as an effect asks with pays, counting the questions in asked, and chooses everything else as DefaultChooser does.
func asksToPayMana(pays bool, asked *int) engine.Chooser {
	return picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionPayMana || len(c.Options) == 0 || c.Options[0].Kind != engine.OptionKindDo {
			return nil
		}
		*asked++
		if pays {
			return []int{0}
		}
		return []int{}
	}}
}

// TestRule608_2d_ManaLeakCountersWhenItsControllerCantPay checks 118.12a, 608.2d: Mana Leak's target's controller, with no mana and no land untapped, can't pay {3},
// so they aren't asked to, and Grizzly Bears is countered.
func TestRule608_2d_ManaLeakCountersWhenItsControllerCantPay(t *testing.T) {
	t.Parallel()

	asked := 0
	g, _ := manaLeakOnBears(t, asksToPayMana(true, &asked), "Forest", "Forest")

	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if asked != 0 {
		t.Errorf("player 0 was asked to pay %d times, want 0: they can't pay {3}", asked)
	}
}

// TestRule117_1d_ManaLeaksCostIsPaidWithManaAbilitiesAsItResolves checks 117.1d, 605.3a, 118.12a: Grizzly Bears' controller pays Mana Leak's {3} as it resolves,
// tapping their three untapped Forests for it, and Grizzly Bears isn't countered: it resolves.
func TestRule117_1d_ManaLeaksCostIsPaidWithManaAbilitiesAsItResolves(t *testing.T) {
	t.Parallel()

	asked := 0
	g, forests := manaLeakOnBears(t, asksToPayMana(true, &asked), "Forest", "Forest", "Forest", "Forest", "Forest")

	if asked != 1 {
		t.Errorf("player 0 was asked to pay %d times, want 1", asked)
	}
	for _, id := range forests {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(Forest %d) = false, want true: two paid for Grizzly Bears, three for Mana Leak", id)
		}
	}
	if got, want := names(g, g.Stack()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %q, want %q", got, want)
	}
	passAll(g) // Grizzly Bears resolves
	if !slices.Contains(permanentNames(g, 0), "Grizzly Bears") {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears", permanentNames(g, 0))
	}
}

// TestRule118_12a_ManaLeakCountersWhenItsControllerDeclinesToPay checks 118.12a: Grizzly Bears' controller could pay Mana Leak's {3} with their Forests, but declines,
// so Grizzly Bears is countered and their Forests stay untapped.
func TestRule118_12a_ManaLeakCountersWhenItsControllerDeclinesToPay(t *testing.T) {
	t.Parallel()

	asked := 0
	g, forests := manaLeakOnBears(t, asksToPayMana(false, &asked), "Forest", "Forest", "Forest", "Forest", "Forest")

	if asked != 1 {
		t.Errorf("player 0 was asked to pay %d times, want 1", asked)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	untapped := 0
	for _, id := range forests {
		if tapped, _ := g.IsTapped(id); !tapped {
			untapped++
		}
	}
	if untapped != 3 {
		t.Errorf("%d Forests untapped, want 3: only Grizzly Bears was paid for", untapped)
	}
}

// TestRule605_3a_ManaLeaksCostIsPaidWithAManaAbilityThatDealsDamage checks 605.3a, 117.1d: Grizzly Bears' controller pays Mana Leak's {3} with Ancient Tomb and a Forest,
// which casting the Bears never taps Ancient Tomb for, and Ancient Tomb deals them 2 damage. Grizzly Bears resolves.
func TestRule605_3a_ManaLeaksCostIsPaidWithAManaAbilityThatDealsDamage(t *testing.T) {
	t.Parallel()

	g, lands := manaLeakOnBears(t, nil, "Forest", "Forest", "Ancient Tomb", "Forest")

	for i, id := range lands {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(%s, land %d) = false, want true", g.Name(id), i)
		}
	}
	if got, want := g.Life(0), g.Life(2)-2; got != want { // player 2 is at the starting life total
		t.Errorf("Life(0) = %d, want %d: Ancient Tomb deals 2 damage", got, want)
	}
	passAll(g) // Grizzly Bears resolves
	if !slices.Contains(permanentNames(g, 0), "Grizzly Bears") {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears", permanentNames(g, 0))
	}
}
