package replacement

import "slices"

// Redirectable says an effect may change which object or player the event affects, as a redirection of damage does (614.9): the effects that may apply to it are
// then those of what it affects now, collected from w.
func (r *Process[E]) Redirectable(w eventReading) { r.redirects = w }

// redirected has the effects be those that may apply to the event as it is now, once the effect applied has made it affect another object or player than it did before
// (616.1f): those that have had their opportunity are kept, applying no more (614.5), and the others are those of the new one ([For]).
func (r *Process[E]) redirected(before E) {
	if r.redirects == nil {
		return
	}
	was, wasPlayer := before.Affected()
	if now, player := r.Event.Affected(); now == was && player == wasPlayer {
		return
	}
	var rs []Of[E]
	for i := range r.Effects {
		if r.applied[i] {
			rs = append(rs, r.Effects[i])
		}
	}
	kept := len(rs)
	for _, x := range For(r.redirects, r.Event) {
		if !slices.ContainsFunc(rs[:kept], func(k Of[E]) bool { return k.Same(&x) }) {
			rs = append(rs, x)
		}
	}
	r.Effects, r.applied = rs, make([]bool, len(rs))
	for i := range kept {
		r.applied[i] = true
	}
}
