package layers

import "mtg-engine/model"

// graveyardSources returns the cards in graveyards with a static ability that affects other objects from there (113.6b), as Anger's, none in most games.
// A card in a graveyard has the face of its entry up, as no other is up there (709.4, 712.8a), so this reads no effect.
func graveyardSources(g board) []model.ObjectID {
	var sources []model.ObjectID
	for p := range g.Count() {
		for _, id := range g.Graveyard(p) {
			if g.Layered(id).Entry.ReachesFromGraveyard {
				sources = append(sources, id)
			}
		}
	}
	return sources
}
