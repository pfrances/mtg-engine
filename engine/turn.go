package engine

// The turn is the structure of a turn and who has priority in it (117, 500-514): it keeps the order of the steps, what each begins with (703.4) and when a player receives priority,
// and asks the game for each act that is another's, through the interfaces below.

// seats is what the turn asks of the players' places at the table (102.1, 800.4).
type seats interface {
	Count() PlayerID
	InGame(p PlayerID) bool
	InGameCount() int
	SeatAfter(p PlayerID) PlayerID
	NextInGame(p PlayerID) PlayerID
}

// gameEnd is whether the game is over (104.1).
type gameEnd interface {
	Over() bool
}

// priorityStatus is what keeps priority from being had: the game being over, a choice it waits for, or a declaration of attackers or blockers it waits on (508.1, 509.1).
type priorityStatus interface {
	gameEnd
	Waiting() bool
	Declaring() bool
}

// resolutions is whether a spell or ability is resolving, during which no player receives priority (608.2g).
type resolutions interface {
	Resolving() bool
}

// topResolver has the top object of the stack resolve, as every player passing does (405.5).
type topResolver interface {
	ResolveTop()
}

// stackZone is what the turn asks of the stack itself (405).
type stackZone interface {
	StackEmpty() bool
}

// priorityCheck is what happens each time a player would receive priority (117.5).
type priorityCheck interface {
	// BeforePriority reports whether it did anything, and whether what it did has the passes made so far count no longer.
	BeforePriority() (acted, restart bool)
}

// stepStart is what a step beginning asks, besides its turn-based actions.
type stepStart interface {
	HasAttackers() bool                // 508.8
	StepBegan(s Step, active PlayerID) // 603.2
}

// stepEnding is what a step ending does (500.5, 511.3).
type stepEnding interface {
	EmptyPools()
	EndCombat()
}

// damageSteps tells the two combat damage steps apart (510.4).
type damageSteps interface {
	InFirstDamageStep() bool
}

// turnOpening is what a turn beginning asks of the rest of the game, about its active player and those whose turns don't begin (800.4k).
type turnOpening interface {
	LayersChanged()                       // a view lists the players from the active one
	ResetLandsPlayed(p PlayerID)          // 305.2
	ResetSpellsCast()                     // 601.2i
	TurnWouldHaveBegun(p PlayerID)        // 800.4m
	PhaseInAfterLeft(left, next PlayerID) // 702.26n
	TurnBegins(p PlayerID)                // 611.2a
}

// untapAndDraw are the turn-based actions of the untap and draw steps (703.4).
type untapAndDraw interface {
	TurnBegan(p PlayerID, turn int) // 302.6
	PhaseInUnder(p PlayerID)        // 502.1
	Untap(p PlayerID)               // 502.3
	Draw(p PlayerID)                // 504.1
}

// combatActs are the turn-based actions of the combat phase (703.4).
type combatActs interface {
	BeginAttackDeclaration() // 508.1
	BeginBlockDeclaration()  // 509.1
	BeginDamageStep()        // 510.4
	DealCombatDamage()       // 510.1, 510.2
}

// cleanupActs are the turn-based actions of the cleanup step (703.4).
type cleanupActs interface {
	DiscardToHandSize(p PlayerID) // 514.1
	BeginSimultaneous()
	RemoveDamage()                     // 514.2
	Cleanup(active PlayerID, turn int) // 514.2
	EndSimultaneous()
}

// priorityGiving is what giving a player priority asks.
type priorityGiving interface {
	seats
	gameEnd
	resolutions
	priorityCheck
}

// stepGame is what beginning a step asks: the step's turn-based actions, then its priority, or its end and the steps that follow, the next turn's among them.
type stepGame interface {
	priorityGiving
	priorityStatus
	stepStart
	stepEnding
	turnOpening
	untapAndDraw
	combatActs
	cleanupActs
}

// turnGame is all the turn asks, which passing priority alone does: it resolves the top object of the stack, or ends the step and begins the next one.
type turnGame interface {
	stepGame
	stackZone
	topResolver
	damageSteps
}

