package api

import (
	"fmt"
	"strings"
	"testing"

	"t20engine/domain/book"
)

// Os guardas dos CATÁLOGOS (ALE-258).

// TestTheWholeCollectionComesOutInThePowersTab: a decisão do dono foi mandar TUDO, sem
// teto nem paginação. Se alguém puser um `[:60]` aqui um dia, este guarda cai.
func TestTheWholeCollectionComesOutInThePowersTab(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	rec := pedeNoMestre(t, s, eu, "GET", "/mestre/poderes", "")
	powers := book.Catalogs().Powers
	if !strings.Contains(rec.Body.String(), fmt.Sprintf("<span>Poderes</span><span>%d</span>", len(powers))) {
		t.Fatalf("a contagem não é a dos %d poderes", len(powers))
	}
	// O ÚLTIMO da lista, e não o primeiro: um teto cortaria pelo fim.
	last := powers[len(powers)-1]
	if !strings.Contains(rec.Body.String(), last.Name) {
		t.Errorf("o último poder (%q) não saiu — a lista foi cortada", last.Name)
	}
}
