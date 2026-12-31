package cards

import "mtg-engine/model"

// What is printed on a card comes from Scryfall's Oracle cards, which `task cards-data` writes into printed_gen.go for the cards names.txt names:
// a card's code writes only what the card does, and takes the rest by name with [face].

// printed is what is printed on a card as a whole, in Scryfall's words where the model has none.
type printed struct {
	Name          string       // Scryfall's name of the card, which joins its faces' with " // " for a card with several
	Layout        string       // Scryfall's layout of the card: "normal", "split", "adventure", "transform", "modal_dfc", "prototype"
	Faces         []string     // the names of its faces, the front one first, which [printedFace] knows
	ManaValue     int          // its mana value (202.3)
	ColorIdentity model.Colors // Scryfall's, which the tests compare [model.OracleCard.ColorIdentity] with: the engine reads that one
	Keywords      []string     // the keywords of its Oracle text, as Scryfall lists them
	Prototype     *printedPrototype
	// PTBox is the power and toughness box that belongs to an ability of its face that isn't a creature's, which has no power or toughness (208.3) until something makes it one:
	// a Spacecraft's station symbol's (722.2b). nil for a card without one. A Vehicle's box is its face's power and toughness (301.7a).
	PTBox *model.PT
}

// printedPrototype is a prototype card's alternative mana cost, power and toughness (719.2).
type printedPrototype struct {
	ManaCost         model.ManaCost
	Power, Toughness int
}

// face returns the copiable values of the face named so: what is printed on it ([printedFace]) and what the face does, which behavior gives.
// behavior writes none of what is printed: its name, mana cost, types, power, toughness, loyalty, color indicator and Oracle text, which this sets over it.
// A name that is no face of a card of names.txt gives behavior with that name alone, which a test of the cards reports.
func face(name string, behavior model.CopiableValues) model.CopiableValues {
	p, ok := printedFace(name)
	if !ok {
		behavior.Name = name
		return behavior
	}
	keywords, restrictions := behavior.Keywords, behavior.Restrictions
	behavior.Characteristics = p.Characteristics
	behavior.Keywords, behavior.Restrictions = keywords, restrictions
	behavior.Oracle = p.Oracle
	behavior.StationPTBox = ptBox(name) != nil
	return behavior
}

// ptBox returns the power and toughness box printed on the named card, whose face isn't a creature's ([printed].PTBox): a Spacecraft's station symbol's (722.2b).
func ptBox(name string) *model.PT {
	p, _ := printedCard(name)
	return p.PTBox
}

// prototypeOf returns the prototype card (719.1) whose card is the one given, and whose prototype is the one printed on it.
func prototypeOf(card *model.OracleCard) *model.OracleCard {
	name := card.Front().Name
	p, _ := printedCard(name)
	if p.Prototype == nil {
		return card // a test of the cards reports a card built as a prototype that isn't one
	}
	return model.Prototype(card, p.Prototype.ManaCost, p.Prototype.Power, p.Prototype.Toughness)
}
