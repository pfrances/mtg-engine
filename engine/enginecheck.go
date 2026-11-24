//go:build enginecheck

package engine

import (
	"fmt"
	"reflect"
)

// checkTable panics if the characteristics worked out since something last changed aren't those computed from scratch: something changed without [Game.changed].
func (g *Game) checkTable() {
	want := g.computeTable()
	for i := range want.rows {
		if got := &g.table.rows[i]; !got.equal(&want.rows[i]) {
			panic(fmt.Sprintf("stale characteristics of object %d: %+v, want %+v", got.id, got.c, want.rows[i].c)) //nolint:forbidigo // the check is a build of its own, for tests
		}
	}
}

// equal reports whether the rows are the same: the functions abilities hold are the same if the abilities, which the engine points to, are.
func (r *row) equal(other *row) bool {
	if r.id != other.id || r.c.Abilities.Len() != other.c.Abilities.Len() {
		return false
	}
	for i, a := range r.c.Abilities.All() {
		if other.c.Abilities.At(i) != a { // the engine's abilities are pointers, keyword abilities numbers
			return false
		}
	}
	a, b := r.c, other.c
	a.Abilities, b.Abilities = b.Abilities, b.Abilities
	return reflect.DeepEqual(a, b)
}
