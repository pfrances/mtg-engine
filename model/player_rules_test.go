package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule613_11_ARuleAboutTheMaximumHandSizeChangesWhatTheEarlierOnesMade checks 402.2 and 613.11: an increase or reduction of no maximum gives none back, and a rule
// that says what it is does.
func TestRule613_11_ARuleAboutTheMaximumHandSizeChangesWhatTheEarlierOnesMade(t *testing.T) {
	t.Parallel()

	noMaximum := model.HandSize{NoMaximum: true}
	for _, tt := range []struct {
		name string
		rule model.HandSizeRule
		was  model.HandSize
		want model.HandSize
	}{
		{name: "no_maximum", rule: model.NoMaximumHandSize{}, was: model.HandSize{Cards: 7}, want: noMaximum},
		{name: "set_over_no_maximum", rule: model.SetMaximumHandSize{N: 2}, was: noMaximum, want: model.HandSize{Cards: 2}},
		{name: "reduced", rule: model.ModifyMaximumHandSize{By: -1}, was: model.HandSize{Cards: 7}, want: model.HandSize{Cards: 6}},
		{name: "reduced_with_no_maximum", rule: model.ModifyMaximumHandSize{By: -1}, was: noMaximum, want: noMaximum},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.rule.Apply(tt.was); got != tt.want {
				t.Errorf("Apply(%+v) = %+v, want %+v", tt.was, got, tt.want)
			}
		})
	}
}
