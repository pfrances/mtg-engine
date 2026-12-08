package model

// Station returns the station ability (702.184a), which a station card has at all times, whatever charge counters it has (722.4):
// "Tap another untapped creature you control: Put a number of charge counters on this permanent equal to the tapped creature's power. Activate only as a sorcery."
// The creature's power is read as the ability resolves, as it is then or as it last was (608.2h): [View.Paid] is the creature tapped.
func Station() ActivatedAbility {
	return ActivatedAbility{
		Cost:         Cost{TapUntapped: &ObjectFilter{Types: NewTypeSet(CardTypeCreature), Another: true, Controller: ControllerYou}},
		SorcerySpeed: true,
		Keyword:      KeywordStation,
		Effect: Do(func(ctx Ctx) {
			if paid := ctx.Paid(); len(paid) == 1 {
				ctx.PutCounters(CounterKindCharge, ctx.Object(paid[0]).Power, ctx.Source())
			}
		}),
	}
}

// StationSymbol is a station symbol with the text of its striation (722.2): "{N+}[abilities]" and, with a power and toughness box, "{N+}[abilities][P/T]".
type StationSymbol struct {
	// N is the number of charge counters from which the permanent has what follows (722.2a).
	N int
	// Keywords are the keyword abilities it has then; Static are its other static abilities that modify characteristics, each of which applies only as long as the permanent
	// has N or more charge counters on it: their Objects needn't say so.
	Keywords KeywordSet
	Static   []Continuous
	// PT is its power and toughness box, if it has one: the permanent is then a creature with those as its base power and toughness in addition to its other types (722.2b).
	PT *PT
}

// Stations returns the static abilities that modify characteristics which the station symbols of a station card are (722.2), to list among its [CopiableValues].Abilities.
func Stations(symbols ...StationSymbol) []Ability {
	var effects []Ability
	for _, s := range symbols {
		charged := func(v View) bool { return v.Object(v.Source()).Counters[CounterKindCharge] >= s.N }
		if s.Keywords != 0 || s.PT != nil {
			own := Continuous{Objects: Matching{Filter: ObjectFilter{This: true, Where: func(v View, _ Object) bool { return charged(v) }}}}
			if s.PT != nil {
				own.Mods = append(own.Mods, AddTypes{NewTypeSet(CardTypeCreature)}, SetPT{Fixed(*s.PT)})
			}
			if s.Keywords != 0 {
				own.Mods = append(own.Mods, AddKeywords{s.Keywords})
			}
			effects = append(effects, Static{Effect: own})
		}
		for _, e := range s.Static {
			if m, ok := e.Objects.(Matching); ok { // a scope that isn't one is rejected by [Continuous.checkStatic]
				where := m.Filter.Where
				m.Filter.Where = func(v View, o Object) bool { return charged(v) && (where == nil || where(v, o)) }
				e.Objects = m
			}
			effects = append(effects, Static{Effect: e})
		}
	}
	return effects
}
