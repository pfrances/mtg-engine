package engine

import (
	"testing"

	"mtg-engine/model"
)

// TestRunRaisesWhatIsntStops checks #272: a panic of the act that isn't stop's, even one while the act is being unwound, isn't swallowed.
func TestRunRaisesWhatIsntStops(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	defer func() {
		if r := recover(); r != "a failure" {
			t.Errorf("run recovered %v, want the failure raised again", r)
		}
		if g.driver.stopping || g.driver.acting {
			t.Errorf("driver left stopping = %v, acting = %v, want neither", g.driver.stopping, g.driver.acting)
		}
	}()
	_ = g.driver.run(g, func(*Game) error {
		g.driver.stopping = true
		panic("a failure") //nolint:forbidigo // the failure the test raises
	})
	t.Error("run returned, want the failure raised")
}

// TestCloseBatchWaitsWhileUnwinding checks #272: a batch isn't closed while the act is unwound, and its events are left as they were.
func TestCloseBatchWaitsWhileUnwinding(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	g.driver.stopping = true
	g.batch.begin()
	g.batch.events = append(g.batch.events, model.StepBegan{})
	g.batch.end((*batchPort)(g))

	if len(g.batch.events) != 1 {
		t.Errorf("events after a close while stopping = %d, want 1 left unchecked", len(g.batch.events))
	}
}
