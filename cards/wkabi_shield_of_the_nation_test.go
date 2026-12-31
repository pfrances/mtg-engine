package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWKabiMakesARhinoWhenYouAttackWithYourCommander checks "Whenever you attack with your commander, if you control an artifact with mana value 4 or greater,
// create a 4/4 green Rhino creature token with trample.": not with another's artifact, nor another's commander you control.
func TestWKabiMakesARhinoWhenYouAttackWithYourCommander(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		artifact, attacker string
		artifactOwner      model.PlayerID
		want               int
	}{
		"commander and a big artifact": {artifact: "Hedron Archive", attacker: "Tobias Andrion", want: 1},
		"a small artifact":             {artifact: "Mind Stone", attacker: "Tobias Andrion"},
		"an opponent's big artifact":   {artifact: "Hedron Archive", attacker: "Tobias Andrion", artifactOwner: 1},
		"another attacker than yours":  {artifact: "Hedron Archive", attacker: "Grizzly Bears"},
		"an opponent's commander":      {artifact: "Hedron Archive", attacker: "Lyra Dawnbringer"},
	} {
		permanents := permanentsNamed("W'Kabi, Shield of the Nation", "Tobias Andrion", "Grizzly Bears")
		permanents = append(permanents,
			engine.Permanent{Card: "Lyra Dawnbringer", Owner: 1},
			engine.Permanent{Card: c.artifact, Owner: c.artifactOwner, EnteredUnder: c.artifactOwner})
		g := mustGameOfFormatAt(t, model.FormatCommander, nil, marshalStart("Tobias Andrion", "Lyra Dawnbringer", permanents...))

		mustAttackWith(t, g, []string{c.attacker}, []model.PlayerID{1})

		if got := countNamed(g, 0, "Rhino Token"); got != c.want {
			t.Errorf("%s: Rhino tokens = %d, want %d", name, got, c.want)
			continue
		}
		if c.want == 0 {
			continue
		}
		rhino := mustPermanentNamed(t, g, 0, "Rhino Token")
		if !rhino.Keywords.Has(model.KeywordTrample) || !rhino.Colors.Has(model.ColorGreen) || !rhino.Subtypes.Has("Rhino") || rhino.Power != 4 || rhino.Toughness != 4 {
			t.Errorf("the token is %d/%d %v %v %v, want a 4/4 green Rhino with trample", rhino.Power, rhino.Toughness, rhino.Colors, rhino.Subtypes, rhino.Keywords)
		}
	}
}

// TestWKabiMakesNoRhinoIfTheArtifactLeaves checks that "if you control an artifact with mana value 4 or greater" is checked again as the ability resolves
// (603.4).
func TestWKabiMakesNoRhinoIfTheArtifactLeaves(t *testing.T) {
	t.Parallel()

	s := marshalStart("Tobias Andrion", "Lyra Dawnbringer",
		permanentsNamed("W'Kabi, Shield of the Nation", "Tobias Andrion", "Hedron Archive", "Forest", "Forest", "Forest")...)
	s.Players[0].Hand = []string{"Beast Within"}
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)
	commander := mustPermanentNamed(t, g, 0, "Tobias Andrion").ID
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: commander, Defender: 1})

	mustCast(t, g, "Beast Within", model.TargetObject(mustPermanentNamed(t, g, 0, "Hedron Archive").ID))
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Rhino Token"); got != 0 {
		t.Errorf("Rhino tokens = %d, want 0", got)
	}
}
