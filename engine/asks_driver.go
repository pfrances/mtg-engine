package engine

import (
	"math/rand/v2"

	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

func (g *asks) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }

func (g *asks) ChecksCards() bool { return g.checks.Cards }

func (g *asks) Format() model.Format { return g.format }

func (g *asks) Random() *rand.Rand { return g.rng }

func (g *asks) Unwinding() bool { return g.driver.stopping }

func (g *asks) KeepFault(err error) { g.driver.keepFault(err) }

func (g *asks) Chosen(c choices.Choice) []int { return (*Game)(g).chosen(c) }

func (g *asks) CheckInGame(p model.PlayerID) error { return (*Game)(g).checkInGame(p) }

func (g *asks) Waiting() bool { return g.waiting != nil }

func (g *asks) ChooseX(p model.PlayerID, id model.ObjectID, values []int, least int) int {
	return chooseX((*Game)(g).choose, p, id, values, least)
}
