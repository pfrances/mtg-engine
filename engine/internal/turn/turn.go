// Package turn keeps the structure of a turn and who has priority in it (117, 500-514, 725.2): the turns to come, extra turns included (500.7), the order of the steps, what each begins with (703.4), a combat phase an effect ends and when a player receives priority.
// It asks the game for each act that is another's, through the interfaces it declares.
package turn

import "mtg-engine/model"

// seats is what the turn asks of the players' places at the table (102.1, 800.4).
type seats interface {
	Count() model.PlayerID
	InGame(p model.PlayerID) bool
	SeatAfter(p model.PlayerID) model.PlayerID
	NextInGame(p model.PlayerID) model.PlayerID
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
	// BeforePriority reports whether it did anything, and whether it put a triggered ability on the stack.
	BeforePriority() (acted, triggered bool)
}

// passing is which players have passed priority since the last action (117.3d, 117.4).
type passing interface {
	Pass(p model.PlayerID)
	AllPassed() bool // every player still in the game
	ForgetPasses()
}

// stepStart is what a step beginning asks, besides its turn-based actions.
type stepStart interface {
	AttackersDeclared() bool                                               // 508.8
	StepBegins(s model.Step, active model.PlayerID)                        // ends what lasts until this step (500.4)
	StepBegan(s model.Step, active model.PlayerID, added model.AddedPhase) // 603.2
	StepChanged()                                                          // told to the layers only if they read the step (layers.Layers.ChangedIfRead)
	SkipsStep(s model.Step, p model.PlayerID) bool                         // 614.10
}

// stepEnding is what a step ending does (500.5, 511.3, 725.2d).
type stepEnding interface {
	EmptyPools(turnEnds bool)
	EndCombat()
}

// damageSteps tells the two combat damage steps apart (510.4).
type damageSteps interface {
	InFirstDamageStep() bool
}

// turnOpening is what a turn beginning asks of the rest of the game, about its active player and those whose turns don't begin (800.4k).
type turnOpening interface {
	LayersChanged()                             // a view lists the players from the active one
	ResetLandsPlayed(p model.PlayerID)          // 305.2
	ResetSpellsCast()                           // 601.2i
	ResetTurnTallies()                          // the cards drawn and the life gains counted (603.2)
	ForgetHistory()                             // the attacks made (508.6) and the combat damage dealt (510.2)
	ForgetTurnPermanents()                      // the permanents that entered and left this turn
	TurnWouldHaveBegun(p model.PlayerID)        // 800.4m
	PhaseInAfterLeft(left, next model.PlayerID) // 702.26n
	TurnBegins(p model.PlayerID)                // 611.2a
}

// untapAndDraw are the turn-based actions of the untap and draw steps (703.4).
type untapAndDraw interface {
	TurnBegan(p model.PlayerID, turn int) // 302.6
	PhaseInUnder(p model.PlayerID)        // 502.1
	Untap(p model.PlayerID)               // 502.3
	Draw(p model.PlayerID)                // 504.1
}

// mainPhaseActs are the turn-based actions of the precombat main phase (703.4).
type mainPhaseActs interface {
	AddLoreCounters(p model.PlayerID) // 505.4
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
	DiscardToHandSize(p model.PlayerID) // 514.1
	BeginSimultaneous()
	RemoveDamage()                           // 514.2
	Cleanup(active model.PlayerID, turn int) // 514.2
	EndThisTurnAbilities()                   // 514.2
	EndSimultaneous()
}

// priorityGiving is what giving a player priority asks.
type priorityGiving interface {
	seats
	gameEnd
	resolutions
	priorityCheck
	passing
}

// stepGame is what beginning a step asks: the step's turn-based actions, then its priority, or its end and the steps that follow, the next turn's among them.
type stepGame interface {
	priorityGiving
	priorityStatus
	stepStart
	stepEnding
	turnOpening
	untapAndDraw
	mainPhaseActs
	combatActs
	cleanupActs
}

// turnGame is all the turn asks, which passing priority does, and passing that of a player who has left: it resolves the top object of the stack, or ends the step and begins the next one.
type turnGame interface {
	stepGame
	stackZone
	topResolver
	damageSteps
}

