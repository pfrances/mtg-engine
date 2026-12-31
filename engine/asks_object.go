package engine

import "mtg-engine/model"

func (g *asks) IsGoaded(id model.ObjectID) bool { return (*Game)(g).IsGoaded(id) }
