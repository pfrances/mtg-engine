package cards

import "mtg-engine/model"

// What several cards say of objects, as types: they are given to a trigger condition as its type argument, and to what takes a filter as their Filter().

// this is "this [object]", or the card's own name (201.5).
type this struct{}

func (this) Filter() model.ObjectFilter { return model.ObjectFilter{This: true} }

// creature is "creature".
type creature struct{}

func (creature) Filter() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
}

// land is "land".
type land struct{}

func (land) Filter() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}
}

// creatureYouControl is "creature you control".
type creatureYouControl struct{ youControl[creature] }

// youControl is what the filter says, "you control".
type youControl[F model.Filter] struct{}

func (youControl[F]) Filter() model.ObjectFilter {
	f := filter[F]()
	f.Controller = model.ControllerYou
	return f
}

// anOpponentControls is what the filter says, "an opponent controls".
type anOpponentControls[F model.Filter] struct{}

func (anOpponentControls[F]) Filter() model.ObjectFilter {
	f := filter[F]()
	f.Controller = model.ControllerOpponent
	return f
}

// another is "another" and what the filter says.
type another[F model.Filter] struct{}

func (another[F]) Filter() model.ObjectFilter {
	f := filter[F]()
	f.Another = true
	return f
}

// nontoken is "nontoken" and what the filter says.
type nontoken[F model.Filter] struct{}

func (nontoken[F]) Filter() model.ObjectFilter {
	f := filter[F]()
	f.Nontoken = true
	return f
}

// withDeathtouch is what the filter says, "with deathtouch".
type withDeathtouch[F model.Filter] struct{}

func (withDeathtouch[F]) Filter() model.ObjectFilter {
	f := filter[F]()
	f.Keywords |= model.NewKeywordSet(model.KeywordDeathtouch)
	return f
}

// filter returns what the type says, as data.
func filter[F model.Filter]() model.ObjectFilter {
	var f F
	return f.Filter()
}
