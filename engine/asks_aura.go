package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
)

func (g *asks) TargetingIn(c layers.Characteristics) objects.OnStack { return targetingIn(c) }
