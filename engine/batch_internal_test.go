package engine

// The batch of events keeps what its replacement effects read for itself alone. These tests are white-box (package engine), as what is kept is read by the next zone change only.

import "testing"

// TestRule614_4_TheBattlefieldBeforeAnEventIsReadForItsBatchAlone checks 614.4: the battlefield as the replacement effects read it before an event is kept while the batch of
// that event is open, so that each of its zone changes reads the same, and no longer: not outside a batch, nor past one that recorded no event.
func TestRule614_4_TheBattlefieldBeforeAnEventIsReadForItsBatchAlone(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	outside := g.beforeEvent()
	if g.beforeEvent() == outside {
		t.Errorf("beforeEvent() outside a batch read the battlefield once, want at each read")
	}

	g.batch.begin()
	kept := g.beforeEvent()
	if g.beforeEvent() != kept {
		t.Errorf("beforeEvent() in a batch read the battlefield again, want it as first read")
	}
	g.batch.end((*batchPort)(g))

	if g.batch.readBefore() != nil {
		t.Errorf("the battlefield read before an event is kept after its batch closed")
	}
}
