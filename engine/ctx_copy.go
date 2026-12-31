package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

func (r *resolution) CreateTokenCopies(of model.ObjectID, except func(v *model.CopiableValues), players ...model.PlayerID) []model.ObjectID {
	if r.over {
		return nil
	}
	if len(players) == 0 {
		players = []model.PlayerID{r.you}
	}
	players = slices.DeleteFunc(slices.Clone(players), func(p model.PlayerID) bool { return !r.g.world.Players.InGame(p) })
	def := cardtext.CompileCopy(layers.Copied(r.g.characteristics(of), except))
	return r.createTokens(def, model.Entering{}, players)
}

func (r *resolution) CreateTokenCopiesAttacking(of model.ObjectID, defending ...model.PlayerID) []model.ObjectID {
	if r.over {
		return nil
	}
	r.g.world.Batch.Begin() // what triggers on the tokens entering sees them attacking
	defer r.g.world.End((*asks)(r.g))
	def := cardtext.CompileCopy(layers.Copied(r.g.characteristics(of), nil))
	tokens := r.createTokens(def, model.Entering{Tapped: true}, slices.Repeat([]model.PlayerID{r.you}, len(defending)))
	for i, token := range tokens {
		r.g.combat.PutAttackingAt(&r.g.world, (*asks)(r.g), token, defending[i])
	}
	return tokens
}

func (r *resolution) BecomeCopy(until model.Duration, permanent, of model.ObjectID, except func(v *model.CopiableValues)) {
	if r.over {
		return
	}
	face := cardtext.NewFace(layers.Copied(r.g.characteristics(of), except))
	r.g.world.Objects.NoteCopy(permanent, face)
	r.g.world.Effects.Copy(&r.g.world, (*asks)(r.g), r.source, r.you, until, face, permanent)
}
