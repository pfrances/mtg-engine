package layers

import (
	"slices"

	"mtg-engine/model"
)

// underWay is what the computations of tables under way share: the rows of the objects off the battlefield they compute. The values of a table's effects may read such an object,
// whose own computation reads others, or the first again, as Soulless One cards in graveyards count one another (604.3, 613.1): each is computed once
// until the outermost computation ends, and read meanwhile as the layers have made it so far, as a table's objects are by its own effects (613.8a).
// Nothing changes the game while a table is computed, so what one of them computed stands for the others, but for a loop of powers or toughnesses read back,
// which would be answered by the order they are asked in.
type underWay struct {
	// depth counts the computations under way, one within another.
	depth int
	off   []Row
}

// begin notes the rows of the objects off the battlefield of a table about to be computed, until what it returns is called.
func (u *underWay) begin(off []Row) (end func()) {
	u.depth++
	u.off = append(u.off, off...)
	return func() {
		if u.depth--; u.depth == 0 {
			u.off = nil // not kept for the next: a clone of the game would share its array
		}
	}
}

// read returns the characteristics of the object in the state, if a computation under way computes them, nil otherwise.
func (u *underWay) read(id model.ObjectID, st ObjectState) *Characteristics {
	i := slices.IndexFunc(u.off, func(r Row) bool { return r.ID == id && r.State == st })
	if i < 0 {
		return nil
	}
	return u.off[i].Characteristics
}
