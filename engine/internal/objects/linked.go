package objects

import "mtg-engine/model"

// Link links the object to the source, one of whose linked abilities acted on it (607.1).
func (t *Table) Link(id, source model.ObjectID) { t.byID[id].linkedTo = source }

// LinkedTo returns the objects in exile, then on the battlefield, linked to the source ([Table.Link]).
func (t *Table) LinkedTo(source model.ObjectID) []model.ObjectID {
	var linked []model.ObjectID
	for _, zone := range [][]model.ObjectID{t.exile, t.battlefield} {
		for _, id := range zone {
			if t.byID[id].linkedTo == source {
				linked = append(linked, id)
			}
		}
	}
	return linked
}
