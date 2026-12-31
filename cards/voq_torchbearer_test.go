package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestVoqEntersAsACopyOfACreatureCardInAGraveyard checks "You may have Voq enter as a copy of a creature card in a graveyard, except he's a Klingon Spy in addition to
// his other types and has menace.": he enters as a Hill Giant of an opponent's graveyard, whose card stays there (707.2, 614.12a).
func TestVoqEntersAsACopyOfACreatureCardInAGraveyard(t *testing.T) {
	t.Parallel()

	swamp := engine.Permanent{Card: "Swamp"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Voq, Torchbearer"}, Library: engine.NewLibrary("Swamp")},
			{Life: 20, Graveyard: []string{"Night's Whisper", "Hill Giant"}},
		},
		Battlefield: []engine.Permanent{swamp, swamp, swamp, swamp},
	})

	mustCastFromHandAndResolve(t, g)

	permanents := g.Permanents(0)
	voq, _ := g.Object(permanents[len(permanents)-1])
	if voq.Name != "Hill Giant" || mustObject(t, g, voq.ID).Power != 3 || !voq.Subtypes.Has("Giant") || !voq.Subtypes.Has("Klingon") || !voq.Subtypes.Has("Spy") ||
		!voq.Keywords.Has(model.KeywordMenace) {
		t.Errorf("Voq is %q %v %v, want a Giant Klingon Spy copy of Hill Giant with menace", voq.Name, voq.Subtypes, voq.Keywords)
	}
	if got := len(g.Graveyard(1)); got != 2 {
		t.Errorf("len(Graveyard(1)) = %d, want 2: the card copied stays there", got)
	}
}

// TestVoqAsACopyOfAChameleonCardMayEnterAsACopyAgain checks 707.5, 616.1f on "You may have Voq enter as a copy of a creature card in a graveyard": as a copy of a
// Chameleon card he has "You may have Chameleon enter as a copy of a creature you control", which applies too, so he enters as their Grizzly Bears.
func TestVoqAsACopyOfAChameleonCardMayEnterAsACopyAgain(t *testing.T) {
	t.Parallel()

	chooser := &copyingNamed{t: t, wanted: []string{"Chameleon, Master of Disguise", "Grizzly Bears"}}
	g := mustGameChoosingAt(t, chooser, voqStart("Chameleon, Master of Disguise", "Grizzly Bears"))

	mustCastFromHandAndResolve(t, g)

	permanents := g.Permanents(0)
	voq := mustObject(t, g, permanents[len(permanents)-1])
	if voq.Name != "Chameleon, Master of Disguise" || voq.Power != 2 || !voq.Subtypes.Has("Bear") || voq.Subtypes.Has("Spy") {
		t.Errorf("Voq is %q %v of power %d, want a copy of Grizzly Bears named Chameleon, which overwrites the first copy", voq.Name, voq.Subtypes, voq.Power)
	}
}

// TestVoqsOwnAbilityAppliesOnceThroughItsCopies checks 614.5: a copy that brings "You may have Voq enter as a copy of a creature card in a graveyard" back doesn't
// give it another opportunity, whether Voq copied a Voq card, or a Chameleon card and then a Voq their controller controls.
func TestVoqsOwnAbilityAppliesOnceThroughItsCopies(t *testing.T) {
	t.Parallel()

	const voq, chameleon = "Voq, Torchbearer", "Chameleon, Master of Disguise"
	for _, test := range []struct {
		name   string
		start  engine.Start
		wanted []string
		want   [][]string
	}{
		{"AVoqCard", voqStart(voq), []string{voq, voq}, [][]string{{voq}}},
		{"ADeclinedCopyOfACopy", voqStart(chameleon, "Grizzly Bears"), []string{chameleon}, [][]string{{chameleon}, {"Grizzly Bears"}}},
		{"AVoqThroughAChameleonCard", voqStart(chameleon, voq), []string{chameleon, voq, chameleon}, [][]string{{chameleon}, {voq}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			chooser := &copyingNamed{t: t, wanted: test.wanted}
			g := mustGameChoosingAt(t, chooser, test.start)

			mustCastFromHandAndResolve(t, g)

			if !slices.EqualFunc(chooser.offered, test.want, slices.Equal) {
				t.Errorf("offered to copy %q, want %q", chooser.offered, test.want)
			}
		})
	}
}

// voqStart is a start of player 0's main phase with Voq in their hand, the mana to cast him, the card in their opponent's graveyard and the permanents player 0 controls.
func voqStart(card string, permanents ...string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Voq, Torchbearer"}, Library: engine.NewLibrary("Swamp")},
			{Life: 20, Graveyard: []string{card}},
		},
		Battlefield: permanentsNamed(append([]string{"Swamp", "Swamp", "Swamp", "Swamp"}, permanents...)...),
	}
}

// copyingNamed copies, at each choice of what to copy, the object of the next name wanted, and none once none of them is offered or left to want; it keeps the names offered.
type copyingNamed struct {
	engine.DefaultChooser

	t       *testing.T
	wanted  []string
	offered [][]string
}

func (c *copyingNamed) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action != model.ActionCopy {
		return c.DefaultChooser.Choose(v, choice)
	}
	var offered []string
	for _, o := range choice.Options {
		object, _ := v.Object(o.Object)
		offered = append(offered, object.Name)
	}
	c.offered = append(c.offered, offered)
	if len(c.offered) > 8 { // a copy that offers itself again is offered again even once declined, so only the test's end stops the game
		c.t.Fatalf("offered to copy %q and on", c.offered)
	}
	if len(c.wanted) == 0 {
		return nil, true
	}
	i := slices.Index(offered, c.wanted[0])
	if i < 0 {
		return nil, true
	}
	c.wanted = c.wanted[1:]
	return []int{i}, true
}
