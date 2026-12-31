package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/model"
)

func (g *asks) ControlledBy(p model.PlayerID) []model.ObjectID {
	return permanents.ControlledBy(&g.world, p)
}

func (g *asks) NoteEntered(events []model.Event) {
	g.permanents.NoteEntered(&g.world, events)
}

func (g *asks) NoteLeft(events []model.Event) []model.ObjectID {
	return g.permanents.NoteLeft(&g.world, events)
}

func (g *asks) NoteControlChanges() []objects.Controlled {
	return g.permanents.NoteControlChanges(&g.world)
}
