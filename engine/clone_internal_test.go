package engine

import "testing"

// TestCloneMidBatchKeepsItsOwnLeftHosts checks #103: a game cloned while a batch is open, after permanents left the battlefield, keeps its own list of them
// (a bestowed or enchanting permanent is unattached from them as the batch closes, 701.3d), so what leaves in one game doesn't unattach what is attached to a permanent in the other.
// The white-box test reaches the open batch, which no act leaves open but a choice made in the middle of one.
func TestCloneMidBatchKeepsItsOwnLeftHosts(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	for range 3 { // three hosts leave: the list then has room for a fourth, in its backing array
		PutOntoBattlefield(g, 1, "Grizzly Bears")
	}
	hosts := make([]ObjectID, 0, 5)
	for range 2 {
		hosts = append(hosts, PutOntoBattlefield(g, 1, "Grizzly Bears"))
	}
	auras := make([]ObjectID, 0, 2)
	for _, h := range hosts {
		aura := PutOntoBattlefield(g, 0, "Control Magic")
		if !Attach(g, aura, h) {
			t.Fatalf("Attach(Control Magic, Grizzly Bears) = false, want true")
		}
		auras = append(auras, aura)
	}
	g.beginSimultaneous()
	for _, id := range g.Permanents(1)[:3] {
		g.move(zoneMove{id: id, enters: objectState{zone: zoneGraveyard}})
	}
	clone := g.Clone()

	g.move(zoneMove{id: hosts[0], enters: objectState{zone: zoneGraveyard}})
	clone.move(zoneMove{id: hosts[1], enters: objectState{zone: zoneGraveyard}})
	g.endSimultaneous()
	clone.endSimultaneous()

	if got := g.objects[auras[0]].attachedTo; got != 0 {
		t.Errorf("in the original game, Control Magic on the Grizzly Bears that left is attached to %d, want nothing", got)
	}
	if got := g.objects[auras[1]].attachedTo; got != hosts[1] {
		t.Errorf("in the original game, Control Magic on the Grizzly Bears that left in the clone is attached to %d, want %d: the clone's host leaving was seen by the original", got, hosts[1])
	}
	if got := clone.objects[auras[1]].attachedTo; got != 0 {
		t.Errorf("in the clone, Control Magic on the Grizzly Bears that left is attached to %d, want nothing", got)
	}
	if got := clone.objects[auras[0]].attachedTo; got != hosts[0] {
		t.Errorf("in the clone, Control Magic on the Grizzly Bears that left in the original is attached to %d, want %d: the original's host leaving was seen by the clone", got, hosts[0])
	}
}
