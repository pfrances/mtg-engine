package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestSegovianAngelFliesAndIsVigilant checks "Flying, vigilance".
func TestSegovianAngelFliesAndIsVigilant(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Segovian Angel")...))

	if got := mustPermanentNamed(t, g, 0, "Segovian Angel").Keywords; !got.Has(model.KeywordFlying) || !got.Has(model.KeywordVigilance) {
		t.Errorf("Segovian Angel has %v, want flying and vigilance", got)
	}
}
