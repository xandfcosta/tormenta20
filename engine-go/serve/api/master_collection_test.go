package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"t20engine/domain/book"
)

// Os guardas dos CATÁLOGOS (ALE-258).

func TestACatalogSceneDrawsTheWholeCatalog(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	rec := pedeNoMestre(t, s, eu, "GET", "/mestre/condicoes", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	body := rec.Body.String()
	a := book.Catalogs()
	if !strings.Contains(body, fmt.Sprintf("<span>Condições</span><span>%d</span>", len(a.Conditions))) {
		t.Errorf("a contagem não é a das %d condições", len(a.Conditions))
	}
	// Uma condição de verdade, e o texto dela: sem isso o teste passaria com a
	// cena desenhando só o cabeçalho.
	if !strings.Contains(body, "Abalado") {
		t.Error("a condição Abalado não está na página")
	}
	if strings.Contains(body, "Bola de Fogo") {
		t.Error("a aba Condições desenhou magia — a aba não é um catálogo só")
	}
}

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

// TestSearchingSweepsTheEightCatalogsFromAnyScene.
//
// Este guarda cobrava a FILEIRA DE ABAS, que sumiu na ALE-264 — cada catálogo
// virou uma parada do trilho, e ter as duas coisas seria o mesmo estado
// desenhado em dois lugares. O que ele protegia CONTINUA valendo e é o que ele
// cobra agora: com termo digitado a busca varre os OITO catálogos, não só o da
// cena. É a ALE-22 — "bola de fogo" digitado em Condições dizia "nada
// encontrado" com a magia existindo.
func TestSearchingSweepsTheEightCatalogsFromAnyScene(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	// Da cena das CONDIÇÕES, buscando uma MAGIA.
	body := pedeNoMestre(t, s, eu, "GET", "/mestre/condicoes?busca=bola+de+fogo", "").Body.String()
	if !strings.Contains(body, "Bola de Fogo") {
		t.Error("a busca da cena de condições não achou a magia — voltou a filtrar só a aba")
	}
	// O CONTROLE: sem termo, a cena mostra só o catálogo dela.
	so := pedeNoMestre(t, s, eu, "GET", "/mestre/condicoes", "").Body.String()
	if strings.Contains(so, "Bola de Fogo") {
		t.Error("sem busca a cena das condições trouxe magia")
	}
}
