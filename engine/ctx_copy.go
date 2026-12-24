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
	players = slices.DeleteFunc(slices.Clone(players), func(p model.PlayerID) bool { return !r.g.players.InGame(p) })
	def := cardtext.CompileCopy(layers.Copied(r.g.characteristics(of), except))
	return r.createTokens(def, model.Entering{}, players)
}

func (r *resolution) BecomeCopy(until model.Duration, permanent, of model.ObjectID, except func(v *model.CopiableValues)) {
	if r.over {
		return
	}
	face := cardtext.NewFace(layers.Copied(r.g.characteristics(of), except))
	r.g.objects.NoteCopy(permanent, face)
	r.g.effects.Copy((*effectsPort)(r.g), r.source, r.you, until, face, permanent)
}
