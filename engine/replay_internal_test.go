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
	_ = g.driver.run(g, failingWhileStopping{})
	t.Error("run returned, want the failure raised")
}

// failingWhileStopping is an act that fails as it is being unwound.
type failingWhileStopping struct{}

func (failingWhileStopping) do(g *Game) error {
	g.driver.stopping = true
	panic("a failure") //nolint:forbidigo // the failure the test raises
}

// TestCloseBatchWaitsWhileUnwinding checks #272: a batch isn't closed while the act is unwound, and its events are left as they were.
func TestCloseBatchWaitsWhileUnwinding(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	before := g.Fingerprint()
	g.driver.stopping = true
	g.batch.Record((*batchPort)(g), model.StepBegan{})

	if g.Fingerprint() == before {
		t.Errorf("Fingerprint() after a close while stopping is as before the event, want the event left unchecked")
	}
}