// fingerprintWriter is what the turn writes its state in, for the game's fingerprint.
type fingerprintWriter interface {
	Num(n int)
	Flag(b bool)
}

// Turn is the turn under way.
type Turn struct {
	active   model.PlayerID
	priority model.PlayerID
	step     model.Step
	number   int // the turn's, counting those that began, the first one being 1
	coming   comingTurns
	rest     schedule // what is left of the turn

	mains     int              // the main phases of the turn that began (505.1b)
	toldApart model.AddedPhase // the phases effects have added in the game, of those told apart

	attackersStepBegan bool // a declare attackers step of this turn has begun (508.1)

	combatPhaseEnded bool // an effect of what resolves has ended the combat phase: the next phase begins once the resolution is over (725.2d)
}

// New returns the turn of a new game, numbered 1 and at no step yet.
func New() Turn { return Turn{number: 1} }

// Number returns the number of the turn under way.
func (t *Turn) Number() int { return t.number }

// AddExtraTurn gives player p an extra turn, added directly after the current one (500.7).
func (t *Turn) AddExtraTurn(p model.PlayerID) { t.coming.add(p) }

// CopyInto returns a copy of the turn, in the memory of the one given if it is large enough.
func (t *Turn) CopyInto(into Turn) Turn {
	c := *t
	c.coming = t.coming.copyInto(into.coming)
	c.rest = t.rest.copyInto(into.rest)
	return c
}

// Active returns the active player (102.1).
func (t *Turn) Active() model.PlayerID { return t.active }

// Step returns the step under way (500.1).
func (t *Turn) Step() model.Step { return t.step }

// DeclareAttackersStepBegan reports whether a declare attackers step of the turn under way has begun.
func (t *Turn) DeclareAttackersStepBegan() bool { return t.attackersStepBegan }

// Fingerprint writes the turn under way for the game's fingerprint.
func (t *Turn) Fingerprint(w fingerprintWriter) {
	w.Num(int(t.active))
	w.Num(int(t.priority))
	w.Num(int(t.step))
	w.Num(t.number)
	t.coming.fingerprint(w)
	t.rest.fingerprint(w)
	w.Num(t.mains)
	w.Num(int(t.toldApart))
	w.Flag(t.attackersStepBegan)
	w.Flag(t.combatPhaseEnded)
}

// Priority returns the player who was last given priority (117.3).
func (t *Turn) Priority() model.PlayerID { return t.priority }

// SetPriority gives priority to player p (117.3).
func (t *Turn) SetPriority(p model.PlayerID) { t.priority = p }

// BeginNext makes the turn the next one, an extra turn if one is waiting (500.7), otherwise that of the next player in turn order still in the game, whose player becomes the active one.
// It returns the players of the turns that don't begin before it, as they have left the game (800.4k), in the order those turns would have.
func (t *Turn) BeginNext(g seats) (lapsed []model.PlayerID) {
	t.active, lapsed = t.coming.take(g)
	t.number++
	t.attackersStepBegan = false
	return lapsed
}

// ScheduleFrom has what is left of the turn, which has nothing left as it or a game starts, be what comes after step s when nothing adds to it (500.1).
func (t *Turn) ScheduleFrom(s model.Step) {
	t.rest.restFrom(s)
	t.mains = 0
	if s > model.StepPrecombatMain {
		t.mains = 1 // the precombat main phase of a game begun after it is over
	}
}

// RemoveStep takes step s off what is left of the current phase, if it is there.
func (t *Turn) RemoveStep(s model.Step) { t.rest.remove(s) }

// NextStep takes the next step off what is left of the turn (500.1); ok is false when the turn has none left.
func (t *Turn) NextStep() (s model.Step, ok bool) { return t.rest.next() }

// EnterStep makes step s the one under way.
func (t *Turn) EnterStep(s model.Step) {
	t.step = s
	if s == model.StepDeclareAttackers {
		t.attackersStepBegan = true // 508.1
	}
	if s.IsMain() {
		t.mains++ // 505.1b
	}
}

// Added returns what tells the current phase apart, if an effect added it and has to (500.8).
func (t *Turn) Added() model.AddedPhase { return t.rest.added }

