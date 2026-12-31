package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// replacementPort is the game as the replacement of an event asks it.
type replacementPort Game

func (g *replacementPort) Kept() *replacement.Before     { return g.world.Batch.Before() }
func (g *replacementPort) Keep(b *replacement.Before)    { g.world.Batch.KeepBefore(b) }
func (g *replacementPort) Battlefield() []model.ObjectID { return g.world.Battlefield() }
func (g *replacementPort) Emblems() []model.ObjectID     { return g.world.Emblems() }

func (g *replacementPort) BattlefieldAndGraveyards() (ids []model.ObjectID, onBattlefield int) {
	return g.world.Objects.BattlefieldAndGraveyards()
}

func (g *replacementPort) AppendResolutions(rs []replacement.Scoped) []replacement.Scoped {
	return g.world.Effects.AppendReplacements(rs)
}

func (g *replacementPort) Zone(id model.ObjectID) model.Zone { return g.world.Zone(id) }
func (g *replacementPort) State(id model.ObjectID) layers.ObjectState {
	return g.world.Objects.Object(id).ObjectState
}
func (g *replacementPort) Owner(id model.ObjectID) model.PlayerID { return g.world.Owner(id) }
func (g *replacementPort) IsCommander(id model.ObjectID) bool     { return g.world.Objects.IsCommander(id) }
func (g *replacementPort) CastReplacements(id model.ObjectID) []replacement.Of[model.ProposedZoneChange] {
	return g.world.Objects.Object(id).Cast().Replacements
}

func (g *replacementPort) CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *replacementPort) WatchesItselfIn(id model.ObjectID, form model.Form) bool {
	return g.world.Layers.Copiable((*layersPort)(g), id, form).WatchesItself
}

func (g *replacementPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return g.world.Characteristics(id)
}
func (g *replacementPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }

func (g *replacementPort) Active() model.PlayerID       { return g.world.Turn.Active() }
func (g *replacementPort) InGame(p model.PlayerID) bool { return g.world.InGame(p) }
func (g *replacementPort) NextInGame(p model.PlayerID) model.PlayerID {
	return g.world.Players.NextInGame(p)
}
func (g *replacementPort) APNAPRank(active, p model.PlayerID) int {
	return g.world.Players.APNAPRank(active, p)
}

func (g *replacementPort) ViewEntering(source model.ObjectID, you model.PlayerID, entering *layers.Row) model.View {
	return &view{g: (*Game)(g), source: source, you: you, asIf: entering}
}

func (g *replacementPort) Replacing(source model.ObjectID, you model.PlayerID, affected model.ObjectID, entering *layers.Row) model.Replacing {
	return newApplying((*Game)(g), source, you, affected, entering)
}

func (g *replacementPort) Chosen(c choices.Choice) []int { return (*Game)(g).chosen(c) }

func (g *replacementPort) HasEffect(id cardtext.EffectID) bool {
	_, ok := g.world.Effects.Index(id)
	return ok
}
func (g *replacementPort) ShieldLeft(from cardtext.EffectID) int {
	return g.world.Effects.ShieldLeft(from)
}
func (g *replacementPort) ReduceShield(from cardtext.EffectID, n int) {
	g.world.Effects.ReduceShield((*effectsPort)(g), from, n)
}
