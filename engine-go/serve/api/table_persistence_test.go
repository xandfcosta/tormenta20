package api

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// A GRAVAÇÃO DO TABULEIRO, pelo caminho inteiro: comando da Mesa, regra, disco.
//
// A mesa não pode rodar de memória em silêncio, e são dois casos: a mutação CHEGA
// ao disco, e a que não chega volta RECUSADA com a frase.

// UMA MUTAÇÃO PELA CENA CHEGA AO DISCO.
//
// Os casos do `board_store_test.go` dirigem o STORE direto; nenhum mede o
// caminho inteiro. Sem este, apagar a gravação não quebra teste nenhum.
func TestACommandFromTheTableReachesTheDisk(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	f.seedOpenBoard(t, "stone")
	sheet, _ := sceneIds(t, f)

	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/pecas", `{"map_selection":"`+sheet+`"}`)

	// O CONTROLE: a peça entrou na memória. Sem isto, um disco vazio não
	// distingue "não gravou" de "não havia o que gravar".
	b := boardRead(f.s.tableHost().Boards().Get(context.Background(), f.sessionID, defaultTab))
	if len(b.Tokens) == 0 {
		t.Fatal("a peça não entrou no mapa — o guarda mediria o vazio")
	}
	// A PEÇA, e não a linha: a linha do tabuleiro existe desde que ele se abriu. E sem
	// sondagem, porque o comando só responde depois de gravar.
	var saved string
	if err := f.s.pools.Writes.QueryRowContext(context.Background(),
		"SELECT state FROM open_boards WHERE sessionId = ?", f.sessionID).Scan(&saved); err != nil {
		t.Fatalf("consultar o disco: %v", err)
	}
	if !strings.Contains(saved, b.Tokens[0].ID) {
		t.Error("a peça entrou no mapa e não está no disco — a mesa está vivendo só em memória")
	}
}

// A MUTAÇÃO QUE O DISCO RECUSA VOLTA RECUSADA, com a frase na cena.
//
// E a peça não anda na tela sobre um disco que não a recebeu.
//
// A recusa volta em 200 com a cena redesenhada, e não em 4xx: o Datastar
// DESCARTA o remendo de toda resposta não-2xx, e uma recusa em 400 não
// apareceria na tela. Por isso o que se afirma é a FRASE.
func TestACommandTheDiskRefusesComesBackRefused(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	f.seedOpenBoard(t, "stone")
	sheet, npc := sceneIds(t, f)
	ctx := context.Background()

	// O CONTROLE primeiro: com o disco saudável o gesto passa e a peça entra.
	// Sem esta metade, "a peça não entrou" não distingue a recusa de um pedido
	// que nunca funcionou.
	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/pecas", `{"map_selection":"`+sheet+`"}`)
	before := len(boardRead(f.s.tableHost().Boards().Get(ctx, f.sessionID, defaultTab)).Tokens)
	if before == 0 {
		t.Fatal("o controle falhou: a peça não entrou com o disco saudável")
	}

	// A SABOTAGEM é a GRAVAÇÃO falhar com a leitura de pé (`refusesBoardWrites`), e as óbvias não
	// servem: sem tabuleiro aberto não há o que gravar, e fechar o `*sql.DB` ou derrubar a tabela mata a
	// LEITURA junto — a página nem renderiza. O defeito de verdade é escrita falhando com leitura
	// funcionando, que é como ele fica invisível.
	refusesBoardWrites(t, f.s.pools.Writes)

	// O GESTO RECUSADO PÕE OUTRA PEÇA, e não a mesma ficha de novo: pôr no mapa quem já está nele não muda a aba,
	// e o gesto que não muda nada não grava — não haveria gravação para o disco recusar.
	body := f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/pecas", `{"map_selection":"`+npc+`"}`)

	if !strings.Contains(body, "open_boards") {
		t.Errorf("a gravação falhou e a cena não disse nada ao mestre.\ncorpo: %s", primeiros(body, 400))
	}
	// E A MESA NÃO MUDOU: a peça não pode ter andado sobre um disco que recusou.
	after := len(boardRead(f.s.tableHost().Boards().Get(ctx, f.sessionID, defaultTab)).Tokens)
	if after != before {
		t.Errorf("o mapa foi de %d para %d peças sobre uma gravação recusada", before, after)
	}
}

// O JOGADOR continua vendo a mesa — o controle de que a cena não quebrou.
func TestThePlayerStillSeesTheTable(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)

	body := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()

	if !strings.Contains(body, "Arcanista") {
		t.Error("o jogador não viu a própria mesa")
	}
}
