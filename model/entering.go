package model

// Entering is what an instruction to put cards onto the battlefield says of how they enter.
// Its zero value is what one that says nothing more means: under your control (110.2a), untapped (110.5b).
type Entering struct {
	// Under is who controls the permanents when the instruction doesn't give them to you (110.2a); nil if it does.
	Under EnteringControl
	// Tapped has them enter tapped (110.5b): they are seen so as they enter.
	Tapped bool
	// Attacking has the creatures enter attacking, during the combat phase: their controller chooses what each attacks, and they were never declared as attackers (508.4).
	// What enters otherwise than as a creature, or under the control of a player other than the attacking one, enters but never attacks (506.3a-b).
	Attacking bool
	// Counters are the counters the permanents enter with, besides those the rules give them (122.6): "put it onto the battlefield with a +1/+1 counter on it".
	// Their controller puts them (122.6a), through the replacement effects of counters put.
	Counters Counters
	// ThatIs are the modifications of the continuous effect that says the permanents put "[are] [characteristic]", "[have] [characteristic]" or don't have one (611.2e):
	// "That creature is a black Zombie in addition to its other colors and types." The effect applies simultaneously with their entering (611.2e), so what triggers
	// on their entering sees them with it (611.3c), and the effects of their own static abilities have an earlier timestamp (613.7n). The modifications, with fixed values
	// as [Ctx.Create]'s, are about the permanents put, the effect lasts until the end of the game (611.2a), and its "you" is the controller of what resolves.
	// What "becomes [characteristic]" or "gains [an ability]" applies once the permanent is on the battlefield (611.2e): that is [Ctx.Create], after the permanent is put.
	ThatIs []Mod
}

// EnteringControl is who controls the permanents an instruction puts onto the battlefield: [ControlOf] a player, or [OwnersControl].
//
//sumtype:decl
type EnteringControl interface{ isEnteringControl() }

// ControlOf is the control of the player, as "its controller puts it onto the battlefield" says.
type ControlOf PlayerID

// OwnersControl is the control of each card's owner, as "under their owners' control" says.
type OwnersControl struct{}

func (ControlOf) isEnteringControl()     {} // 110.2a
func (OwnersControl) isEnteringControl() {} // 110.2a
