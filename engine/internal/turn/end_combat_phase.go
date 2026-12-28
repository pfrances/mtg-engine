package turn

import "mtg-engine/model"

// combatPhaseEnder is what an effect ending the combat phase asks (725.2).
type combatPhaseEnder interface {
	CeaseWaitingTriggers()     // 725.2a
	ExileStack()               // 725.2b
	PerformStateBasedActions() // 725.2c
}

// EndCombatPhase ends the combat phase, as an effect of the spell or ability resolving does (725.2); outside one, it does nothing (725.2g).
// The phase itself ends, and the next one begins, once the resolution is over ([Turn.AfterResolving]), as no step begins and no player receives priority during it (608.2g),
// so what triggered during this process waits for that phase (725.2f) and the end of combat step never begins (725.2e).
func (t *Turn) EndCombatPhase(g combatPhaseEnder) {
	if t.step.Phase() != model.PhaseCombat {
		return
	}
	g.CeaseWaitingTriggers()
	g.ExileStack()
	g.PerformStateBasedActions()
	t.rest.endPhase()
	t.combatPhaseEnded = true
}
