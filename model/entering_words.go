package model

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
