package model

import (
	"fmt"
	"strings"
)

// Chosen is what a permanent chose as it entered (607.2d, 614.12a), which its linked abilities read as its [Object.Chosen].
// The zero value is nothing chosen, which "the chosen" value of no ability matches (607.5a).
type Chosen struct {
	CreatureType string   // a creature type (205.3m); "" for none
	Color        Color    // one of the five colors (105.4); 0 for none
	Word         string   // an anchor word (614.12c); "" for none
	CardType     CardType // a card type (205.2a); 0 for none
}

// ChooseCreatureTypeAsEnters returns "As [this permanent] enters, choose a creature type." (614.1c), a card's own ability, with its text:
// the player it would enter under the control of chooses before it enters (614.12a).
func ChooseCreatureTypeAsEnters(text string) Static {
	return itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    text,
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield },
		Modify: func(r Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.Chosen.CreatureType = r.ChooseCreatureType(m.Controller)
			return m
		},
	})
}

// ChooseColorAsEnters is [ChooseCreatureTypeAsEnters] for "As [this permanent] enters, choose a color.".
func ChooseColorAsEnters(text string) Static {
	return itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    text,
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield },
		Modify: func(r Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.Chosen.Color = r.ChooseColor(m.Controller)
			return m
		},
	})
}

// ChooseCardTypeAsEnters is [ChooseCreatureTypeAsEnters] for "As [this permanent] enters, choose a card type.", any of those an object can have (205.2a).
func ChooseCardTypeAsEnters(text string) Static {
	return itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    text,
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield },
		Modify: func(r Replacing, m ProposedZoneChange) ProposedZoneChange {
			names := cardTypeNames[CardTypeArtifact:]
			m.Chosen.CardType = CardTypeArtifact + CardType(r.ChooseOption(m.Controller, Purpose{Action: ActionChooseCardType}, names...))
			return m
		},
	})
}

// ChooseWordAsEnters is [ChooseCreatureTypeAsEnters] for "As [this permanent] enters, choose [an anchor word] or [another].", whose abilities are [Anchored] (614.12c).
func ChooseWordAsEnters(text string, words ...string) Static {
	return itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    text,
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield },
		Modify: func(r Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.Chosen.Word = words[r.ChooseOption(m.Controller, Purpose{Action: ActionChooseAnchorWord}, words...)]
			return m
		},
	})
}

// Anchored returns "[Anchor word] — [ability]" (614.12c): as long as the word was chosen as this permanent entered the battlefield, it has the ability,
// linked to the ability that has the player choose (607.2m). A triggered one's text is the line of the word in the Oracle text of its face.
func Anchored(word string, ability Ability) Static {
	return Static{
		anchor:    word,
		Condition: func(v View) bool { return v.Object(v.Source()).Chosen.Word == word },
		Effect:    Continuous{Objects: Matching{Filter: ObjectFilter{This: true}}, Mods: []Mod{GrantAbility{Ability: ability}}},
	}
}

// printedIn returns the anchored ability with the text of the triggered ability it grants: the line of its word in the Oracle text.
func (s Static) printedIn(oracle string) Static {
	grant, _ := s.Effect.Mods[0].(GrantAbility)
	t, ok := grant.Ability.(TriggeredAbility)
	if !ok {
		return s
	}
	for line := range strings.SplitSeq(oracle, "\n") {
		if strings.HasPrefix(line, "• "+s.anchor+" — ") {
			t.text = line
		}
	}
	if t.text == "" {
		t = t.failing(fmt.Errorf("an ability anchored to %q, a word of no line of the Oracle text", s.anchor))
	}
	s.Effect.Mods = []Mod{GrantAbility{Ability: t}}
	return s
}
