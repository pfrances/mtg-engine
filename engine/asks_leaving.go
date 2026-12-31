package engine

import (
	"mtg-engine/engine/internal/leaving"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

func (g *asks) ExileWhatLeftPlayersControl(changed []objects.Controlled) {
	leaving.ExileWhatLeftPlayersControl(&g.world, g, changed)
}

func (g *asks) LookBack(players []model.PlayerID) { leaving.LookBack(&g.world, g, players) }

func (g *asks) Depart(players []model.PlayerID) { leaving.Depart(&g.world, g, players) }

func (g *asks) LeaveGame(players []model.PlayerID) { leaving.Leave(&g.world, g, players) }
