package engine

import (
	"mtg-engine/engine/internal/leaving"
	"mtg-engine/engine/internal/objects"
)

func (g *asks) ExileWhatLeftPlayersControl(changed []objects.Controlled) {
	leaving.ExileWhatLeftPlayersControl((*leavingPort)(g), changed)
}
