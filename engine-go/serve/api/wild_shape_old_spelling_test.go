package api

import (
	"strings"
	"testing"
)

// A FORMA ASSUMIDA ANTES DA GRAFIA ÚNICA está gravada com "perfuracao", na linha do tempo e na tabela. A ficha a mostra com a
// palavra do livro, aceita o próximo comando e deixa o druida voltar ao normal.
func TestTheSheetWithAnOldDamageSpellingStillPlays(t *testing.T) {
	f, id := wildDruid(t)
	shape := `{"wild_form":"feroz","wild_tier":"normal","wild_damage":"perfuração","wild_move":""}`
	if refusal := powerCommand(t, f, id, "forma-selvagem", shape); refusal != "" {
		t.Fatalf("a transformação foi recusada: %q", refusal)
	}
	for _, rewrite := range []string{
		`UPDATE character_wild_shape SET damageType = 'perfuracao'`,
		`UPDATE facts SET payload = replace(payload, 'perfuração', 'perfuracao') WHERE kind = 'wild-shape-taken'`,
	} {
		done, err := f.s.pools.Writes.Exec(rewrite)
		if err != nil {
			t.Fatalf("gravar a grafia antiga: %v", err)
		}
		if rows, _ := done.RowsAffected(); rows != 1 {
			t.Fatalf("%s mudou %d linhas: a grafia antiga não foi gravada", rewrite, rows)
		}
	}
	if effects := effectScreen(t, f, id); !strings.Contains(effects, "perfuração") || strings.Contains(effects, "perfuracao") {
		t.Error("a aba Efeitos devia dizer o dano da forma com a palavra do livro")
	}
	if refusal := sheetPost(t, f, id, "/vitais/pv/-1", ""); refusal != "" {
		t.Errorf("a ficha com a grafia antiga recusou o comando seguinte: %q", refusal)
	}
	if refusal := sheetPost(t, f, id, "/efeitos/forma-selvagem", ""); refusal != "" {
		t.Errorf("voltar ao normal foi recusado: %q", refusal)
	}
}
