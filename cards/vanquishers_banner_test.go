package cards_test

import "testing"

// TestVanquishersBannerDrawsNothingForACreatureSpellOfAnotherType checks "Whenever you cast a creature spell of the chosen type, draw a card.".
func TestVanquishersBannerDrawsNothingForACreatureSpellOfAnotherType(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Bear"), chosenTypeStart([]string{"Vanquisher's Banner", "Grizzly Bears", "Merfolk of the Pearl Trident"}, "Forest", "Island"))
	mustCastAndResolve(t, g, "Vanquisher's Banner")

	mustCastAndResolve(t, g, "Merfolk of the Pearl Trident")
	if got := len(g.Library(0)); got != 2 {
		t.Errorf("len(Library(0)) = %d, want 2: a Merfolk spell isn't of the chosen type", got)
	}
}

// TestVanquishersBannerDrawsAsABearIsCast checks that the Banner draws for a Bear, and "Creatures you control of the chosen type get +1/+1.".
func TestVanquishersBannerDrawsAsABearIsCast(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Bear"), chosenTypeStart([]string{"Vanquisher's Banner", "Grizzly Bears"}, "Forest", "Island"))
	mustCastAndResolve(t, g, "Vanquisher's Banner")

	mustCastAndResolve(t, g, "Grizzly Bears")
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	if n, p := len(g.Library(0)), mustObject(t, g, bears).Power; n != 1 || p != 3 {
		t.Errorf("len(Library(0)), Object(Grizzly Bears).Power = %d, %d, want 1, 3", n, p)
	}
}
