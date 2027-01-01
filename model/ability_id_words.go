package model

// AbilityID names an ability among those of an object: the same for the same instance as long as the object has it, whatever other abilities it gains or loses
// (113.2c), so that one listed earlier is never taken for another. An effect that gives the ability again, with a new timestamp, gives it a new id, so an action listed
// before is refused, even where the object kept the ability, as when the permanent granting it gets a new timestamp (613.7e).
// It is plain data, the same in a clone and in a game played again. It says nothing without its object: two copies of a card name their abilities alike.
// The zero AbilityID names no ability: take one from the actions listed.
type AbilityID struct {
	Face      string   // the name of the face that prints it; "" for a granted one, or for an emblem's
	Grantor   ObjectID // the object whose static ability grants it
	Effect    int      // the effect of a resolution that grants it, or that grants the static ability that does, by its number in the game
	Part      int      // counted from 1: its place in the face that prints it, or that of the static ability that grants it in what has that ability
	Mod       int      // the place of the grant in the effect that grants it (607.5)
	GrantedAt int      // the timestamp of the effect that grants it, or of the copy effect that gives it (613.7a); 0 for a printed one
}
