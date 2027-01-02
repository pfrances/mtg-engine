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

// Attachment is what an instruction says permanents enter attached to ([AttachedTo]); its zero value is an instruction that says nothing of it.
type Attachment struct {
	to   ObjectID
	said bool
}

// AttachedTo is "attached to [that object]"; 0 is an object that is undefined, "that creature" when there is none (303.4i).
func AttachedTo(id ObjectID) Attachment { return Attachment{to: id, said: true} }

// To returns the object the instruction names, ok being false if it says nothing of what the permanents are attached to.
func (a Attachment) To() (id ObjectID, ok bool) { return a.to, a.said }
