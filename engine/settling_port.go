package engine

// settlingPort is the game as settling asks it.
type settlingPort Game

func (g *settlingPort) Changes() int { return g.layers.Changes() }
func (g *settlingPort) BatchCloses() { g.effects.endAt((*effectsPort)(g), batchCloses()) }

func (g *settlingPort) NoteControlChanges() []controlled {
	return g.permanents.noteControlChanges((*permanentsPort)(g))
}

func (g *settlingPort) RemoveFromCombat(id ObjectID) { g.combat.RemoveFromCombat(id) }
func (g *settlingPort) RemoveWhatStoppedBeing()      { g.combat.RemoveWhatStoppedBeing((*combatPort)(g)) }

func (g *settlingPort) ExileWhatLeftPlayersControl(changed []controlled) {
	g.leaving.exileWhatLeftPlayersControl((*leavingPort)(g), changed)
}
