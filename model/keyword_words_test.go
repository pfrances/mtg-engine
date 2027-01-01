package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule702_11e_LosingHexproofLosesHexproofFromToo checks 702.11e: the set an effect removes has the variants of its keywords, and only a set with hexproof gains one.
func TestRule702_11e_LosingHexproofLosesHexproofFromToo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		set, want model.KeywordSet
	}{
		{name: "hexproof", set: model.NewKeywordSet(model.KeywordHexproof), want: model.NewKeywordSet(model.KeywordHexproof, model.KeywordHexproofFrom)},
		{name: "another_keyword", set: model.NewKeywordSet(model.KeywordFlying), want: model.NewKeywordSet(model.KeywordFlying)},
		{name: "hexproof_from_alone", set: model.NewKeywordSet(model.KeywordHexproofFrom), want: model.NewKeywordSet(model.KeywordHexproofFrom)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.set.WithVariants(); got != tc.want {
				t.Errorf("WithVariants() = %b, want %b", got, tc.want)
			}
		})
	}
}
