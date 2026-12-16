package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// replacementPort is the game as the replacement of an event asks it.
type replacementPort Game

func (g *replacementPort) Kept() *replacement.Before  { return g.batch.readBefore() }
func (g *replacementPort) Keep(b *replacement.Before) { g.batch.keepBefore(b) }
func (g *replacementPort) Battlefield() []ObjectID    { return g.objects.Battlefield() }

func (g *replacementPort) AppendResolutions(rs []replacement.Scoped) []replacement.Scoped {
	return g.effects.appendReplacements(rs)
}

func (g *replacementPort) Zone(id ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *replacementPort) State(id ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}
func (g *replacementPort) Owner(id ObjectID) PlayerID   { return g.objects.Owner(id) }
func (g *replacementPort) IsCommander(id ObjectID) bool { return g.objects.IsCommander(id) }
func (g *replacementPort) CastReplacements(id ObjectID) []replacement.Of[model.ProposedMove] {
	return g.objects.Object(id).Cast().Replacements
}

func (g *replacementPort) CharacteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *replacementPort) WatchesItselfIn(id ObjectID, form model.Form) bool {
	return g.layers.Copiable((*layersPort)(g), id, form).WatchesItself
}

func (g *replacementPort) CopiedFace(as *model.EntersAsCopy) *cardtext.Face {
	return g.zoneChanges.copiedFace((*zoneChangesPort)(g), as)
}

func (g *replacementPort) WatchesItself(id ObjectID) bool {
	return g.layers.Copiable((*layersPort)(g), id, g.objects.Object(id).Form).WatchesItself
}

func (g *replacementPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *replacementPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }

func (g *replacementPort) Active() PlayerID                 { return g.turn.Active() }
func (g *replacementPort) APNAPRank(active, p PlayerID) int { return g.players.APNAPRank(active, p) }

func (g *replacementPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *replacementPort) Replacing(source ObjectID, you PlayerID, affected ObjectID) model.Replacing {
	return &applying{view: (*Game)(g).viewValue(source, you), affected: affected}
}

func (g *replacementPort) Chosen(c Choice) []int { return (*Game)(g).chosen(c) }

func (g *replacementPort) HasEffect(id cardtext.EffectID) bool {
	_, ok := g.effects.effectIndex(id)
	return ok
}
func (g *replacementPort) ShieldLeft(from cardtext.EffectID) int { return g.effects.shieldLeft(from) }
func (g *replacementPort) ReduceShield(from cardtext.EffectID, n int) {
	g.effects.reduceShield((*effectsPort)(g), from, n)
}
