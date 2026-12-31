package layers

import "mtg-engine/model"

// CountersIn returns the counters the object has in the state: its own, or those it would enter the battlefield with ([ObjectState.Entering]).
func (o *Object) CountersIn(st ObjectState) model.Counters {
	if st.Entering != nil {
		return *st.Entering
	}
	return o.Counters
}

// keywordStamps returns the timestamps of the keyword counters the object has in the state ([Object.KeywordStamps]). Those it would enter with are put as it does,
// after every timestamp given (613.7c).
func (l *Layers) keywordStamps(o *Object, st ObjectState) []CounterStamp {
	if st.Entering == nil {
		return o.KeywordStamps
	}
	var stamps []CounterStamp
	for kind := range st.Entering.All() {
		if _, ok := kind.Keyword(); ok {
			stamps = append(stamps, CounterStamp{Kind: kind, At: l.clock + 1})
		}
	}
	return stamps
}
