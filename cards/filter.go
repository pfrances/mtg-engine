package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
)

// What several cards say of objects.

func this() engine.ObjectFilter { return engine.ObjectFilter{This: true} }

func creature() engine.ObjectFilter {
	return engine.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
}

func land() engine.ObjectFilter {
	return engine.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}
}

func creatureYouControl() engine.ObjectFilter { return youControl(creature()) }

// youControl is what the filter says, "you control".
func youControl(f engine.ObjectFilter) engine.ObjectFilter {
	f.Controller = engine.ControllerYou
	return f
}

// another is "another" and what the filter says.
func another(f engine.ObjectFilter) engine.ObjectFilter {
	f.Another = true
	return f
}

// anOpponentControls is what the filter says, "an opponent controls".
func anOpponentControls(f engine.ObjectFilter) engine.ObjectFilter {
	f.Controller = engine.ControllerOpponent
	return f
}

// nontoken is "nontoken" and what the filter says.
func nontoken(f engine.ObjectFilter) engine.ObjectFilter {
	f.Nontoken = true
	return f
}

// withDeathtouch is what the filter says, "with deathtouch".
func withDeathtouch(f engine.ObjectFilter) engine.ObjectFilter {
	f.Keywords |= model.NewKeywordSet(model.KeywordDeathtouch)
	return f
}
