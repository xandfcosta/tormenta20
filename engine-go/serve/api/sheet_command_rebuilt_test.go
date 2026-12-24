package api

import (
	"context"
	"strings"
	"t20engine/app/character"
	"testing"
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
	if _, err := f.s.pools.Writes.Exec(`DELETE FROM character_stances WHERE characterId = ?`, knight); err != nil {
		t.Fatalf("estragar a tabela: %v", err)
	}

	if refused := assumes(t, f, knight, "class.cavaleiro.postura-torre-inabalavel"); refused != "" {
		t.Fatalf("assumir a Torre: %s", refused)
	}

	rebuilt, err := character.LoadRebuiltSheet(context.Background(), f.s.fixtureWrites(), f.s.catalogs, knight)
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

// A CONCESSÃO QUE FALHA DESFAZ A ENTRADA INTEIRA: o comando é um gesto, e um gesto é um commit. A Alma de Bronze
// (p41) falha ao gravar — um gatilho do banco recusa o efeito dela —, e a Fúria não pode ficar em pé com o PM
// cobrado e sem a reserva que ela concede.
//
// CONTROLE: sem o gatilho, a mesma entrada sobe com a reserva — é o `TestTheStanceGrantComesAndGoesWithIt`.
func TestAFailedStanceGrantUndoesTheWholeEntry(t *testing.T) {
	f, id := barbaro(t, 5)
	choiceCom(t, f, id, `["class.barbaro.alma-de-bronze"]`, `[]`)
	if _, err := f.s.pools.Writes.Exec(`CREATE TRIGGER refuse_bronze_soul BEFORE INSERT ON active_effects
		WHEN NEW.catalogId = 'class.barbaro.alma-de-bronze'
		BEGIN SELECT RAISE(ABORT, 'a reserva da Alma de Bronze não grava'); END`); err != nil {
		t.Fatalf("armar a falha: %v", err)
	}
	before := pm(t, f, id)

	refusal := powerCommand(t, f, id, "postura/class.barbaro.furia/entra", `{"stance_degrees":0}`)
	if !strings.Contains(refusal, "Alma de Bronze não grava") {
		t.Errorf("a entrada tinha de recusar com a falha da concessão, e respondeu %q", refusal)
	}
	if after := pm(t, f, id); after != before {
		t.Errorf("o PM foi de %d para %d: a cobrança sobreviveu à concessão que falhou", before, after)
	}
	rebuilt, err := character.LoadRebuiltSheet(context.Background(), f.s.fixtureWrites(), f.s.catalogs, id)
	if err != nil {
		t.Fatalf("refazer a ficha: %v", err)
	}
	if len(rebuilt.Stances) != 0 {
		t.Errorf("a Fúria ficou em pé na linha do tempo (%+v) com a concessão dela desfeita", rebuilt.Stances)
	}
}
