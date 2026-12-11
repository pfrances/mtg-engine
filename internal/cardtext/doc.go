// Package cardtext compiles a card's rules text, as [model] writes it, into what the engine plays: the faces of a card (109.3) with their abilities (113.3),
// the modifications a continuous effect makes of objects in the layers (611.2, 613.1), the face a copy has (707.2, 707.5), and the costs the engine pays (118.1).
// Nothing it returns is modified once made: every object of a card, every copy of it and every clone of a game share it.
// It also declares the game's timestamp and continuous effect ID types, Timestamp and EffectID, as the abilities it compiles hold them in their identity (607.5, 613.7a).
package cardtext
