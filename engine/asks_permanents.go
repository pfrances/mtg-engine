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

func (g *asks) Controls(p model.PlayerID, id model.ObjectID) bool {
	return permanents.Controls(&g.world, p, id)
}

func (g *asks) IsSummoningSick(id model.ObjectID) bool {
	return permanents.IsSummoningSick(&g.world, id)
}

func (g *asks) SetTapped(id model.ObjectID, tapped bool) {
	permanents.SetTapped(&g.world, g, id, tapped)
}

func (g *asks) Exert(p model.PlayerID, id model.ObjectID) { g.permanents.Exert(&g.world, g, p, id) }

func (g *asks) CanBeDestroyed(id model.ObjectID) bool {
	return permanents.CanBeDestroyed(&g.world, id)
}

func (g *asks) Destroying(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange {
	return permanents.Destroying(&g.world, ms, ids...)
}

func (g *asks) Sacrificing(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange {
	return permanents.Sacrificing(&g.world, ms, ids...)
}

func (g *asks) SupposeTapped(ids []model.ObjectID, read func()) {
	permanents.SupposeTapped(&g.world, ids, func() { g.world.Effects.SupposeLapsed(&g.world, g, read) })
}

func (g *asks) Sacrifice(ids ...model.ObjectID) {
	g.permanents.Sacrifice(&g.world, g, ids...)
}

func (g *asks) ForgetTurnPermanents() { g.permanents.ForgetTurnPermanents() }

func (g *asks) Untap(p model.PlayerID) { g.permanents.Untap(&g.world, g, p) }
