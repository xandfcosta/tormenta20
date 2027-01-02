// Command gmtables confere contra o livro as tabelas do capítulo 6 que o catálogo transcreve — a 6-2, o
// tamanho da masmorra, a Ruína, a 6-5 e a 6-7, e as que se consulta (ver `consult.go`) — e que cada uma está na página
// que a tela do Improviso cita (`book.RuinPage` e as irmãs). Confere também os parceiros da p260-261: o bônus de cada tipo, o
// limite que o motor calcula e o patamar de cada poder que dá parceiro (ver `partners.go`).
//
// As TABELAS se leem pelas PALAVRAS com posição, agrupadas pela altura: o leitor de linhas põe a coluna dos
// números inteira antes da dos nomes, e a 6-2 sairia como vinte números e depois vinte nomes. O tamanho da
// masmorra e a Ruína são PROSA, e se conferem pela frase que o livro escreve com os números do catálogo
// dentro — um número trocado no catálogo produz uma frase que o livro não tem.
//
//	go run ./cmd/audit/gmtables
package main

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/catalog/transcript"
	"t20engine/infra/bookpdf"
)

// pdfOffset: página do PDF = página do livro + 6.
const pdfOffset = 6

// As folgas da leitura por coordenada, em pontos do PDF.
const (
	// rowSlack: a linha da tabela pode começar um pouco à esquerda do cabeçalho — na 6-5 ele está em x=63
	// e a faixa "11-12" em x=62.
	rowSlack = 12.0
	// columnSlack: a palavra do castigo pode começar um pouco à esquerda do cabeçalho "Castigo" da 6-7.
	columnSlack = 5.0
)

var failures int

func fail(format string, args ...any) {
	failures++
	fmt.Printf("  FALHA "+format+"\n", args...)
}

func main() {
	pdf, err := bookpdf.Open()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ideas := auditIdeas(pdf)
	sizes := auditDungeonSizes(pdf)
	ruin := auditRuin(pdf)
	chase := auditChaseEvents(pdf)
	rewards := auditRewardsAndPunishments(pdf)
	consulted := auditNPCTiers(pdf) + auditDoors(pdf) + auditTravel(pdf) + auditSearchChallenges(pdf) + auditSearchOutcomes(pdf) + auditWeather(pdf)
	partnerTypes := auditPartnerTypesInBook(pdf)
	partnerBonuses, _, mountMetres := auditPartnerTypes(pdf)
	fmt.Printf("MONTARIAS (p%d)  %d espécies com o tamanho, %d deslocamentos e voos conferidos\n",
		mountSpeciesPage, auditMountSpecies(pdf), mountMetres)
	limits := auditPartnerLimit(pdf)
	partnerPowers := auditPartnerTiers(pdf)
	upgrades := auditCompanionUpgrades(pdf)

	fmt.Printf("\nFALHAS: %d   (medidos: %d ideias, %d tamanhos, %d faixas da Ruína, %d eventos, %d linhas de 1d6, "+
		"%d linhas das tabelas de consulta e da busca, "+
		"%d tipos de parceiro, %d bônus de parceiro, %d limites, %d poderes que dão parceiro, %d aprimoramentos)\n",
		failures, ideas, sizes, ruin, chase, rewards, consulted, partnerTypes, partnerBonuses, limits, partnerPowers, upgrades)
	if failures > 0 {
		os.Exit(1)
	}
}

// auditIdeas confere a Tabela 6-2 linha a linha. O DENOMINADOR é o d20: uma leitura que perdesse linhas
// conferiria só as que achou.
func auditIdeas(pdf *bookpdf.Book) int {
	_, rows := rowsBelow(pdf, book.DungeonIdeasPage, regexp.MustCompile(`^1d20 Masmorra$`))
	row := regexp.MustCompile(`^(\d{1,2}) (.+)$`)
	fromBook := map[int]string{}
	for _, words := range rows {
		if m := row.FindStringSubmatch(joinWords(words)); m != nil {
			fromBook[number(m[1])] = m[2]
		}
	}
	fmt.Printf("TABELA 6-2 (p%d)  livro: %d linhas · catálogo: %d\n", book.DungeonIdeasPage, len(fromBook), len(transcript.DungeonDesign.Ideas))
	if len(fromBook) != 20 {
		fail("a 6-2 rendeu %d linhas na p%d, e ela é um d20: ou a página citada está errada, ou a LEITURA", len(fromBook), book.DungeonIdeasPage)
	}
	for _, idea := range transcript.DungeonDesign.Ideas {
		label, ok := fromBook[idea.Roll]
		switch {
		case !ok:
			fail("a ideia %d está no catálogo (%q) e não no livro", idea.Roll, idea.Label)
		case label != idea.Label:
			fail("a ideia %d: o catálogo diz %q e o livro %q", idea.Roll, idea.Label, label)
		}
		delete(fromBook, idea.Roll)
	}
	for roll, label := range fromBook {
		fail("a ideia %d (%q) está no livro e não no catálogo", roll, label)
	}
	return len(transcript.DungeonDesign.Ideas)
}