// turnState is the turn under way. [Game] embeds it while its callers still use the game's own methods (#277).
type turnState struct {
	active   PlayerID
	priority PlayerID
	passes   int // consecutive passes since the last action
	step     Step
	turn     int
}

// startAt has the turn be the one a start states, at its step ([NewGameAt]).
func (t *turnState) startAt(turn int, active PlayerID, s Step) {
	t.turn, t.active, t.step = turn, active, s
}

// stepBack numbers the turn as the one before it, so that the next one to begin takes its number, as it does in place of a turn that doesn't begin (800.4k).
func (t *turnState) stepBack() { t.turn-- }

// priorityPlayer reports the player who has priority; ok is false when nobody does.
func (t *turnState) priorityPlayer(g priorityStatus) (p PlayerID, ok bool) {
	if g.Over() || g.Waiting() || g.Declaring() {
		return 0, false
	}
	return t.priority, true
}

// hasPriority reports whether player p has priority.
func (t *turnState) hasPriority(g priorityStatus, p PlayerID) bool {
	q, ok := t.priorityPlayer(g)
	return ok && q == p
}

// canActAtSorcerySpeed reports whether it is a main phase of the player's turn and the stack is empty (117.1a, 305.1, 307.1).
func (t *turnState) canActAtSorcerySpeed(g stackZone, p PlayerID) bool {
	return p == t.active && t.step.IsMain() && g.StackEmpty()
}

// passPriority passes priority to the next player in turn order (117.3d); it does nothing when no player has priority.
// Once every player still in the game has passed in succession, the top object of the stack resolves, or the step ends if the stack is empty (117.4, 500.2).
func (t *turnState) passPriority(g turnGame) {
	if _, ok := t.priorityPlayer(g); !ok {
		return
	}
	t.passes++
	if t.passes < g.InGameCount() {
		t.givePriority(g, g.NextInGame(t.priority)) // 117.3d
		return
	}
	if !g.StackEmpty() {
		g.ResolveTop()
		return
	}
	t.stepEnds(g)
	switch {
	case t.step == StepCleanup:
		t.beginStep(g, StepCleanup) // 514.3a: another cleanup step
	case t.step == StepCombatDamage && g.InFirstDamageStep():
		t.beginStep(g, StepCombatDamage) // 510.4: the second combat damage step
	default:
		t.beginStep(g, t.step+1)
	}
}

// beginStep begins the step, or the next turn for a step past the cleanup step, performs its turn-based actions (703.4), then gives the active player priority if the step has any (117.3a).
func (t *turnState) beginStep(g stepGame, s Step) {
	if s > StepCleanup {
		t.beginTurn(g)
		s = StepUntap
	}
	if s == StepDeclareBlockers && !g.HasAttackers() {
		s = StepEndOfCombat // 508.8
	}
	t.step = s
	t.passes = 0
	// 103.8a: in a two-player game the starting player skips the draw step of their first turn; 103.8c: in a larger game nobody does.
	if s == StepDraw && g.Count() == 2 && t.turn == 1 {
		t.beginStep(g, StepPrecombatMain)
		return
	}
	g.StepBegan(s, t.active)
	t.turnBasedActions(g, s)
	if g.Declaring() {
		return // 508.1, 509.1: declaring attackers or blockers comes before anyone receives priority
	}
	// 502.4, 514.3: no player receives priority during the untap and cleanup steps; what happens during the untap step waits for the upkeep,
	// but players receive priority during the cleanup step if state-based actions are performed or abilities trigger in it (514.3a).
	if s == StepCleanup {
		acted, _ := g.BeforePriority()
		switch {
		case g.Over():
		case acted:
			t.givePriority(g, t.active)
		default:
			t.stepEnds(g)
			t.beginStep(g, StepCleanup+1)
		}
		return
	}
	if s == StepUntap {
		t.stepEnds(g)
		t.beginStep(g, s+1)
		return
	}
	t.givePriority(g, t.active) // 117.3a
}

