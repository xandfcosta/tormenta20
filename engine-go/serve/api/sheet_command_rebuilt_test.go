package api

import (
	"context"
	"testing"

	"t20engine/domain/sheet"
)

// O COMANDO DA FICHA DECIDE SOBRE A FICHA REFEITA, e não sobre as tabelas: a troca de postura derruba a irmã que a
// LINHA DO TEMPO diz estar em pé.
//
// A tabela é estragada de propósito — o recibo da Muralha some dela, e a linha do tempo continua com a Muralha em
// pé. Decidida pelas tabelas, a troca não acha irmã nenhuma para derrubar, e a ficha refeita fica com as duas
// posturas do mesmo grupo em pé, que é o que a p54 proíbe.
func TestTheStanceSwapDropsTheSiblingTheTimelineHasStanding(t *testing.T) {
	f, knight, _, _ := knightOnTurn(t)
	if refused := assumes(t, f, knight, "class.cavaleiro.postura-muralha-intransponivel"); refused != "" {
		t.Fatalf("assumir a Muralha: %s", refused)
	}
	if _, err := f.s.db.Exec(`DELETE FROM character_stances WHERE characterId = ?`, knight); err != nil {
		t.Fatalf("estragar a tabela: %v", err)
	}

	if refused := assumes(t, f, knight, "class.cavaleiro.postura-torre-inabalavel"); refused != "" {
		t.Fatalf("assumir a Torre: %s", refused)
	}

	rebuilt, err := sheet.LoadRebuilt(context.Background(), f.s.queries, f.s.catalogs, knight)
	if err != nil {
		t.Fatalf("refazer a ficha: %v", err)
	}
	standing := []string{}
	for _, stance := range rebuilt.Stances {
		standing = append(standing, stance.PowerID)
	}
	if len(standing) != 1 || standing[0] != "class.cavaleiro.postura-torre-inabalavel" {
		t.Errorf("a linha do tempo ficou com %v em pé; a troca tinha de derrubar a Muralha, que ela tinha em pé "+
			"— o comando decidiu pelas tabelas, e não pela ficha refeita", standing)
	}
}
