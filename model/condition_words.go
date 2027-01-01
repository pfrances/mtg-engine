package model

// Batch is the events that happened at once (603.2), as a source sees them. Nothing changes the events once they happened.
type Batch struct {
	Events []Event
	Hidden []bool // whether the source doesn't see the event of the index; nil if it sees them all
}

// Seen yields the events the source sees, leaving out those [Batch.Hidden] marks, each with its index in [Batch.Events].
func (b Batch) Seen(yield func(int, Event) bool) {
	for i, e := range b.Events {
		if (b.Hidden == nil || !b.Hidden[i]) && !yield(i, e) {
			return
		}
	}
}

// Group is what the events of an occurrence have in common, and what each of them says, in order.
type Group[K, M comparable] struct {
	Key     K
	Members List[M]
}
