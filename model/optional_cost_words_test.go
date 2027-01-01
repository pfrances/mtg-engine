package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule702_33d_EachPaymentOfAKickerOrSquadCostIsRecorded checks 702.33c, 702.33d, 702.157a: a spell may be kicked several times, and its squad cost paid several times.
// No other cost is recorded there: replicate's payments are kept for each instance of it (702.56b), and a gift's with its opponent (702.174a).
func TestRule702_33d_EachPaymentOfAKickerOrSquadCostIsRecorded(t *testing.T) {
	t.Parallel()

	var paid model.OptionalPaid
	paid.Pay(model.OptionalCostKindKicker, 1)
	paid.Pay(model.OptionalCostKindKicker, 2)
	paid.Pay(model.OptionalCostKindSquad, 2)
	paid.Pay(model.OptionalCostKindReplicate, 1)
	paid.Pay(model.OptionalCostKindGift, 1)
	paid.Pay(model.OptionalCostKindNone, 1)

	if want := (model.OptionalPaid{Kicked: 3, Squad: 2}); paid != want {
		t.Errorf("Pay() recorded %+v, want %+v", paid, want)
	}
}