// pacingPhrases é como o livro diz o ritmo de cada tamanho, pela chave que o catálogo usa.
var pacingPhrases = map[string]string{
	"parte-de-sessao":  "resolvidas como parte de uma sessão de jogo",
	"sessao-inteira":   "ocupam uma sessão inteira",
	"aventura-inteira": "são o escopo de toda uma aventura",
}

// numberWords é como o livro escreve as quantidades pequenas da masmorra.
var numberWords = map[int]string{1: "um", 2: "dois", 3: "três"}

// auditDungeonSizes confere o tamanho da masmorra (p263-264): as faixas de salas, o ritmo, os objetivos
// secundários e opcionais e a razão de salas por ameaça.
func auditDungeonSizes(pdf *bookpdf.Book) int {
	sizesPage := bookText(pdf, book.DungeonSizesPage)
	text := sizesPage + " " + bookText(pdf, book.DungeonSizesPage+1)
	byID := map[string]transcript.DungeonSize{}
	fmt.Printf("TAMANHOS (p%d)    catálogo: %d\n", book.DungeonSizesPage, len(transcript.DungeonDesign.SizeTable))
	if len(transcript.DungeonDesign.SizeTable) != 3 {
		fail("o catálogo tem %d tamanhos de masmorra, e o livro tem três: pequena, média e grande", len(transcript.DungeonDesign.SizeTable))
	}
	// O ritmo de um tamanho é a frase que vem depois da faixa dele e antes da faixa do próximo: na p263 a
	// Tabela 6-2 corta a frase da masmorra grande ao meio, então "logo depois" não serve.
	starts := make([]int, 0, len(transcript.DungeonDesign.SizeTable))
	for _, s := range transcript.DungeonDesign.SizeTable {
		byID[s.Size] = s
		rooms := fmt.Sprintf("%ss têm entre %d e %d salas", strings.ToLower(s.Label), s.MinRooms, s.MaxRooms)
		at := strings.Index(sizesPage, rooms)
		if at < 0 {
			fail("a masmorra %s: a p%d não diz %q", s.Label, book.DungeonSizesPage, rooms)
		}
		starts = append(starts, at)
	}
	for i, s := range transcript.DungeonDesign.SizeTable {
		phrase, known := pacingPhrases[s.Pacing]
		if !known {
			fail("a masmorra %s tem o ritmo %q, que o auditor não sabe como o livro escreve", s.Label, s.Pacing)
			continue
		}
		if starts[i] < 0 {
			continue
		}
		end := len(sizesPage)
		if i+1 < len(starts) && starts[i+1] > starts[i] {
			end = starts[i+1]
		}
		if !strings.Contains(sizesPage[starts[i]:end], phrase) {
			fail("a masmorra %s: o ritmo %q não é o que o livro diz depois da faixa dela", s.Label, s.Pacing)
		}
	}

	small, medium, large := byID["pequena"], byID["media"], byID["grande"]
	if small.MaxSecondaryObjectives != 0 {
		fail("a masmorra pequena tem %d objetivo(s) secundário(s), e o livro os reserva às médias e grandes", small.MaxSecondaryObjectives)
	}
	says(text, "os objetivos secundários", "Apenas Masmorras Médias e Grandes")
	says(text, "os objetivos secundários", fmt.Sprintf("médias podem ter %s objetivo secundário, enquanto masmorras grandes podem ter até %s",
		numberWords[medium.MaxSecondaryObjectives], numberWords[large.MaxSecondaryObjectives]))
	says(text, "os objetivos opcionais", fmt.Sprintf("pequenas devem ter %s objetivo opcional; masmorras médias, %s, e masmorras grandes, %s",
		numberWords[small.OptionalObjectives], numberWords[medium.OptionalObjectives], numberWords[large.OptionalObjectives]))
	says(text, "as salas por ameaça", fmt.Sprintf("uma ameaça para cada %s salas", numberWords[transcript.DungeonDesign.RoomsPerThreat]))
	return len(transcript.DungeonDesign.SizeTable)
}

