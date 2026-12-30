package spellcast

import "mtg-engine/model"

// Announced is what a player announces, beyond the [Proposal], as they cast a spell, and what they announce as they activate an ability
// (601.2b-d, 602.2b); its zero value announces nothing, which is all a spell or ability without modes or targets needs.
type Announced struct {
	// Modes are the modes the player chooses for a modal spell or ability (601.2b), by index and in the order printed, one several times if it may be (700.2d); none for another.
	Modes []int
	// Targets are the targets the player chooses for the spell or ability (601.2c): a list for each instance of the word "target" in the modes chosen, in order.
	Targets [][]model.Target
	// Division is how the player divides what the spell or ability divides among its targets (601.2d), as Targets lists them: what each receives, at least 1,
	// and no share for an instance that divides nothing; nil if nothing is divided.
	Division [][]int
	// X is the value the player announces for X in the spell's mana cost or additional cost, or in the ability's activation cost (107.3a, 601.2b); it must be 0 without one.
	X int
	// Times is how many times the player pays the spell's optional cost paid any number of times, as multikicker (702.33c, 601.2b); it must be 0 without one.
	// [Proposal.Optional] doesn't list that cost.
	Times int
	// Paid is what the player names for the cost, if it asks for some (601.2b, 602.2b): those to tap, to sacrifice or to return (118.3), the cards to discard (701.9a), or the object to choose for a spell's additional or alternative cost (118.8, 118.9).
	Paid []model.ObjectID
}