// RepeatStep adds another step like the one under way directly after it (500.9).
func (t *Turn) RepeatStep() { t.rest.addStep(t.step) }

// EndPhase drops what is left of the current phase, as an effect ending the combat phase does (725.2d), and notes that it did ([Turn.TakeCombatPhaseEnded]).
func (t *Turn) EndPhase() {
	t.rest.endPhase()
	t.combatPhaseEnded = true
}

// TakeCombatPhaseEnded reports whether an effect has ended the combat phase since it was last asked (725.2d).
func (t *Turn) TakeCombatPhaseEnded() bool {
	ended := t.combatPhaseEnded
	t.combatPhaseEnded = false
	return ended
}

// AddPhases adds the phases, in their order, directly after the current one (500.8).
func (t *Turn) AddPhases(phases ...model.Phase) { t.rest.addPhases(phases...) }

// AddPhasesAfterMain adds the phases, in their order, directly after the nth main phase of the turn (500.8, 505.1b), and returns what tells the first of them apart;
// 0, with nothing added, once that main phase is over.
func (t *Turn) AddPhasesAfterMain(n int, phases ...model.Phase) model.AddedPhase {
	at, ok := len(t.rest.phases), t.mains == n && t.step.IsMain()
	if t.mains < n {
		at, ok = t.rest.afterMain(n - t.mains)
	}
	if !ok {
		return 0
	}
	t.toldApart++
	t.rest.insertPhases(at, t.toldApart, phases...)
	return t.toldApart
}

// AddStep adds the step directly after the current one, "you get an additional [step] step" for player p (500.9): nothing on another player's turn (500.10a).
func (t *Turn) AddStep(p model.PlayerID, s model.Step) {
	if p == t.active {
		t.rest.addStep(s)
	}
}

// StartAt has the turn be the one a start states, at its step, as a game begun at a start does; the turn order resumes after its active player (500.7).
func (t *Turn) StartAt(turn int, active model.PlayerID, s model.Step) {
	t.number, t.active, t.step = turn, active, s
	t.attackersStepBegan = s > model.StepDeclareAttackers
	t.coming.seat = active
}

// StepBack numbers the turn as the one before it, so that the next one to begin takes its number, as it does in place of a turn that doesn't begin (800.4k).
func (t *Turn) StepBack() { t.number-- }

// PriorityPlayer reports the player who has priority; ok is false when nobody does.
func (t *Turn) PriorityPlayer(g priorityStatus) (p model.PlayerID, ok bool) {
	if g.Over() || g.Waiting() || g.Declaring() {
		return 0, false
	}
	return t.priority, true
}

// HasPriority reports whether player p has priority.
func (t *Turn) HasPriority(g priorityStatus, p model.PlayerID) bool {
	q, ok := t.PriorityPlayer(g)
	return ok && q == p
}

// CanActAtSorcerySpeed reports whether it is a main phase of the player's turn and the stack is empty (117.1a, 305.1, 307.1).
func (t *Turn) CanActAtSorcerySpeed(g stackZone, p model.PlayerID) bool {
	return p == t.active && t.step.IsMain() && g.StackEmpty()
}

// PassPriority passes priority to the next player in turn order (117.3d); it does nothing when no player has priority.
// Once every player still in the game has passed in succession, the top object of the stack resolves, or the step ends if the stack is empty (117.4, 500.2).
func (t *Turn) PassPriority(g turnGame) {
	if _, ok := t.PriorityPlayer(g); !ok {
		return
	}
	g.Pass(t.priority)
	if g.AllPassed() {
		t.allPassed(g)
		return
	}
	t.passToNext(g) // 117.3d
}

// PriorityHolderLeft passes the priority of the player who had it, who has left the game, to the next one (800.4a).
func (t *Turn) PriorityHolderLeft(g turnGame) { t.passToNext(g) }

// passToNext gives priority to the next player in turn order, once what comes before it is done (117.5). Every player still in the game may then have passed
// in succession, as the only one who hadn't has left it (800.4a, 800.4j): they don't pass again (117.4).
func (t *Turn) passToNext(g turnGame) {
	t.GivePriority(g, g.NextInGame(t.priority))
	if !g.Over() && g.AllPassed() {
		t.allPassed(g)
	}
}

