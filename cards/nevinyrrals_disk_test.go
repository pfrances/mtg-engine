package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestNevinyrralsDiskDestroysArtifactsCreaturesAndEnchantments checks "{1}, {T}: Destroy all artifacts, creatures, and enchantments.".
func TestNevinyrralsDiskDestroysArtifactsCreaturesAndEnchantments(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Nevinyrral's Disk", "Forest", "Sol Ring"), theirs("Hill Giant", "Glorious Anthem", "Island")...)...))

	mustActivateAndResolve(t, g, "Nevinyrral's Disk", 1)

	for name, want := range map[string]int{"Nevinyrral's Disk": 0, "Sol Ring": 0, "Hill Giant": 0, "Glorious Anthem": 0, "Forest": 1, "Island": 1} {
		if got := permanentsCount(g, name); got != want {
			t.Errorf("%d %s left, want %d", got, name, want)
		}
	}
}

// TestNevinyrralsDiskEntersTapped checks "This artifact enters tapped.": tapped, its {T} can't be paid, with a land left for the {1}.
func TestNevinyrralsDiskEntersTapped(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Nevinyrral's Disk"}, lands("Forest", 5)...))

	mustCastAndResolve(t, g, "Nevinyrral's Disk")

	if !mustPermanentNamed(t, g, 0, "Nevinyrral's Disk").Tapped {
		t.Error("Nevinyrral's Disk is untapped, want it tapped")
	}
	assertCantActivate(t, g, "Nevinyrral's Disk", 1, engine.CastChoices{})
}

// TestNevinyrralsDiskDestroysNothingWithoutMana checks "{1}".
func TestNevinyrralsDiskDestroysNothingWithoutMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Nevinyrral's Disk")...))

	assertCantActivate(t, g, "Nevinyrral's Disk", 1, engine.CastChoices{})
}
