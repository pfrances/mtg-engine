// Package model is the domain model: the vocabulary of the Comprehensive Rules, what is printed on cards, the events of a game,
// and the contracts between the cards and the engine. Nothing in it changes during a game: the state of a game is the engine's.
package model

// CardID identifies a physical card for the whole game, whichever zone it is in and however many objects it has been (400.7).
type CardID int

// ObjectID identifies an object in the game. A card that changes zones becomes a new object with a new ID (400.7), and no ID is ever used twice.
// No object has ID 0.
type ObjectID int

// PlayerID identifies a player by their seat: player 0 takes the first turn, and turn order follows the IDs (101.4).
type PlayerID int
