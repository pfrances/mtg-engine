package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRecipientsAreThePermanentsOrPlayersNamedInOrder checks what damage dealt to several at once is given (120.1, issue 181): one recipient for each, as named,
// and none for none.
func TestRecipientsAreThePermanentsOrPlayersNamedInOrder(t *testing.T) {
	t.Parallel()

	objects := []model.Recipient{model.RecipientObject(7), model.RecipientObject(3)}
	if got := model.RecipientObjects(7, 3); !slices.Equal(got, objects) {
		t.Errorf("RecipientObjects(7, 3) = %v, want %v", got, objects)
	}
	players := []model.Recipient{model.RecipientPlayer(2), model.RecipientPlayer(1)}
	if got := model.RecipientPlayers(2, 1); !slices.Equal(got, players) {
		t.Errorf("RecipientPlayers(2, 1) = %v, want %v", got, players)
	}
	if got := len(model.RecipientPlayers()) + len(model.RecipientObjects()); got != 0 {
		t.Errorf("RecipientPlayers() and RecipientObjects() give %d recipients, want 0", got)
	}
}

// TestTheZeroRecipientIsNeitherAPlayerNorAPermanent checks that no player is a recipient by accident (issue 181).
func TestTheZeroRecipientIsNeitherAPlayerNorAPermanent(t *testing.T) {
	t.Parallel()

	var none model.Recipient
	_, isPlayer := none.Player()
	_, isObject := none.Object()
	if isPlayer || isObject || none.Is(0) {
		t.Errorf("zero Recipient: player %t, permanent %t, Is(0) %t, want none of them", isPlayer, isObject, none.Is(0))
	}
}
