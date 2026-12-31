package engine

import (
	"mtg-engine/engine/choices"
)

func (g *asks) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }

func (g *asks) ChecksCards() bool { return g.checks.Cards }

func (g *asks) Unwinding() bool { return g.driver.stopping }

func (g *asks) Chosen(c choices.Choice) []int { return (*Game)(g).chosen(c) }