// ruinPhrases é como o livro diz cada desfecho da Ruína, pela chave que o catálogo usa.
var ruinPhrases = map[string]string{
	"ameaca":           "a ruína possui apenas uma ameaça",
	"vazia":            "estará vazia",
	"ameaca-e-tesouro": "possui uma ameaça e um tesouro",
	"tesouro":          "possui apenas um tesouro",
}

// auditRuin confere as faixas do d6 da Ruína, que o livro escreve em prosa: "com um resultado 3 ou 4, …".
func auditRuin(pdf *bookpdf.Book) int {
	text := bookText(pdf, book.RuinPage)
	said := strings.Count(text, "Com um resultado")
	fmt.Printf("RUÍNA (p%d)       livro: %d faixas · catálogo: %d\n", book.RuinPage, said, len(transcript.GMTables.Ruin))
	if said != len(transcript.GMTables.Ruin) {
		fail("a p%d diz %d faixas da Ruína, e o catálogo tem %d", book.RuinPage, said, len(transcript.GMTables.Ruin))
	}
	for _, r := range transcript.GMTables.Ruin {
		phrase, known := ruinPhrases[r.Outcome]
		if !known {
			fail("a Ruína tem o desfecho %q, que o auditor não sabe como o livro escreve", r.Outcome)
			continue
		}
		faces := strconv.Itoa(r.RollMin)
		if r.RollMax != r.RollMin {
			faces += " ou " + strconv.Itoa(r.RollMax)
		}
		says(text, "a Ruína", "Com um resultado "+faces+", "+phrase)
	}
	return len(transcript.GMTables.Ruin)
}

// chaseRow é uma linha da 6-5: "7-8 Obstáculo Força CD 15 Pilha de caixotes…", ou "1-6 Nenhum — —".
var chaseRow = regexp.MustCompile(`^(\d+)-(\d+) (\S+) (?:— —|(\S+) CD (\d+) (.+))$`)

// auditChaseEvents confere a Tabela 6-5 faixa a faixa, e campo a campo.
func auditChaseEvents(pdf *bookpdf.Book) int {
	_, rows := rowsBelow(pdf, book.ChaseEventsPage, regexp.MustCompile(`^d20 Evento Teste Exemplo$`))
	var fromBook []transcript.ChaseEvent
	for _, words := range rows {
		m := chaseRow.FindStringSubmatch(joinWords(words))
		if m == nil {
			continue
		}
		event := transcript.ChaseEvent{RollMin: number(m[1]), RollMax: number(m[2]), Kind: bookpdf.Key(m[3]), Example: "—"}
		if m[4] != "" {
			test, dc := m[4], number(m[5])
			event.Test, event.DC, event.Example = &test, &dc, m[6]
		}
		fromBook = append(fromBook, event)
	}
	catalog := transcript.GMTables.ChaseEvents
	fmt.Printf("TABELA 6-5 (p%d)  livro: %d faixas · catálogo: %d\n", book.ChaseEventsPage, len(fromBook), len(catalog))
	if len(fromBook) != len(catalog) {
		fail("a 6-5 rendeu %d faixas na p%d, e o catálogo tem %d", len(fromBook), book.ChaseEventsPage, len(catalog))
	}
	for i := range min(len(fromBook), len(catalog)) {
		if b, c := chaseWritten(fromBook[i]), chaseWritten(catalog[i]); b != c {
			fail("a faixa %d da 6-5: o catálogo diz %s e o livro %s", i+1, c, b)
		}
	}
	return len(fromBook)
}

// chaseWritten escreve o evento com os ponteiros resolvidos, para a comparação e para a mensagem.
func chaseWritten(e transcript.ChaseEvent) string {
	test, dc := "—", "—"
	if e.Test != nil {
		test = *e.Test
	}
	if e.DC != nil {
		dc = strconv.Itoa(*e.DC)
	}
	return fmt.Sprintf("[%d-%d %s %s CD %s %q]", e.RollMin, e.RollMax, e.Kind, test, dc, e.Example)
}

// dieFace é o número que abre uma linha da metade d6 da 6-7.
var dieFace = regexp.MustCompile(`^[1-6]$`)

