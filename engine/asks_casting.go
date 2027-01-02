package engine

import (
	"mtg-engine/engine/internal/casting"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

func (g *asks) CanApply(source model.ObjectID, r model.ScopedRulesMod) bool {
	return g.casting.CheckRule(&g.world, g, source, r)
}

func (g *asks) FormsFrom(id model.ObjectID) []model.Form {
	return g.casting.FormsFrom(&g.world, id)
}

func (g *asks) MayPlayLand(p model.PlayerID, id model.ObjectID, face model.Form, effects []rules.Effect) bool {
	return g.casting.MayPlayLand(&g.world, g, p, id, face, effects)
}

func (g *asks) HiddenFrom(p model.PlayerID, id model.ObjectID) bool {
	return casting.HiddenFrom(&g.world, g, p, id)
}

func (g *asks) CanBeginFromHand(p model.PlayerID, id model.ObjectID) error {
	_, err := g.casting.CanBegin(&g.world, g, p, id, nil)
	return err
}

func (g *asks) ResetSpellsCast() { g.casting.ResetSpellsCast() }
