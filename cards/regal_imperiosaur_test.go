package cards_test

import "testing"

// TestRegalImperiosaurPumpsYourOtherDinosaurs checks "Other Dinosaurs you control get +1/+1.": not itself, nor an opponent's.
func TestRegalImperiosaurPumpsYourOtherDinosaurs(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(opponents("Gigantosaurus"), "Regal Imperiosaur", "Gigantosaurus")...))

	if got := powerToughness(t, g, "Gigantosaurus"); got != [2]int{11, 11} {
		t.Errorf("your Gigantosaurus = %v, want 11/11", got)
	}
	if got := powerToughness(t, g, "Regal Imperiosaur"); got != [2]int{5, 4} {
		t.Errorf("Regal Imperiosaur = %v, want 5/4", got)
	}
	if got := mustPermanentNamed(t, g, 1, "Gigantosaurus").Power; got != 10 {
		t.Errorf("an opponent's Gigantosaurus = %d power, want 10", got)
	}
}
