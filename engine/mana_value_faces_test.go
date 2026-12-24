package engine_test

// The mana value of a double-faced object, by the face that is up and the zone it is in (202.3b, 712.6).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestRule712_6a_ADoubleFacedCardOffTheStackAndBattlefieldHasItsFrontFacesManaValue checks 712.6a, 202.3: in a hand, a library and a graveyard,
// a nonmodal and a modal double-faced card have their front face's mana value.
func TestRule712_6a_ADoubleFacedCardOffTheStackAndBattlefieldHasItsFrontFacesManaValue(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	for _, c := range []struct {
		name string
		want int
	}{{lunarchVeteran, 1}, {valentin, 1}} {
		hand := engine.PutInHand(g, 0, c.name)[0]
		engine.PutOnTopOfLibrary(g, 0, c.name)
		library := lastIn(g.Library(0))
		engine.PutInGraveyard(g, 0, c.name)
		graveyard := lastIn(g.Graveyard(0))
		for zone, id := range map[string]model.ObjectID{"hand": hand, "library": library, "graveyard": graveyard} {
			if got := engine.ManaValue(g, id); got != c.want {
				t.Errorf("ManaValue(%s in the %s) = %d, want %d", c.name, zone, got, c.want)
			}
			if got := g.Name(id); got != c.name {
				t.Errorf("Name(%s in the %s) = %q, want the front face's", c.name, zone, got)
			}
		}
	}
}

// TestRule712_6e_AModalDoubleFacedBackFaceHasItsOwnManaValue checks 712.6e, 202.3: Lisette cast as the back face of Valentin has its own mana value, 4,
// as a spell and as a permanent, and not the front face's.
func TestRule712_6e_AModalDoubleFacedBackFaceHasItsOwnManaValue(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutInHand(g, 0, valentin)[0]
	mustCastID(t, g, 0, id, engine.CastChoices{Way: spellcast.Way{Form: model.FormBackFace}}, G, G, B, B)
	if got := engine.ManaValue(g, lastIn(g.Stack())); got != 4 {
		t.Errorf("ManaValue(Lisette spell) = %d, want 4", got)
	}
	mustResolveStack(t, g)
	if got := engine.ManaValue(g, lastIn(g.Permanents(0))); got != 4 {
		t.Errorf("ManaValue(Lisette permanent) = %d, want 4", got)
	}
}
