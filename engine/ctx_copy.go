package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/zonechange"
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
	def := cardtext.CompileCopy(layers.Copied(r.g.characteristics(of), except))
	sets := make([]zonechange.Tokens, len(players))
	for i, p := range players {
		sets[i] = zonechange.NewTokens(def, p, 1, model.Entering{})
	}
	return r.createTokens(model.Entering{}, sets...)
}

func (r *resolution) CreateTokenCopiesAs(how model.Entering, of model.ObjectID, except func(v *model.CopiableValues), n int) []model.ObjectID {
	if r.over {
		return nil
	}
	return r.createTokensAs(how, cardtext.CompileCopy(layers.Copied(r.g.characteristics(of), except)), n)
}

func (r *resolution) CreateTokenCopiesAttacking(of model.ObjectID, defending ...model.PlayerID) []model.ObjectID {
	if r.over {
		return nil
	}
	r.g.world.Batch.Begin() // what triggers on the tokens entering sees them attacking
	defer r.g.world.End((*asks)(r.g))
	def := cardtext.CompileCopy(layers.Copied(r.g.characteristics(of), nil))
	sets := make([]zonechange.Tokens, len(defending))
	for i := range defending {
		sets[i] = zonechange.NewTokens(def, r.you, 1, model.Entering{Tapped: true})
	}
	created := zonechange.CreateTokens(&r.g.world, (*asks)(r.g), sets)
	for i, attacking := range created {
		for _, token := range attacking {
			r.g.combat.PutAttackingAt(&r.g.world, (*asks)(r.g), token, defending[i])
		}
	}
	return slices.Concat(created...)
}

func (r *resolution) BecomeCopy(until model.Duration, permanent, of model.ObjectID, except func(v *model.CopiableValues)) {
	if r.over {
		return
	}
	face := cardtext.NewFace(layers.Copied(r.g.characteristics(of), except))
	r.g.world.Objects.NoteCopy(permanent, face)
	r.g.world.Effects.Copy(&r.g.world, (*asks)(r.g), r.source, r.you, until, face, permanent)
}
