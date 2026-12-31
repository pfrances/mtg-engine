package priority

import (
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// EndCombatPhase ends the combat phase, as an effect of the spell or ability resolving does (725.2); outside one, it does nothing (725.2g).
// The phase itself ends, and the next one begins, once the resolution is over ([AfterResolving]), as no step begins and no player receives priority during it (608.2g),
// so what triggered during this process waits for that phase (725.2f) and the end of combat step never begins (725.2e).
func EndCombatPhase(w *world.State, g Asks) {
	if w.Turn.Step().Phase() != model.PhaseCombat {
		return
	}
	g.CeaseWaitingTriggers()
	g.ExileStack()
	g.PerformStateBasedActions()
	w.Turn.EndPhase()
}
