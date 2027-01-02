package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const dragonMan = "Dragon Man, Reformed Robot"

// TestDragonMansPowerIsTheGreatestNoncreatureManaValueYouHave checks "Dragon Man's power is equal to the greatest mana value among noncreature permanents you control and
// noncreature cards in your graveyard." (604.3, 613.4a): neither a creature nor an opponent's permanent counts, and its toughness stays the 5 printed.
func TestDragonMansPowerIsTheGreatestNoncreatureManaValueYouHave(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, append(permanentsNamed(dragonMan, "Sol Ring", "Glorious Anthem", "Hill Giant"), opponents("Gilded Lotus")...)...)
	g := mustGameAt(t, s)
	o := mustPermanentNamed(t, g, 0, dragonMan)

	if power, toughness := o.Power, o.Toughness; power != 4 || toughness != 6 {
		t.Errorf("Dragon Man is %d/%d, want 4/6: Glorious Anthem's mana value 3, and its +1/+1", power, toughness)
	}
}

// TestDragonMansPowerCountsTheGraveyardAndHoldsThere checks that noncreature cards in its controller's graveyard count, and that the ability functions in the graveyard too (604.3, 113.6a).
func TestDragonMansPowerCountsTheGraveyardAndHoldsThere(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Sol Ring")...)
	s.Players[0].Graveyard = []string{dragonMan, "Gilded Lotus", "Colossal Dreadmaw"}
	g := mustGameAt(t, s)
	o := mustObject(t, g, g.Graveyard(0)[0])

	if power, toughness := o.Power, o.Toughness; power != 5 || toughness != 5 {
		t.Errorf("Dragon Man in the graveyard is %d/%d, want 5/5: Gilded Lotus's mana value 5", power, toughness)
	}
}

// TestColossalCloneMasterCopyingDragonManIsTheSizeOfItsOwnAbility checks that a copy given its own power and toughness doesn't copy the characteristic-defining
// ability that defines the power of Dragon Man (707.9d): it is the size of the two differently named lands.
func TestColossalCloneMasterCopyingDragonManIsTheSizeOfItsOwnAbility(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, copying{}, mainPhase([]string{"Colossal Clone Master"},
		permanentsNamed(dragonMan, "Gilded Lotus", "Island", "Island", "Island", "Forest", "Forest", "Forest")...))

	mustCastFromHandAndResolve(t, g)

	permanents := g.Permanents(0)
	clone := mustObject(t, g, permanents[len(permanents)-1])
	if clone.Name != dragonMan || clone.Power != 2 || clone.Toughness != 2 {
		t.Errorf("the copy is %q %d/%d, want Dragon Man 2/2", clone.Name, clone.Power, clone.Toughness)
	}
}

// TestDragonManIsCastFromTheGraveyardByDiscardingACard checks "You may cast this card from your graveyard by discarding a card in addition to paying its other costs." (601.2b, 118.8).
func TestDragonManIsCastFromTheGraveyardByDiscardingACard(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Island"}, append(lands("Plains", 2), lands("Island", 2)...)...)
	s.Players[0].Graveyard = []string{dragonMan}
	g := mustGameAt(t, s)

	if err := g.CastSpell(0, g.Graveyard(0)[0], engine.CastChoices{Paid: []model.ObjectID{g.Hand(0)[0]}}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, dragonMan)
	if got, want := names(g, g.Graveyard(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got := tappedPermanents(g); got != 4 {
		t.Errorf("tappedPermanents() = %d, want the 4 lands of {2}{W}{U}", got)
	}
}

// TestDragonManCannotBeCastFromTheGraveyardWithNoCardToDiscard checks that the discard is part of the cost, which is paid whole or not at all (601.2h).
func TestDragonManCannotBeCastFromTheGraveyardWithNoCardToDiscard(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, append(lands("Plains", 2), lands("Island", 2)...)...)
	s.Players[0].Graveyard = []string{dragonMan}
	g := mustGameAt(t, s)

	if err := g.CastSpell(0, g.Graveyard(0)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell() returned no error, want one: no card to discard")
	}
}

// TestDragonManIsCastFromTheHandWithoutDiscarding checks that the discard is the cost of casting it from the graveyard alone.
func TestDragonManIsCastFromTheHandWithoutDiscarding(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{dragonMan, "Island"}, append(lands("Plains", 2), lands("Island", 2)...)...))

	mustCastAndResolve(t, g, dragonMan)

	if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
