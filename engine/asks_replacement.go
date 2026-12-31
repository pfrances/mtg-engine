package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/model"
)

func (g *asks) NewZoneChangeProcess(e model.ProposedZoneChange, enters layers.ObjectState) replacement.Process[model.ProposedZoneChange] {
	return replacement.NewZoneChangeProcess((*replacementPort)(g), e, enters)
}

func (g *asks) Replace(r replacement.Process[model.ProposedZoneChange]) model.ProposedZoneChange {
	return replacement.Replace((*replacementPort)(g), r)
}

func (g *asks) ReplaceAll(rs []replacement.Process[model.ProposedZoneChange]) {
	replacement.ReplaceAll((*replacementPort)(g), rs)
}
