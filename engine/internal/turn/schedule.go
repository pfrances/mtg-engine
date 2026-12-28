package turn

import (
	"slices"

	"mtg-engine/model"
)

// schedule is what is left of the turn under way after its current step: the steps left of the current phase, then the phases left, those effects have added included (500.8, 500.9).
type schedule struct {
	steps  []model.Step     // those of the current phase, the next one last
	added  model.AddedPhase // what tells the current phase apart, if an effect added it and has to
	phases []scheduled      // those after it, the next one last
}

// scheduled is a phase the turn has coming.
type scheduled struct {
	phase model.Phase
	added model.AddedPhase // as [schedule.added]
}

// restFrom fills the schedule, which is empty as a turn or a game starts, with what the turn has after the step when nothing adds to it.
func (s *schedule) restFrom(step model.Step) {
	s.steps = appendStepsAfter(s.steps, step.Phase(), step)
	for p := model.PhaseEnding; p > step.Phase(); p-- {
		s.phases = append(s.phases, scheduled{phase: p})
	}
	s.added = 0
}

// next takes off the next step of the turn; ok is false when the turn has none left.
func (s *schedule) next() (step model.Step, ok bool) {
	if len(s.steps) == 0 {
		if len(s.phases) == 0 {
			return 0, false
		}
		var next scheduled
		next, s.phases = s.phases[len(s.phases)-1], s.phases[:len(s.phases)-1]
		s.added = next.added
		s.steps = appendStepsAfter(s.steps, next.phase, 0)
	}
	step, s.steps = s.steps[len(s.steps)-1], s.steps[:len(s.steps)-1]
	return step, true
}

// appendStepsAfter appends the steps of the phase that come after the step, the first one last.
func appendStepsAfter(steps []model.Step, phase model.Phase, after model.Step) []model.Step {
	for step := model.StepCleanup; step > after; step-- {
		if step.Phase() == phase {
			steps = append(steps, step)
		}
	}
	return steps
}

// remove takes the step off what is left of the current phase, if it is there.
func (s *schedule) remove(step model.Step) {
	s.steps = slices.DeleteFunc(s.steps, func(left model.Step) bool { return left == step })
}

// endPhase drops what is left of the current phase.
func (s *schedule) endPhase() { s.steps = s.steps[:0] }

// addPhases adds the phases, in their order, directly after the current one, so before those added earlier (500.8).
func (s *schedule) addPhases(phases ...model.Phase) { s.insertPhases(len(s.phases), 0, phases...) }

// insertPhases adds the phases, in their order, to be taken where the one at index at of the phases left would be next, the first of them told apart by added.
func (s *schedule) insertPhases(at int, added model.AddedPhase, phases ...model.Phase) {
	for i, p := range phases {
		next := scheduled{phase: p}
		if i == 0 {
			next.added = added
		}
		s.phases = slices.Insert(s.phases, at, next) // before those inserted earlier, so taken after them
	}
}

// afterMain returns where to insert phases for them to be directly after the nth main phase left; ok is false if there are fewer.
func (s *schedule) afterMain(n int) (at int, ok bool) {
	for i, left := range slices.Backward(s.phases) {
		if left.phase == model.PhasePrecombatMain || left.phase == model.PhasePostcombatMain {
			n--
			if n == 0 {
				return i, true
			}
		}
	}
	return 0, false
}

// addStep adds the step directly after the current one, so before those added earlier (500.9).
func (s *schedule) addStep(step model.Step) { s.steps = append(s.steps, step) }

// copyInto returns a copy of the schedule, in the memory of the one given if it is large enough.
func (s *schedule) copyInto(into schedule) schedule {
	return schedule{steps: refill(into.steps, s.steps), added: s.added, phases: refill(into.phases, s.phases)}
}

func (s *schedule) fingerprint(w fingerprintWriter) {
	w.Num(len(s.steps))
	for _, step := range s.steps {
		w.Num(int(step))
	}
	w.Num(int(s.added))
	w.Num(len(s.phases))
	for _, next := range s.phases {
		w.Num(int(next.phase))
		w.Num(int(next.added))
	}
}
