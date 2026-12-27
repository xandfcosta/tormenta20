package live

import (
	"testing"
)

func user(id int64, role string) PresenceUser {
	return PresenceUser{UserID: id, Name: "u", Role: role}
}

func TestPresenceDedupByUser(t *testing.T) {
	p := NewPresenceRegistry()
	// Same user, two tabs (two sockets) in the same session → one roster entry.
	p.Join(1, "sockA", user(10, "player"))
	roster := p.Join(1, "sockB", user(10, "player"))
	if len(roster) != 1 || roster[0].UserID != 10 {
		t.Fatalf("roster=%+v, want a single user 10", roster)
	}
	// A second distinct user shows up too, sorted by userId.
	roster = p.Join(1, "sockC", user(4, "gm"))
	if len(roster) != 2 || roster[0].UserID != 4 || roster[1].UserID != 10 {
		t.Errorf("roster=%+v, want [4,10]", roster)
	}
}

func TestPresenceGmWins(t *testing.T) {
	p := NewPresenceRegistry()
	p.Join(1, "player-tab", user(7, "player"))
	roster := p.Join(1, "gm-tab", user(7, "gm")) // same user, one socket is GM
	if len(roster) != 1 || roster[0].Role != "gm" {
		t.Errorf("roster=%+v, want single user as gm", roster)
	}
}

func TestPresenceLeave(t *testing.T) {
	p := NewPresenceRegistry()
	p.Join(1, "a", user(10, "player"))
	p.Join(1, "b", user(20, "player"))

	roster, ok := p.Leave(1, "a")
	if !ok || len(roster) != 1 || roster[0].UserID != 20 {
		t.Errorf("after Leave: ok=%v roster=%+v, want [20]", ok, roster)
	}
	// Leaving a socket that isn't present announces nothing.
	if _, ok := p.Leave(1, "ghost"); ok {
		t.Error("leaving an absent socket should return ok=false")
	}
	// Last one leaves → empty roster, room cleaned up.
	roster, ok = p.Leave(1, "b")
	if !ok || len(roster) != 0 {
		t.Errorf("last Leave: ok=%v roster=%+v, want empty", ok, roster)
	}
}
