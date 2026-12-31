package continuous

import "slices"

// supposing is what ending the effects of a supposed state reads of the game, and writes.
type supposing interface {
	changes
	tables
}

// Conditional reports whether an effect lasts "for as long as" a condition (611.2b).
func (ce *Effects) Conditional() bool {
	return slices.ContainsFunc(ce.effects, func(e effect) bool { return e.until.asLongAs != nil })
}

// SupposeLapsed calls read with the effects ended whose "for as long as" condition doesn't hold in the game as it is supposed to be, as [Effects.EndAt] would end them
// as a batch closed (611.2b), and leaves them all going on. It is for a state the layers suppose ([layers.Layers.Suppose]), which undoes what they are told here.
func (ce *Effects) SupposeLapsed(w supposing, g Asks, read func()) {
	if !ce.Conditional() {
		read()
		return
	}
	going := ce.effects
	for {
		table := w.BattlefieldLayers()
		kept := slices.DeleteFunc(slices.Clone(ce.effects), func(e effect) bool { return e.until.asLongAs != nil && !e.holds(g, table) })
		if len(kept) == len(ce.effects) {
			break
		}
		ce.effects = kept
		w.LayersChanged() // one that ended may have held up the condition of another
	}
	read()
	ce.effects = going
}
