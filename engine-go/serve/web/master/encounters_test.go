package master

import (
	"strings"
	"testing"
)

// Os guardas do CONSTRUTOR DE ENCONTROS.
//
// A conta em si é do `engine` e tem os testes dela lá, contra o livro. O que se
// prende aqui é a ÁLGEBRA DO RASCUNHO e a tradução do gesto — que é onde um
// erro apaga o encontro do mestre sem avisar.

func encontroDe(t *testing.T, rows []encounterRow) encountersView {
	t.Helper()
	return loadEncounters(partyLevelDefault, partySizeDefault, rows, "")
}

// A mesma criatura SOBE A CONTAGEM, e não vira uma segunda linha.
//
// A regra da dobra (p282) vale sobre UM grupo: quatro ogros são ND 4 + 2·log2(4) = 8. Em duas linhas de dois,
// cada uma daria ND 6 e a soma, 12: o mesmo encontro pareceria muito mais perigoso do que é. Por isso o
// caso mede o ND, e não só a contagem de linhas.
func TestTheSameCreatureRaisesTheCount(t *testing.T) {
	rows := []encounterRow{}
	for i := 0; i < 4; i++ {
		rows = addRow(rows, "ogro")
	}
	if len(rows) != 1 {
		t.Fatalf("%d linhas, quero 1 com quantidade 4", len(rows))
	}
	if rows[0].Count != 4 {
		t.Fatalf("quantidade %d, quero 4", rows[0].Count)
	}

	if got := encontroDe(t, rows).ND(); got != 8 {
		t.Errorf("quatro ogros deram ND %v, queria 8 (4 + 2·log2(4), p282)", got)
	}
}

// Um grupo de zero criaturas não é um grupo, e
// deixar a linha com 0 mostraria "ND 0" numa linha que ainda parece parte do
// encontro.
func TestTheLastOneRemovedTakesTheRow(t *testing.T) {
	rows := []encounterRow{{ID: "ogro", Count: 2}}
	rows = lessRow(rows, "ogro")
	if len(rows) != 1 || rows[0].Count != 1 {
		t.Fatalf("depois de um passo: %+v", rows)
	}
	rows = lessRow(rows, "ogro")
	if len(rows) != 0 {
		t.Errorf("a linha sobreviveu ao último passo: %+v", rows)
	}
}

// Um id velho colado numa URL renderizaria uma linha sem nome com quantidade
// viva.
func TestAnEntryThatVanishedDoesNotBecomeAnEmptyRow(t *testing.T) {
	v := encontroDe(t, []encounterRow{
		{ID: "ogro", Count: 1},
		{ID: "dragao-de-papel-machê", Count: 3},
	})
	if len(v.Rows) != 1 {
		t.Fatalf("%d linhas, quero só a que existe", len(v.Rows))
	}
	if v.Rows[0].Entry.Name == "" {
		t.Error("linha sem nome sobreviveu")
	}
}

// O ciclo inteiro: montar, copiar, colar.
//
// Ele existe porque o formato do link é escrito num lugar e lido em outro, e é
// exatamente aí que um `:` vira `-` e o encontro chega vazio do outro lado sem
// nenhum erro.
func TestTheCopiedLinkReopensTheEncounter(t *testing.T) {
	original := loadEncounters(5, 3, []encounterRow{
		{ID: "ogro", Count: 2}, {ID: "goblin-salteador", Count: 4},
	}, "")

	link := encounterAddress(original)
	_, query, found := strings.Cut(link, "?")
	if !found {
		t.Fatalf("o link não tem query: %q", link)
	}

	// A volta: o que o `?c=` carrega tem de reconstruir a mesma composição.
	var c string
	for _, par := range strings.Split(query, "&") {
		if key, value, _ := strings.Cut(par, "="); key == "c" {
			c = strings.ReplaceAll(value, "%3A", ":")
			c = strings.ReplaceAll(c, "%2C", ",")
		}
	}
	back := loadEncounters(5, 3, rowsFromURL(c), "")

	if len(back.Rows) != len(original.Rows) {
		t.Fatalf("voltaram %d linhas de %d", len(back.Rows), len(original.Rows))
	}
	if back.ND() != original.ND() {
		t.Errorf("o ND mudou na volta: %v virou %v", original.ND(), back.ND())
	}
	for i := range original.Rows {
		if back.Rows[i].Entry.ID != original.Rows[i].Entry.ID ||
			back.Rows[i].Count != original.Rows[i].Count {
			t.Errorf("linha %d voltou diferente: %+v", i, back.Rows[i])
		}
	}
}

// O link chega por chat, e um caractere a mais não pode zerar o que veio junto.
func TestACrookedLinkDoesNotCostTheWholeEncounter(t *testing.T) {
	rows := rowsFromURL("ogro:2,lixo,goblin-salteador:x,,cascavel:3")
	if len(rows) != 2 {
		t.Fatalf("%d linhas de duas boas: %+v", len(rows), rows)
	}
	if rows[0].ID != "ogro" || rows[1].ID != "cascavel" {
		t.Errorf("as linhas boas não sobreviveram: %+v", rows)
	}
}

// Nível e tamanho vêm da URL, que qualquer um edita à mão, e um nível 999
// mudaria a dificuldade sem mudar o encontro.
func TestAnAbsurdLevelAndSizeFallBackToTheDefault(t *testing.T) {
	v := loadEncounters(999, -3, nil, "")
	if v.Level != partyLevelDefault || v.Group != partySizeDefault {
		t.Errorf("nível %d e grupo %d, quero os padrões %d e %d",
			v.Level, v.Group, partyLevelDefault, partySizeDefault)
	}
}

// Sem termo a lista traz todas as criaturas, e com termo ela estreita: a conta fica à
// vista porque a lista rola na coluna dela, ou mora no diálogo.
func TestTheCreatureListNarrowsWithATerm(t *testing.T) {
	all := loadEncounters(1, 4, nil, "").Findings
	narrowed := loadEncounters(1, 4, nil, "ogro").Findings
	if len(all) != 80 {
		t.Errorf("sem termo vieram %d criaturas, quero as 80 do livro", len(all))
	}
	if len(narrowed) == 0 || len(narrowed) >= len(all) {
		t.Errorf("com termo vieram %d de %d", len(narrowed), len(all))
	}
}

// ── pelo fio ─────────────────────────────────────────────────────────────────
