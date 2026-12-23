package testcards_test

import (
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/cards"
	"mtg-engine/internal/testcards"
	"mtg-engine/model"
)

// TestFixturesAreAsPrinted checks that a fixture is the real printed card of its name (docs/cards.md): the whole card, its abilities included, is that of package cards (#179).
// What a function of a card does isn't compared, only that both have one: the tests that play the fixture check it.
func TestFixturesAreAsPrinted(t *testing.T) {
	t.Parallel()

	printed := map[string]*model.OracleCard{}
	for _, c := range cards.All() {
		printed[c.Front().Name] = c
	}
	unexported := cmp.Exporter(func(reflect.Type) bool { return true })
	isFunc := func(p cmp.Path) bool { return p.Last().Type().Kind() == reflect.Func }
	functions := cmp.FilterPath(isFunc, cmp.Comparer(func(a, b any) bool { return reflect.ValueOf(a).IsNil() == reflect.ValueOf(b).IsNil() }))
	for _, got := range testcards.All() {
		name := got.Front().Name
		want, ok := printed[name]
		if !ok {
			t.Errorf("All() holds %s, which package cards doesn't: want a card to compare it to", name)
			continue
		}
		if diff := cmp.Diff(want, got, unexported, functions); diff != "" {
			t.Errorf("All() holds %s unlike the card of package cards (-want +got):\n%s", name, diff)
		}
	}
}