// allPassed resolves the top object of the stack, or ends the step if the stack is empty: every player still in the game has passed in succession (117.4, 500.2).
func (t *Turn) allPassed(g turnGame) {
	if !g.StackEmpty() {
		g.ResolveTop()
		return
	}
	t.stepEnds(g, false)
	if t.step == model.StepCleanup || t.step == model.StepCombatDamage && g.InFirstDamageStep() {
		t.rest.addStep(t.step) // 514.3a: another cleanup step; 510.4: the second combat damage step
	}
	t.advance(g)
}

// BeginTurn begins the next turn, with its untap step.
func (t *Turn) BeginTurn(g stepGame) {
	t.beginTurn(g)
	t.BeginStep(g, model.StepUntap)
}

// BeginStep begins the step, what is left of the turn being what comes after it when nothing adds to it.
func (t *Turn) BeginStep(g stepGame, s model.Step) {
	t.rest.restFrom(s)
	t.mains = 0
	if s > model.StepPrecombatMain {
		t.mains = 1 // the precombat main phase of a game begun after it is over
	}
	// 103.8a: in a two-player game the starting player skips the draw step of their first turn; 103.8c: in a larger game nobody does. It is the turn's own that is skipped,
	// so it is left out of what the turn has, and a draw step an effect adds happens.
	if g.Count() == 2 && t.number == 1 {
		t.rest.remove(model.StepDraw)
		if s == model.StepDraw {
			t.advance(g)
			return
		}
	}
	t.begin(g, s)
}

// advance begins the next step of the turn, or the next turn once this one has none left.
func (t *Turn) advance(g stepGame) {
	if s, ok := t.rest.next(); ok {
		t.begin(g, s)
		return
	}
	t.BeginTurn(g)
}

// begin begins the step, performs its turn-based actions (703.4), then gives the active player priority if the step has any (117.3a). A step that doesn't happen is passed over for the next one.
func (t *Turn) begin(g stepGame, s model.Step) {
	if s == model.StepUntap {
		g.TurnBegan(t.active, t.number) // the active player's most recent turn is now this one, whether or not they skip its untap step (302.6)
	}
	if t.skips(g, s) {
		t.advance(g)
		return
	}
	t.step = s
	if s == model.StepDeclareAttackers {
		t.attackersStepBegan = true
	}
	g.StepChanged()
	g.ForgetPasses()
	if s.IsMain() {
		t.mains++
	}
	g.StepBegins(s, t.active)
	g.StepBegan(s, t.active, t.rest.added)
	t.turnBasedActions(g, s)
	if g.Declaring() {
		return // 508.1, 509.1: declaring attackers or blockers comes before anyone receives priority
	}
	// 502.4, 514.3: no player receives priority during the untap and cleanup steps; what happens during the untap step waits for the upkeep,
	// but players receive priority during the cleanup step if state-based actions are performed or abilities trigger in it (514.3a).
	if s == model.StepCleanup {
		acted, _ := g.BeforePriority()
		switch {
		case g.Over():
		case acted:
			t.GivePriority(g, t.active)
		default:
			t.stepEnds(g, false)
			t.advance(g)
		}
		return
	}
	if s == model.StepUntap {
		t.stepEnds(g, false)
		t.advance(g)
		return
	}
	t.GivePriority(g, t.active) // 117.3a
}

// skips reports whether the step doesn't happen.
func (t *Turn) skips(g stepStart, s model.Step) bool {
	return (s == model.StepDeclareBlockers || s == model.StepCombatDamage) && !g.AttackersDeclared() || g.SkipsStep(s, t.active) // 508.8, 500.11
}

