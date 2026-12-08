package engine_test

// #134: a spell or ability whose cost [engine.Action.Payable] reports payable is paid with priority, the game activating the mana abilities (601.2g) as it does for a spell cast as another resolves.

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule601_2g_ASpellCastWithPriorityIsPaidWithManaAbilities checks 601.2g, 605.3b: Glorious Anthem ({1}{W}{W}) is payable with Plains, Swamp and Chromatic Lantern,
// the Lantern and the Swamp adding the {W} the Plains alone can't, and casting it taps them for it without the player tapping any.
func TestRule601_2g_ASpellCastWithPriorityIsPaidWithManaAbilities(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Glorious Anthem")
	plains := engine.PutOntoBattlefield(g, 0, "Plains")
	swamp := engine.PutOntoBattlefield(g, 0, "Swamp")
	lantern := engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	wantOffers(t, g, "Glorious Anthem", castOffer{Way: engine.CastWay{From: model.ZoneHand}, Cost: manaCost(1, engine.ColorWhite, engine.ColorWhite), Payable: true})

	if err := g.CastSpell(0, inHand(t, g, 0, "Glorious Anthem"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Glorious Anthem) with a payable cost returned unexpected error: %v", err)
	}

	if got, want := names(g, g.Stack()), []string{"Glorious Anthem"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %v, want %v", got, want)
	}
	for _, id := range []engine.ObjectID{plains, swamp, lantern} {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(%s) after paying with it = false, want true", g.Name(id))
		}
	}
}

// TestRule601_2g_ASpellItCantPayForIsRefusedAndUntapsNothing checks 601.2g, 601.2h, 734: with Plains and Swamp, Glorious Anthem isn't payable, and the refused cast leaves them untapped.
func TestRule601_2g_ASpellItCantPayForIsRefusedAndUntapsNothing(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Glorious Anthem")
	plains := engine.PutOntoBattlefield(g, 0, "Plains")
	engine.PutOntoBattlefield(g, 0, "Swamp")
	wantOffers(t, g, "Glorious Anthem", castOffer{Way: engine.CastWay{From: model.ZoneHand}, Cost: manaCost(1, engine.ColorWhite, engine.ColorWhite)})

	if err := g.CastSpell(0, inHand(t, g, 0, "Glorious Anthem"), engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("CastSpell(0, Glorious Anthem) with {W}{B} error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if tapped, _ := g.IsTapped(plains); tapped {
		t.Errorf("IsTapped(Plains) after the refused cast = true, want false")
	}
}

// TestRule602_2_AnAbilityWithManaInItsCostIsPaidWithManaAbilities checks 602.2b, 601.2g: Equip {1} of Swiftfoot Boots, reported payable with a Plains, is paid by tapping it as the ability is activated.
func TestRule602_2_AnAbilityWithManaInItsCostIsPaidWithManaAbilities(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	gear := engine.PutOntoBattlefield(g, 0, "Swiftfoot Boots")
	plains := engine.PutOntoBattlefield(g, 0, "Plains")
	if !slices.ContainsFunc(g.Actions(0), func(a engine.Action) bool {
		return a.Kind == engine.ActionKindActivate && a.Object == gear && a.Payable
	}) {
		t.Fatalf("Actions(0) = %v, want the equip ability of Swiftfoot Boots payable", g.Actions(0))
	}

	if err := equip(g, gear, bears); err != nil {
		t.Fatalf("ActivateAbility(0, Swiftfoot Boots) with a Plains returned unexpected error: %v", err)
	}

	if tapped, _ := g.IsTapped(plains); !tapped {
		t.Errorf("IsTapped(Plains) after paying equip with it = false, want true")
	}
}
