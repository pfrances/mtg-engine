package model

// Station returns the station ability (702.184a), which a station card has at all times, whatever charge counters it has (722.4):
// "Tap another untapped creature you control: Put a number of charge counters on this permanent equal to the tapped creature's power. Activate only as a sorcery."
// The creature's power is read as the ability resolves, as it is then or as it last was (608.2h): [View.Paid] is the creature tapped.
func Station() ActivatedAbility {
	return ActivatedAbility{
		Cost:         Cost{TapUntapped: NamedCost{N: 1, Filter: &ObjectFilter{Types: NewTypeSet(CardTypeCreature), Another: true, Controller: You()}}},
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
	// Keywords are the keyword abilities it has then, and Abilities its other abilities: Lumen-Class Frigate's "Other creatures you control get +1/+1",
	// Kavaron's activated ability. A static ability among them is granted as the layers apply in layer 6, so it can't change control or types (see [GrantAbility]).
	Keywords  KeywordSet
	Abilities []Ability
	// PT is its power and toughness box, if it has one: the permanent is then a creature with those as its base power and toughness in addition to its other types (722.2b).
	// They are set in layer 7b, not by a characteristic-defining ability, as they are set only if a condition is met (604.3a(5)).
	PT *PT
}

// Stations returns the static abilities which the station symbols of a station card are (722.2a), to list among its [CopiableValues].Abilities, one for each:
// "As long as this permanent has N or more charge counters on it, it has [abilities]" (722.2a), and, with a power and toughness box, "is a creature with base power
// and toughness [P/T] in addition to its other types" (722.2b).
func Stations(symbols ...StationSymbol) []Ability {
	var effects []Ability
	for _, s := range symbols {
		charged := func(v View, _ Object) bool { return v.Object(v.Source()).Counters.Of(CounterKindCharge) >= s.N }
		own := Continuous{Objects: Matching{Filter: ObjectFilter{This: true, Where: charged}}}
		if s.PT != nil {
			own.Mods = append(own.Mods, AddTypes{NewTypeSet(CardTypeCreature)}, SetPT{Fixed(*s.PT)})
		}
		if s.Keywords != 0 {
			own.Mods = append(own.Mods, AddKeywords{s.Keywords})
		}
		for _, a := range s.Abilities {
			own.Mods = append(own.Mods, GrantAbility{Ability: a})
		}
		effects = append(effects, Static{Effect: own})
	}
	return effects
}
