package model_test

import (
	"maps"
	"testing"

	"mtg-engine/model"
)

// TestASourceSeesTheEventsOfABatchThatAreNotHiddenFromIt checks what [model.Batch.Seen] promises a consumer (ADR 0004, issue 181):
// each event not hidden from the source is given with its index, and a range over them may stop.
func TestASourceSeesTheEventsOfABatchThatAreNotHiddenFromIt(t *testing.T) {
	t.Parallel()

	events := []model.Event{model.Tapped{Object: 1}, model.Tapped{Object: 2}, model.Tapped{Object: 3}}
	tests := []struct {
		name   string
		hidden []bool
		want   map[int]model.Event
	}{
		{name: "all_seen", want: map[int]model.Event{0: events[0], 1: events[1], 2: events[2]}},
		{name: "one_hidden", hidden: []bool{false, true, false}, want: map[int]model.Event{0: events[0], 2: events[2]}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			batch := model.Batch{Events: events, Hidden: tc.hidden}
			if got := maps.Collect(batch.Seen); !maps.Equal(got, tc.want) {
				t.Errorf("Seen() = %v, want %v", got, tc.want)
			}
			n := 0
			for range batch.Seen {
				n++
				break
			}
			if n != 1 {
				t.Errorf("Seen() gave %d events to a range that stops at the first, want 1", n)
			}
		})
	}
}
