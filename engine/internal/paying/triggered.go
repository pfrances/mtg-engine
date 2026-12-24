package paying

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// triggeredManaReading is what finding a player's triggered mana abilities asks (605.1b).
type triggeredManaReading interface {
	Battlefield() []model.ObjectID
	Characteristics(id model.ObjectID) layers.Characteristics
	Controller(id model.ObjectID) model.PlayerID
}

// triggeredMana is a triggered mana ability (605.1b) and the permanent that has it.
type triggeredMana struct {
	source  model.ObjectID
	ability *cardtext.TriggeredManaDef
}

// triggeredManaAbilities returns the triggered mana abilities of the permanents player p controls, those that trigger as they tap a permanent for mana.
func triggeredManaAbilities(g triggeredManaReading, p model.PlayerID) []triggeredMana {
	var triggered []triggeredMana
	for _, id := range g.Battlefield() {
		if g.Controller(id) != p {
			continue
		}
		for _, ab := range g.Characteristics(id).Abilities {
			if a, ok := ab.Def.(*cardtext.TriggeredManaDef); ok {
				triggered = append(triggered, triggeredMana{source: id, ability: a})
			}
		}
	}
	return triggered
}

// adds returns the mana the triggered ability adds as the mana ability produces the mana: none unless the ability tapped its permanent (106.12) for mana of its type (106.12a).
func (t triggeredMana) adds(ability *cardtext.ManaDef, produced model.Mana) model.Mana {
	if !ability.Cost.Tap || produced[t.ability.TapsFor] == 0 {
		return model.Mana{}
	}
	return t.ability.Adds
}

// addTriggered adds to the mana of each way of activating the ability what the triggered mana abilities add with it, so that the game counts it as it pays (601.2g).
func addTriggered(ways []manaOption, triggered []triggeredMana, ability *cardtext.ManaDef) {
	for i := range ways {
		for _, t := range triggered {
			ways[i].also = withMana(ways[i].also, t.adds(ability, ways[i].mana))
		}
		ways[i].mana = withMana(ways[i].mana, ways[i].also)
	}
}
