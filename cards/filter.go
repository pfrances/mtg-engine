package cards

import "mtg-engine/model"

// What several cards say of objects.

func this() model.ObjectFilter { return model.ObjectFilter{This: true} }

func creature() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
}

func land() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}
}

func creatureYouControl() model.ObjectFilter { return youControl(creature()) }

// youControl is what the filter says, "you control".
func youControl(f model.ObjectFilter) model.ObjectFilter {
	f.Controller = model.ControllerYou
	return f
}

// another is "another" and what the filter says.
func another(f model.ObjectFilter) model.ObjectFilter {
	f.Another = true
	return f
}

// anOpponentControls is what the filter says, "an opponent controls".
func anOpponentControls(f model.ObjectFilter) model.ObjectFilter {
	f.Controller = model.ControllerOpponent
	return f
}

// nontoken is "nontoken" and what the filter says.
func nontoken(f model.ObjectFilter) model.ObjectFilter {
	f.Nontoken = true
	return f
}

// withDeathtouch is what the filter says, "with deathtouch".
func withDeathtouch(f model.ObjectFilter) model.ObjectFilter {
	f.Keywords |= model.NewKeywordSet(model.KeywordDeathtouch)
	return f
}

// withToxic is what the filter says, "with toxic".
func withToxic(f model.ObjectFilter) model.ObjectFilter {
	f.Keywords |= model.NewKeywordSet(model.KeywordToxic)
	return f
}
