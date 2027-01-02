package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
	"t20engine/infra/bookpdf"
)

// AS TABELAS QUE O MESTRE CONSULTA e as da busca: a 6-1, a 6-3, a 6-4, a 6-6 e a metade dos sucessos da 6-7. Cada uma
// se lê da página que a tela cita, e se compara linha a linha, na ordem do livro.

// compareRows reprova cada linha que diverge, e a leitura que não achou o que o catálogo tem. As linhas vêm escritas
// para a mensagem dizer as duas.
func compareRows(table string, page int, fromBook, catalog []string) int {
	fmt.Printf("%s (p%d)  livro: %d linhas · catálogo: %d\n", table, page, len(fromBook), len(catalog))
	if len(fromBook) != len(catalog) {
		fail("a %s rendeu %d linhas na p%d, e o catálogo tem %d", table, len(fromBook), page, len(catalog))
	}
	for i := range min(len(fromBook), len(catalog)) {
		if fromBook[i] != catalog[i] {
			fail("a linha %d da %s: o catálogo diz %q e o livro %q", i+1, table, catalog[i], fromBook[i])
		}
	}
	return len(fromBook)
}

// bookRows são as linhas abaixo de `header` que casam `row`, já em grupos. Só valem as que começam na coluna do
// cabeçalho: a 6-6 e a 6-7 dividem a mesma altura da página.
func bookRows(pdf *bookpdf.Book, page int, header, row string, slack float64) [][]string {
	head, lines := rowsBelow(pdf, page, regexp.MustCompile(header))
	pattern := regexp.MustCompile(row)
	var found [][]string
	for _, words := range lines {
		if math.Abs(words[0].X-head[0].X) > slack {
			continue
		}
		if m := pattern.FindStringSubmatch(joinWords(words)); m != nil {
			found = append(found, m)
		}
	}
	return found
}

// centredSlack: as células da 6-4 e da 6-7 são CENTRADAS debaixo do cabeçalho, e começam mais à direita que ele.
const centredSlack = 40.0

// npcRow abre uma linha da 6-1; os exemplos dela acabam na linha de baixo, em "…)".
var (
	npcRow     = regexp.MustCompile(`^(\S+) \((?:exemplo: )?(.+) \+(\d+) \+(\d+)$`)
	npcRowTail = regexp.MustCompile(`^(.+)\.\.\.\)$`)
)

func auditNPCTiers(pdf *bookpdf.Book) int {
	_, lines := rowsBelow(pdf, book.NPCTiersPage, regexp.MustCompile(`^Patamar Forte Fraca$`))
	var fromBook, catalog []string
	for i, words := range lines {
		m := npcRow.FindStringSubmatch(joinWords(words))
		if m == nil || i+1 == len(lines) {
			continue
		}
		tail := npcRowTail.FindStringSubmatch(joinWords(lines[i+1]))
		if tail == nil {
			fail("a 6-1: os exemplos de %s não acabam na linha de baixo", m[1])
			continue
		}
		fromBook = append(fromBook, fmt.Sprintf("%s (%s %s) +%s +%s", m[1], m[2], tail[1], m[3], m[4]))
	}
	for _, t := range transcript.GMTables.NPCTiers {
		catalog = append(catalog, fmt.Sprintf("%s (%s) +%d +%d", t.Name, t.Examples, t.StrongSkill, t.WeakSkill))
	}
	return compareRows("TABELA 6-1", book.NPCTiersPage, fromBook, catalog)
}

func auditDoors(pdf *bookpdf.Book) int {
	var fromBook, catalog []string
	for _, m := range bookRows(pdf, book.DoorsPage, `^Tipo de Porta RD PV CD$`, `^(\D+) (\d+) (\d+) (\d+)$`, rowSlack) {
		fromBook = append(fromBook, strings.Join(m[1:], " "))
	}
	for _, d := range transcript.GMTables.Doors {
		catalog = append(catalog, fmt.Sprintf("%s %d %d %d", d.Name, d.DamageReduction, d.HitPoints, d.BreakDC))
	}
	return compareRows("TABELA 6-3", book.DoorsPage, fromBook, catalog)
}

// auditTravel confere a CONTA: o catálogo só guarda os deslocamentos, e as duas colunas de quilômetros saem do motor.
func auditTravel(pdf *bookpdf.Book) int {
	var fromBook, catalog []string
	for _, m := range bookRows(pdf, book.TravelPage, `^Deslocamento por hora por dia`, `^([\d,]+)m ([\d,]+)km ([\d,]+)km`, centredSlack) {
		fromBook = append(fromBook, strings.Join(m[1:], " "))
	}
	written := func(n float64) string {
		return strings.Replace(strconv.FormatFloat(n, 'f', -1, 64), ".", ",", 1)
	}
	for _, speed := range transcript.GMTables.TravelSpeeds {
		pace := engine.TravelPaceAt(speed)
		catalog = append(catalog, written(speed)+" "+written(pace.KmPerHour)+" "+written(pace.KmPerDay))
	}
	return compareRows("TABELA 6-4", book.TravelPage, fromBook, catalog)
}

func auditSearchChallenges(pdf *bookpdf.Book) int {
	var fromBook, catalog []string
	for _, m := range bookRows(pdf, book.SearchChallengesPage, `^2d12 Perícia Exemplo$`, `^(\d+) (\S+) (.+)$`, rowSlack) {
		fromBook = append(fromBook, strings.Join(m[1:], " "))
	}
	for _, c := range transcript.GMTables.SearchChallenges {
		catalog = append(catalog, fmt.Sprintf("%d %s %s", c.Roll, c.Skill, c.Example))
	}
	return compareRows("TABELA 6-6", book.SearchChallengesPage, fromBook, catalog)
}

func auditSearchOutcomes(pdf *bookpdf.Book) int {
	var fromBook, catalog []string
	for _, m := range bookRows(pdf, book.SearchConsequencesPage, `^Sucessos Consequência$`, `^(\d) (\d recompensas?|\d castigos?|Nenhuma)$`, centredSlack) {
		fromBook = append(fromBook, m[1]+" "+strings.TrimSuffix(m[2], "s"))
	}
	for _, o := range transcript.GMTables.SearchOutcomes {
		consequence := "Nenhuma"
		if o.Rewards > 0 {
			consequence = fmt.Sprintf("%d recompensa", o.Rewards)
		}
		if o.Punishments > 0 {
			consequence = fmt.Sprintf("%d castigo", o.Punishments)
		}
		catalog = append(catalog, fmt.Sprintf("%d %s", o.Successes, consequence))
	}
	return compareRows("TABELA 6-7, os sucessos", book.SearchConsequencesPage, fromBook, catalog)
}