// beginTurn begins the next turn, an extra turn if one is waiting (500.7), otherwise that of the next player in turn order still in the game. Its player becomes the active player,
// and the effects that last until it begins end (611.2a, 701.15a). The turns of players who have left the game don't begin (800.4k), and what lasts until them ends
// where they would have (800.4m).
func (t *Turn) beginTurn(g interface {
	seats
	turnOpening
}) {
	next, lapsed := t.coming.take(g)
	t.active = next // 800.4k
	g.LayersChanged()
	t.number++
	g.ResetLandsPlayed(t.active)
	g.ResetSpellsCast()
	g.ResetTurnTallies()
	g.ForgetHistory()
	g.ForgetTurnPermanents()
	t.attackersStepBegan = false
	// What ends as a turn begins does so after the turn number changes, and not before: the batch each ending closes settles the game, which notes what changed controllers as of the turn it is then.
	// A turn skipped by an effect (614.10a) isn't this moment: "the next occurrence" waits for the first that isn't skipped.
	for _, q := range lapsed {
		g.TurnWouldHaveBegun(q)
		g.PhaseInAfterLeft(q, next) // 702.26n
	}
	g.TurnBegins(t.active)
}

// turnBasedActions performs the turn-based actions of the step as it begins (703.4).
func (t *Turn) turnBasedActions(g interface {
	untapAndDraw
	mainPhaseActs
	combatActs
	cleanupActs
}, s model.Step) {
	switch s {
	case model.StepUntap:
		g.PhaseInUnder(t.active) // 502.1
		g.Untap(t.active)        // 502.3
	case model.StepDraw:
		g.Draw(t.active) // 504.1
	case model.StepPrecombatMain:
		g.AddLoreCounters(t.active) // 505.4
	case model.StepDeclareAttackers:
		g.BeginAttackDeclaration() // 508.1
	case model.StepDeclareBlockers:
		g.BeginBlockDeclaration() // 509.1, 802.4
	case model.StepCombatDamage:
		g.BeginDamageStep()  // 510.4
		g.DealCombatDamage() // 510.1, 510.2
	case model.StepCleanup:
		g.DiscardToHandSize(t.active) // 514.1
		// 514.2: damage is removed and until-end-of-turn effects end at the same time, so no state-based action sees one without the other.
		g.BeginSimultaneous()
		g.RemoveDamage()
		g.Cleanup(t.active, t.number)
		g.EndThisTurnAbilities()
		g.EndSimultaneous()
	case model.StepUpkeep, model.StepBeginningOfCombat, model.StepEndOfCombat, model.StepPostcombatMain, model.StepEnd:
		// none the engine performs
	}
}

// stepEnds runs what happens as a step ends: unspent mana empties from every pool (500.5), and creatures leave combat as the end of combat step ends (511.3),
// or as the step ends because an effect has ended the combat phase (725.2d).
func (t *Turn) stepEnds(g stepEnding, combatPhaseEnded bool) {
	g.EmptyPools(t.step == model.StepCleanup) // 514.2: what lasts until end of turn has ended
	if combatPhaseEnded || t.step == model.StepEndOfCombat {
		g.EndCombat()
	}
}

// GivePriority gives priority to player p once what comes before it is done (117.5), or to the next player in turn order still in the game
// if p has left it by then (800.4a, 800.4j). While a spell or ability resolves, no player receives priority, whatever its instructions have a player do (608.2g),
// so it does nothing: what comes before priority, the state-based actions (704.4) and the triggered abilities (603.3), waits for the end of the resolution.
func (t *Turn) GivePriority(g priorityGiving, p model.PlayerID) {
	if g.Resolving() {
		return
	}
	if _, triggered := g.BeforePriority(); triggered {
		g.ForgetPasses() // everyone passes again with the ability on the stack (117.4); a player leaving is no action, and forgets none
	}
	if g.Over() {
		return
	}
	t.priority = p
	if !g.InGame(p) {
		t.priority = g.NextInGame(p)
	}
}

// RetainPriority gives priority back to the player who has it after they act (117.3c), which breaks the succession of passes (117.4).
func (t *Turn) RetainPriority(g priorityGiving) {
	g.ForgetPasses()
	t.GivePriority(g, t.priority)
}

// AfterResolving gives the active player priority once a spell or ability has resolved (117.3b), the passes made before counting no longer (117.4).
// One that ended the combat phase has creatures leave combat and the next phase begin instead (725.2d), unless the game is over (104.1).
func (t *Turn) AfterResolving(g stepGame) {
	g.ForgetPasses()
	if t.combatPhaseEnded {
		t.combatPhaseEnded = false
		if !g.Over() {
			t.stepEnds(g, true)
			t.advance(g)
			return
		}
	}
	t.GivePriority(g, t.active)
}
