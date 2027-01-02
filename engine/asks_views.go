package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/resolving"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/model"
)

func (g *asks) ResolvingSight(id model.ObjectID) resolving.Sight {
	return (*targetingView)((*Game)(g).viewOf(id))
}

// Resolution returns the resolution of the spell or ability, which its instructions are followed in (608.2c).
func (g *asks) Resolution(id model.ObjectID) resolving.Resolution {
	return &resolution{view: *(*Game)(g).viewOf(id), object: id}
}

// effectsView is a view as the effects ask it: a type of its own, so that the views cards are given have no such method.
type effectsView view

func (v *effectsView) Matches(f *model.ObjectFilter, id model.ObjectID) bool {
	return (*view)(v).matches(f, id)
}

// targetingView is a view as targeting asks it: a type of its own, so that the views cards are given have no such method.
type targetingView view

func (v *targetingView) Cards() model.View { return (*view)(v) }
func (v *targetingView) Matches(f *model.ObjectFilter, id model.ObjectID) bool {
	return (*view)(v).matches(f, id)
}

func (g *asks) Sight(source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) targeting.Sight {
	return (*targetingView)((*Game)(g).viewAs(source, as, you, x))
}

func (g *asks) SightOf(id model.ObjectID) targeting.Sight {
	return (*targetingView)((*Game)(g).viewOf(id))
}

func (g *asks) Matcher(source model.ObjectID, you model.PlayerID) continuous.ScopeMatcher {
	return (*effectsView)((*Game)(g).view(source, you))
}

func (g *asks) ViewTracking(source model.ObjectID, you model.PlayerID, table []layers.Row) model.View {
	return &view{g: (*Game)(g), source: source, you: you, table: table, tracking: true}
}

func (g *asks) ViewEntering(source model.ObjectID, you model.PlayerID, entering *layers.Row) model.View {
	return &view{g: (*Game)(g), source: source, you: you, asIf: entering}
}

// attachingView is a view as the attaching asks it: a type of its own, so that the views cards are given have no such method.
type attachingView view

func (v *attachingView) Matches(f *model.ObjectFilter, id model.ObjectID) bool {
	return (*view)(v).matches(f, id)
}

func (g *asks) ViewOfAttachment(source model.ObjectID, st layers.ObjectState) model.View {
	return (*Game)(g).viewAs(source, st, st.Controller, 0)
}

func (g *asks) ViewToAttach(source model.ObjectID, st layers.ObjectState) layers.Matcher {
	return (*attachingView)((*Game)(g).viewAs(source, st, st.Controller, 0))
}

func (g *asks) Replacing(source model.ObjectID, you model.PlayerID, affected model.ObjectID, entering *layers.Row) model.Replacing {
	return newApplying((*Game)(g), source, you, affected, entering)
}
