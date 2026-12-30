package layers_test

import (
	"testing"

	"mtg-engine/engine/internal/layers"
)

// TestAChangeOfAFactIsCountedOnceItHasBeenReadSinceTheLastChange checks that a fact nothing read starts no new generation, so that the battlefield isn't computed
// again for it (611.3a).
func TestAChangeOfAFactIsCountedOnceItHasBeenReadSinceTheLastChange(t *testing.T) {
	t.Parallel()

	var l layers.Layers
	l.ChangedIfRead(layers.Hands)
	if got := l.Changes(); got != 0 {
		t.Fatalf("changes with the fact never read = %d, want 0", got)
	}
	l.Read(layers.Hands)
	l.ChangedIfRead(layers.LifeTotals)
	l.ChangedIfRead(layers.Hands)
	l.ChangedIfRead(layers.Hands)

	if got := l.Changes(); got != 1 {
		t.Errorf("changes = %d, want 1: the read fact changed once before anything read it again", got)
	}
}