// beginTurn begins the next turn: the next player in turn order who hasn't left the game (800.4k) becomes the active player, and the effects and designations that last until it begins end
// (611.2a, 701.15a). The turns of the players who have left the game between the two don't begin, and what lasts until them ends where they would have (800.4m).
func (t *turnState) beginTurn(g interface {
	seats
	turnOpening
}) {
	next := g.NextInGame(t.active)
	from := t.active
	t.active = next // 800.4k
	g.LayersChanged()
	t.turn++
	g.ResetLandsPlayed(t.active)
	g.ResetSpellsCast()
	// What ends as a turn begins does so after the turn number changes, and not before: the batch each ending closes settles the game, which notes what changed controllers as of the turn it is then
	// ([Game.noteControlChanges]).
	// Every seat strictly between the two has left the game, as NextInGame skips those alone, and the turn of each would have begun there (800.4m).
	// A turn skipped by an effect (614.10a) isn't this moment: "the next occurrence" waits for the first that isn't skipped.
	// TODO(#164): with extra turns (500.7), a departed player's extra turn would have begun before their seat comes up, so their effects end late here.
	for q := g.SeatAfter(from); q != next; q = g.SeatAfter(q) {
		g.TurnWouldHaveBegun(q)
		g.PhaseInAfterLeft(q, next) // 702.26n
	}
	g.TurnBegins(t.active)
}

// turnBasedActions performs the turn-based actions of the step as it begins (703.4).
func (t *turnState) turnBasedActions(g interface {
	untapAndDraw
	combatActs
	cleanupActs
}, s Step) {
	switch s {
	case StepUntap:
		g.TurnBegan(t.active, t.turn) // the active player's most recent turn is now this one (302.6)
		g.PhaseInUnder(t.active)      // 502.1
		g.Untap(t.active)             // 502.3
	case StepDraw:
		g.Draw(t.active) // 504.1
	case StepDeclareAttackers:
		g.BeginAttackDeclaration() // 508.1
	case StepDeclareBlockers:
		g.BeginBlockDeclaration() // 509.1, 802.4
	case StepCombatDamage:
		g.BeginDamageStep()  // 510.4
		g.DealCombatDamage() // 510.1, 510.2
	case StepCleanup:
		g.DiscardToHandSize(t.active) // 514.1
		// 514.2: damage is removed and until-end-of-turn effects end at the same time, so no state-based action sees one without the other.
		g.BeginSimultaneous()
		g.RemoveDamage()
		g.Cleanup(t.active, t.turn)
		g.EndSimultaneous()
	case StepUpkeep, StepPrecombatMain, StepBeginningOfCombat, StepEndOfCombat, StepPostcombatMain, StepEnd:
		// none the engine performs
	}
}

// stepEnds runs what happens as a step ends: unspent mana empties from every pool (500.5), and creatures leave combat as the end of combat step ends (511.3).
func (t *turnState) stepEnds(g stepEnding) {
	g.EmptyPools()
	if t.step == StepEndOfCombat {
		g.EndCombat()
	}
}

// givePriority gives priority to player p once what comes before it is done (117.5), or to the next player in turn order still in the game
// if p has left it by then (800.4a, 800.4j). While a spell or ability resolves, no player receives priority, whatever its instructions have a player do (608.2g),
// so it does nothing: what comes before priority, the state-based actions (704.4) and the triggered abilities (603.3), waits for the end of the resolution.
func (t *turnState) givePriority(g priorityGiving, p PlayerID) {
	if g.Resolving() {
		return
	}
	if _, restart := g.BeforePriority(); restart {
		// A player left, or an ability went on the stack, so the passes so far no longer tell whether everyone left has passed in succession.
		// Starting over may ask a player to pass twice, but never ends a step or resolves an object before everyone has passed.
		t.passes = 0
	}
	if g.Over() {
		return
	}
	t.priority = p
	if !g.InGame(p) {
		t.priority = g.NextInGame(p)
	}
}

// retainPriority gives priority back to the player who has it after they act (117.3c), which breaks the succession of passes (117.4).
func (t *turnState) retainPriority(g priorityGiving) {
	t.passes = 0
	t.givePriority(g, t.priority)
}

// afterResolving gives the active player priority once a spell or ability has resolved (117.3b), the passes made before counting no longer (117.4).
func (t *turnState) afterResolving(g priorityGiving) {
	t.passes = 0
	t.givePriority(g, t.active)
}
