package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule105_2c_ColorlessIsNotAColor checks 105.1, 105.2c: a set of colors holds no colorless, and counts each of its colors once.
func TestRule105_2c_ColorlessIsNotAColor(t *testing.T) {
	t.Parallel()

	colors := model.NewColors(model.ColorColorless, model.ColorWhite, model.ColorWhite, model.ColorBlue)
	if got := colors.Count(); got != 2 {
		t.Errorf("Count() of colorless, white, white, blue = %d, want 2", got)
	}
	tests := []struct {
		color model.Color
		want  bool
	}{
		{color: model.ColorWhite, want: true},
		{color: model.ColorBlue, want: true},
		{color: model.ColorBlack},
		{color: model.ColorColorless},
	}
	for _, tc := range tests {
		if got := colors.Has(tc.color); got != tc.want {
			t.Errorf("Has(%v) of colorless, white, white, blue = %t, want %t", tc.color, got, tc.want)
		}
	}
}
