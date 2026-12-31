package engine

import "mtg-engine/model"

// What the mechanics ask of what the observer is told ([observation]).

func (g *asks) Observe(events []model.Event) {
	g.driver.observation.note(g.world.Turn.Number(), events)
}

func (g *asks) HeldEvents() int { return len(g.driver.observation.held) }

func (g *asks) ForgetHeldEvents(from, to int) { g.driver.observation.forget(from, to) }
