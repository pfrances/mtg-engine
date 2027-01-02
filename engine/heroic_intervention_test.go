package engine_test

// Heroic Intervention: "Permanents you control gain hexproof and indestructible until end of turn."

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule611_2c_HeroicInterventionGivesTheKeywordsToThePermanentsYouControlWhenItResolves checks 611.2c, 702.11b, 702.12b: the permanents its controller controls as it resolves,
// and no others, gain hexproof and indestructible: Heartless Act, which resolves after it, doesn't destroy a creature that gained them, and a permanent that enters afterward
// doesn't have them, nor does one an opponent controls.
func TestRule611_2c_HeroicInterventionGivesTheKeywordsToThePermanentsYouControlWhenItResolves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(bears))}, model.ColorBlack, model.ColorColorless)
	mustCastWithManaInPool(t, g, 0, "Heroic Intervention", model.ColorGreen, model.ColorColorless)
	passAll(t, g) // Heroic Intervention resolves
	later := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	if !engine.HasKeyword(g, bears, model.KeywordHexproof) || !engine.HasKeyword(g, bears, model.KeywordIndestructible) {
		t.Errorf("a permanent its controller controlled as Heroic Intervention resolved lacks hexproof or indestructible")
	}
	for name, id := range map[string]model.ObjectID{"an opponent's permanent": theirs, "a permanent that entered afterward": later} {
		if engine.HasKeyword(g, id, model.KeywordHexproof) || engine.HasKeyword(g, id, model.KeywordIndestructible) {
			t.Errorf("%s has hexproof or indestructible, want neither", name)
		}
	}

	passAll(t, g) // Heartless Act resolves
	if got, want := permanentNames(g, 0), []string{"Grizzly Bears", "Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) names = %q, want %q: Heartless Act destroyed nothing", got, want)
	}
}

// TestRule611_2c_HeroicInterventionGivesTheKeywordsToPermanentsThatAreNotCreatures checks 611.2c, 702.11b: "Permanents you control" are all of them, a noncreature permanent too:
// Chromatic Lantern has hexproof and indestructible once Heroic Intervention has resolved.
func TestRule611_2c_HeroicInterventionGivesTheKeywordsToPermanentsThatAreNotCreatures(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	lantern := engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	mustCastWithManaInPool(t, g, 0, "Heroic Intervention", model.ColorGreen, model.ColorColorless)
	passAll(t, g)

	if !engine.HasKeyword(g, lantern, model.KeywordHexproof) || !engine.HasKeyword(g, lantern, model.KeywordIndestructible) {
		t.Errorf("Chromatic Lantern lacks hexproof or indestructible once Heroic Intervention resolved, want both")
	}
}
