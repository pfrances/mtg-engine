package cards_test

import (
	"reflect"
	"testing"

	"mtg-engine/cards"
)

// TestAbilitiesKeepNoState checks that the type of each ability has no field that could hold a value, so that games that share a card share no state through it.
func TestAbilitiesKeepNoState(t *testing.T) {
	t.Parallel()

	for _, card := range cards.All() {
		front := card.Front()
		for _, a := range front.Triggered {
			if typ := a.Type(); typ.Size() != 0 {
				t.Errorf("%s: %s holds %d bytes, want none", front.Name, typ, typ.Size())
			}
		}
		if spell, ok := front.Spell(); ok {
			if typ := reflect.TypeOf(spell); typ.Size() != 0 {
				t.Errorf("%s: %s holds %d bytes, want none", front.Name, typ, typ.Size())
			}
		}
	}
}
