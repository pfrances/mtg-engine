package model

// Casting is a spell a player proposes to cast, as the permissions and prohibitions see it (601.3).
type Casting struct {
	Player PlayerID // who casts it
	// Spell is the spell with the choices being considered (601.3a-b), but for what the value of X changes.
	Spell SpellQualities
	From  Zone // the zone it is cast from (601.2a)
	// AlternativeCost is which alternative cost it is cast for, or 0 for its mana cost (601.2b).
	AlternativeCost AlternativeCostKind
	// Modes are the modes chosen (601.2b, 700.2) and Targets the targets chosen for every instance of the word "target", in order (601.2c);
	// both are nil while the player only may begin to cast the spell (601.3), before they choose them. A rule that reads them must then cover
	// no spell, as some choice may get around it (601.3a): it covers spells for what they target, never for targeting nothing.
	// The legality check (601.2e) and the total cost (601.2f) see them.
	Modes   []int
	Targets []Target
	// Active is whose turn it is, Turn the number of the turn, counted from 1, and Step the step; SorceryTiming reports whether the player could cast a sorcery now (117.1a).
	// Turn tells "a later turn" from this one, as in "after the current turn has ended" (702.185a).
	Active        PlayerID
	Turn          int
	Step          Step
	SorceryTiming bool
}
