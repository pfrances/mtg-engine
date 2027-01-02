package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestDivineVisitationCreatesAngelsInsteadOfYourCreatureTokens checks "If one or more creature tokens would be created under your control, that many 4/4 white
// Angel creature tokens with flying and vigilance are created instead.": as many as Anointed Procession has them be, none for another player's creature tokens,
// and the tokens that are no creatures are created.
func TestDivineVisitationCreatesAngelsInsteadOfYourCreatureTokens(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name            string
		spell           string
		yours, theirs   []string
		token           string // what the spell would create, and how many of them and of Angels you then have
		created, angels int
	}{
		{name: "yours", spell: "Moan of the Unhallowed", yours: []string{"Divine Visitation"}, token: "Zombie Token", angels: 2},
		{name: "doubled", spell: "Moan of the Unhallowed", yours: []string{"Divine Visitation", "Anointed Procession"}, token: "Zombie Token", angels: 4},
		{name: "another_players", spell: "Moan of the Unhallowed", theirs: []string{"Divine Visitation"}, token: "Zombie Token", created: 2},
		{name: "no_creature", spell: "Rapacious Dragon", yours: []string{"Divine Visitation"}, token: "Treasure Token", created: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			lands := []string{"Swamp", "Swamp", "Swamp", "Mountain", "Mountain"}
			g := mustGameAt(t, mainPhase([]string{tc.spell}, append(with(theirs(tc.theirs...), lands...), permanentsNamed(tc.yours...)...)...))

			mustCastAndResolve(t, g, tc.spell)

			if got := countNamed(g, 0, tc.token); got != tc.created {
				t.Errorf("%d %s, want %d", got, tc.token, tc.created)
			}
			if got := countNamed(g, 0, "Angel Token"); got != tc.angels {
				t.Errorf("%d Angel tokens, want %d", got, tc.angels)
			}
		})
	}
}

// TestDivineVisitationsAngelsAreAsItSays checks "4/4 white Angel creature tokens with flying and vigilance".
func TestDivineVisitationsAngelsAreAsItSays(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Moan of the Unhallowed"}, permanentsNamed("Divine Visitation", "Swamp", "Swamp", "Swamp", "Swamp")...))

	mustCastAndResolve(t, g, "Moan of the Unhallowed")

	angel := mustPermanentNamed(t, g, 0, "Angel Token")
	if angel.Power != 4 || angel.Toughness != 4 || angel.Colors != model.NewColors(model.ColorWhite) ||
		!angel.Keywords.Has(model.KeywordFlying) || !angel.Keywords.Has(model.KeywordVigilance) {
		t.Errorf("Angel token = %d/%d %v with %v, want a 4/4 white one with flying and vigilance", angel.Power, angel.Toughness, angel.Colors, angel.Keywords)
	}
}

// TestDivineVisitationGoesByTheDefinitionOfTheTokens checks 701.7b: it applies before any continuous effect modifies the tokens' characteristics, so the
// Treasure tokens of Rapacious Dragon are created though they will be creatures as artifacts are.
func TestDivineVisitationGoesByTheDefinitionOfTheTokens(t *testing.T) {
	t.Parallel()

	const dragon = "Rapacious Dragon"
	g := mustAnimatedArtifactsGame(t, mainPhase([]string{dragon},
		permanentsNamed("Divine Visitation", "Probe Animator", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...))

	mustCastAndResolve(t, g, dragon)

	if treasures, angels := countNamed(g, 0, "Treasure Token"), countNamed(g, 0, "Angel Token"); treasures != 2 || angels != 0 {
		t.Errorf("%d Treasure tokens and %d Angel tokens, want 2 and none", treasures, angels)
	}
}
