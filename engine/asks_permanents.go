package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

func (g *asks) NoteEntered(events []model.Event) {
	g.permanents.NoteEntered(&g.world, events)
}

func (g *asks) NoteLeft(events []model.Event) []model.ObjectID {
	return g.permanents.NoteLeft(&g.world, events)
}

func (g *asks) NoteControlChanges() []objects.Controlled {
	return g.permanents.NoteControlChanges(&g.world)
}
