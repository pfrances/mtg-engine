// Package turn keeps the structure of a turn and who has priority in it (117, 500-514): the turns to come, extra turns included (500.7), and the order of the steps, those effects add or end included
// (500.8, 500.9, 725.2d). It is state alone: what acts on it is above the state the mechanics share (the packages priority and turnbased).
package turn

import "mtg-engine/model"

// seats is what the turn asks of the players' places at the table (102.1, 800.4).
type seats interface {
	InGame(p model.PlayerID) bool
	SeatAfter(p model.PlayerID) model.PlayerID
	NextInGame(p model.PlayerID) model.PlayerID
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
