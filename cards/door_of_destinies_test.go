package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDoorOfDestiniesPumpsTheCreaturesOfTheTypeChosenForEachChargeCounter checks "As this artifact enters, choose a creature type.",
// "Whenever you cast a spell of the chosen type, put a charge counter on this artifact." and "Creatures you control of the chosen type get +1/+1 for each charge counter".
func TestDoorOfDestiniesPumpsTheCreaturesOfTheTypeChosenForEachChargeCounter(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Bear"), chosenTypeStart([]string{"Door of Destinies", "Grizzly Bears", "Grizzly Bears", "Merfolk of the Pearl Trident"}))
	mustCastAndResolve(t, g, "Door of Destinies")
	door := mustPermanentNamed(t, g, 0, "Door of Destinies").ID

	mustCastAndResolve(t, g, "Grizzly Bears")
	mustCastAndResolve(t, g, "Merfolk of the Pearl Trident")
	bears, merfolk := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, mustPermanentNamed(t, g, 0, "Merfolk of the Pearl Trident").ID
	if got := mustObject(t, g, door).Counters.Of(model.CounterKindCharge); got != 1 {
		t.Errorf("Object(Door of Destinies).Counters.Of(charge) = %d, want 1: the Merfolk isn't of the chosen type", got)
	}
	if p, tough, m := mustObject(t, g, bears).Power, mustObject(t, g, bears).Toughness, mustObject(t, g, merfolk).Power; p != 3 || tough != 3 || m != 1 {
		t.Errorf("Power, Toughness of the Bears, Power of the Merfolk = %d, %d, %d, want 3, 3, 1", p, tough, m)
	}
}

// TestDoorOfDestiniesThatChoseNothingPumpsNothing checks that a Door that didn't choose a type, as one that was on the battlefield from the start, has no chosen type (607.5a).
func TestDoorOfDestiniesThatChoseNothingPumpsNothing(t *testing.T) {
	t.Parallel()

	start := chosenTypeStart([]string{"Grizzly Bears"})
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Door of Destinies", Counters: model.CountersOf(model.CounterKindCharge, 2)})
	g := mustGameAt(t, start)

	mustCastAndResolve(t, g, "Grizzly Bears")
	door, bears := mustPermanentNamed(t, g, 0, "Door of Destinies").ID, mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	if p, n := mustObject(t, g, bears).Power, mustObject(t, g, door).Counters.Of(model.CounterKindCharge); p != 2 || n != 2 {
		t.Errorf("Object(Grizzly Bears).Power, Object(Door of Destinies).Counters.Of(charge) = %d, %d, want 2, 2", p, n)
	}
}
