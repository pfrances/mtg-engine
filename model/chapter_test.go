package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule715_2a_AChapterAbilityHasTheNumberOfItsChapterSymbol checks 715.2a-b: the numerals of a chapter symbol start at I, which represents 1.
func TestRule715_2a_AChapterAbilityHasTheNumberOfItsChapterSymbol(t *testing.T) {
	t.Parallel()

	if a := model.Chapter(2, model.Do(nothing)); a.Chapter() != 2 || a.Check() != nil {
		t.Errorf("Chapter(2): Chapter(), Check() = %d, %v, want 2, nil", a.Chapter(), a.Check())
	}
	if a := model.Chapter(0, model.Do(nothing)); a.Check() == nil {
		t.Error("Chapter(0): Check() = nil, want an error")
	}
}