// auditRewardsAndPunishments confere a metade d6 da Tabela 6-7. A recompensa e o castigo de uma face estão
// na mesma altura, e a coluna de cada palavra se decide pelo x do cabeçalho "Castigo".
func auditRewardsAndPunishments(pdf *bookpdf.Book) int {
	header, rows := rowsBelow(pdf, book.SearchConsequencesPage, regexp.MustCompile(`^1d6 Recompensa Castigo$`))
	punishmentX := math.Inf(1)
	for _, w := range header {
		if w.Text == "Castigo" {
			punishmentX = w.X - columnSlack
		}
	}
	type faces struct{ reward, punishment string }
	fromBook := map[int]faces{}
	for _, words := range rows {
		if len(words) < 3 || !dieFace.MatchString(words[0].Text) {
			continue
		}
		var reward, punishment []bookpdf.Positioned
		for _, w := range words[1:] {
			if w.X < punishmentX {
				reward = append(reward, w)
			} else {
				punishment = append(punishment, w)
			}
		}
		fromBook[number(words[0].Text)] = faces{joinWords(reward), joinWords(punishment)}
	}
	catalog := transcript.GMTables.RewardPunishment
	fmt.Printf("TABELA 6-7 (p%d)  livro: %d faces · catálogo: %d\n", book.SearchConsequencesPage, len(fromBook), len(catalog))
	if len(fromBook) != 6 {
		fail("a metade d6 da 6-7 rendeu %d faces na p%d, e ela é um d6", len(fromBook), book.SearchConsequencesPage)
	}
	for _, r := range catalog {
		want := fromBook[r.Roll]
		reward, _ := transcript.GMTables.RewardLabels.Get(r.Reward)
		punishment, _ := transcript.GMTables.PunishmentLabels.Get(r.Punishment)
		if reward != want.reward {
			fail("a face %d da 6-7: a recompensa no catálogo é %q e no livro %q", r.Roll, reward, want.reward)
		}
		if punishment != want.punishment {
			fail("a face %d da 6-7: o castigo no catálogo é %q e no livro %q", r.Roll, punishment, want.punishment)
		}
	}
	return len(fromBook)
}

// says reprova quando o texto não traz a frase.
func says(text, what, phrase string) {
	if !strings.Contains(text, phrase) {
		fail("%s: o livro não diz %q", what, phrase)
	}
}

// bookText é a página do livro em ordem de leitura, sem a marca d'água e com a hifenização desfeita.
func bookText(pdf *bookpdf.Book, page int) string {
	return bookpdf.Collapse(bookpdf.Join(bookpdf.WithoutJunk(pdf.PageLines(page + pdfOffset))))
}

// rowsBelow são as linhas da página abaixo do cabeçalho que casa `header`, e o próprio cabeçalho, com as
// palavras na ordem do x. Só entram as palavras a partir de onde o cabeçalho começa: o texto corrido da coluna
// vizinha cai na mesma altura, e ficaria colado na linha da tabela.
func rowsBelow(pdf *bookpdf.Book, page int, header *regexp.Regexp) ([]bookpdf.Positioned, [][]bookpdf.Positioned) {
	byY := map[float64][]bookpdf.Positioned{}
	for _, w := range pdf.Words(page + pdfOffset) {
		y := math.Round(w.Y)
		byY[y] = append(byY[y], w)
	}
	ys := make([]float64, 0, len(byY))
	for y := range byY {
		ys = append(ys, y)
		sort.Slice(byY[y], func(i, j int) bool { return byY[y][i].X < byY[y][j].X })
	}
	sort.Float64s(ys)

	var head []bookpdf.Positioned
	var rows [][]bookpdf.Positioned
	for _, y := range ys {
		if head == nil {
			for start := range byY[y] {
				if header.MatchString(joinWords(byY[y][start:])) {
					head = byY[y][start:]
					break
				}
			}
			continue
		}
		var row []bookpdf.Positioned
		for _, w := range byY[y] {
			if w.X >= head[0].X-rowSlack {
				row = append(row, w)
			}
		}
		if len(row) > 0 {
			rows = append(rows, row)
		}
	}
	return head, rows
}

func joinWords(words []bookpdf.Positioned) string {
	texts := make([]string, len(words))
	for i, w := range words {
		texts[i] = w.Text
	}
	return strings.Join(texts, " ")
}

func number(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(fmt.Sprintf("o número %q do livro não é inteiro: %v", s, err))
	}
	return n
}
