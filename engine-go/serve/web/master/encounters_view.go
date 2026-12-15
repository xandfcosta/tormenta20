package master

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/serve/web/ds"

	"t20engine/domain/engine"
)

// O CONSTRUTOR DE ENCONTROS, terceira ferramenta da Mesa do Mestre.
//
// Diferente do bestiário e dos catálogos, esta cena tem ESTADO: o encontro sendo
// montado. Decisão do dono: ele vive nos SINAIS do Datastar, e um botão monta o
// link sob demanda.
//
// A alternativa era o encontro SER o endereço, e ela foi recusada por um custo
// concreto: a quantidade muda a cada clique, então cada `[+]` viraria uma
// entrada no histórico e o botão Voltar passaria a desfazer cliques em vez de
// sair da tela. Compartilhar continua existindo — só deixa de ser automático.
//
// A conta NÃO está aqui: ela é regra do livro e mora no `engine`
// (`PartyChallengeLevel`, `EncounterDifficulty`, `EncounterXP`). Esta camada resolve
// ids em verbetes e monta o que a tela lê.

// encounterRow é uma linha da composição: um verbete e quantos dele.
type encounterRow struct {
	ID    string `json:"id"`
	Count int    `json:"count"`
}

// encounterParty é a linha já resolvida, com o ND que ela vale.
type encounterParty struct {
	Entry book.Entry
	Count int
	ND    float64
}

const (
	partyLevelMin    = 1
	partyLevelMax    = 20
	partySizeMin     = 1
	partySizeMax     = 8
	creatureCountMax = 99
)

// Sem campanha por perto — a Mesa do Mestre monta encontro no vazio —, o grupo
// padrão é o do livro: quatro personagens de 1º (p282).
const (
	partyLevelDefault = 1
	partySizeDefault  = 4
)

type encountersView struct {
	Level int
	Group int
	Rows  []encounterParty
	// Term e Findings são da lista de acrescentar criatura, que reusa o filtro do
	// bestiário — o mestre que aprendeu a buscar lá não reaprende aqui.
	Term     string
	Findings []book.Entry
}

// ND do encontro é a SOMA dos grupos. O livro cala sobre composição mista,
// então somar é o padrão permissivo e o mestre confere no olho.
func (v encountersView) ND() float64 {
	total := 0.0
	for _, l := range v.Rows {
		total += l.ND
	}
	return total
}

func (v encountersView) Difficulty() engine.Difficulty {
	return engine.EncounterDifficulty(v.ND() - float64(v.Level))
}

// XPPerCharacter assume VITÓRIA: o construtor planeja o combate, e planejar
// perder não é o caso de uso. O desfecho existe na regra para quando a sessão
// registrar o resultado.
func (v encountersView) XPPerCharacter() int {
	return engine.EncounterXP(v.ND(), v.Level, v.Group, engine.Vitoria)
}

func (v encountersView) Empty() bool { return len(v.Rows) == 0 }

// CreatureCount é quantas criaturas há no encontro, somando as linhas.
func (v encountersView) CreatureCount() int {
	total := 0
	for _, l := range v.Rows {
		total += l.Count
	}
	return total
}

// CountOf é quantas daquela criatura já estão no encontro.
func (v encountersView) CountOf(id string) int {
	for _, l := range v.Rows {
		if l.Entry.ID == id {
			return l.Count
		}
	}
	return 0
}

// loadEncounters resolve as linhas em verbetes e faz as contas.
//
// Linha cujo verbete sumiu do bestiário é DESCARTADA, e não desenhada vazia:
// um id velho colado numa URL renderizaria uma linha sem nome com quantidade
// viva, que é pior que não existir.
func loadEncounters(level, group int, rows []encounterRow, search string) encountersView {
	v := encountersView{
		Level: clamp(level, partyLevelMin, partyLevelMax, partyLevelDefault),
		Group: clamp(group, partySizeMin, partySizeMax, partySizeDefault),
		Term:  search,
	}
	byID := map[string]book.Entry{}
	for _, m := range book.Creatures() {
		byID[m.ID] = m
	}
	for _, l := range rows {
		m, ok := byID[l.ID]
		if !ok {
			continue
		}
		count := clamp(l.Count, 1, creatureCountMax, 1)
		v.Rows = append(v.Rows, encounterParty{
			Entry: m,
			Count: count,
			ND:    engine.PartyChallengeLevel(m.ND, count),
		})
	}
	// A busca vazia traz todas: a lista rola na coluna dela, ou mora no diálogo, então
	// não empurra a conta para fora da tela.
	v.Findings = book.FilterCreatures(book.Creatures(), book.CreatureFilter{
		Search: search, NDMin: book.CRMin, NDMax: book.CRMax,
	})
	return v
}

// clamp prende um número na faixa; fora dela ou ausente, cai no padrão.
func clamp(v, min, max, standard int) int {
	if v < min || v > max {
		return standard
	}
	return v
}

// ── a álgebra do rascunho ────────────────────────────────────────────────────

// addRow põe uma criatura no encontro, ou SOBE a contagem se ela já está.
//
// Duas linhas do mesmo verbete calculariam cada uma o próprio ND de grupo, e a
// regra da dobra (p282) só significa alguma coisa sobre UM grupo — dois grupos
// de dois ogros valeriam menos que um grupo de quatro, que é o oposto da regra.
func addRow(rows []encounterRow, id string) []encounterRow {
	for i := range rows {
		if rows[i].ID == id {
			if rows[i].Count < creatureCountMax {
				rows[i].Count++
			}
			return rows
		}
	}
	return append(rows, encounterRow{ID: id, Count: 1})
}

// lessRow tira um da contagem, e a última unidade TIRA A LINHA: um grupo de
// zero criaturas não é um grupo, e deixar a linha com 0 mostraria "ND 0" numa
// linha que ainda parece parte do encontro.
func lessRow(rows []encounterRow, id string) []encounterRow {
	var outside []encounterRow
	for _, l := range rows {
		if l.ID != id {
			outside = append(outside, l)
			continue
		}
		if l.Count > 1 {
			l.Count--
			outside = append(outside, l)
		}
	}
	return outside
}

func removeRow(rows []encounterRow, id string) []encounterRow {
	var outside []encounterRow
	for _, l := range rows {
		if l.ID != id {
			outside = append(outside, l)
		}
	}
	return outside
}

// ── o encontro como ENDEREÇO, sob demanda ────────────────────────────────────

// encounterAddress monta o link que o botão de copiar entrega.
//
// O formato é curto de propósito — `?c=goblin:4,ogro:1` —, porque ele acaba
// colado no chat da mesa e uma URL de trezentos caracteres não sobrevive a
// quebra de linha. A ordem é a da composição, para o link reabrir a lista como
// o mestre a montou.
func encounterAddress(v encountersView) string {
	q := url.Values{}
	q.Set("nivel", strconv.Itoa(v.Level))
	q.Set("grupo", strconv.Itoa(v.Group))
	if len(v.Rows) > 0 {
		var parts []string
		for _, l := range v.Rows {
			parts = append(parts, fmt.Sprintf("%s:%d", l.Entry.ID, l.Count))
		}
		q.Set("c", strings.Join(parts, ","))
	}
	return "/mestre/encontros?" + q.Encode()
}

// rowsFromURL lê `?c=goblin:4,ogro:1`.
//
// Entrada mal formada é DESCARTADA por linha, não recusada em bloco: o link
// chega por chat e um caractere a mais não pode custar o encontro inteiro.
func rowsFromURL(raw string) []encounterRow {
	if raw == "" {
		return nil
	}
	var outside []encounterRow
	for _, part := range strings.Split(raw, ",") {
		id, count, found := strings.Cut(strings.TrimSpace(part), ":")
		if !found || id == "" {
			continue
		}
		n, err := strconv.Atoi(count)
		if err != nil || n < 1 {
			continue
		}
		outside = append(outside, encounterRow{ID: id, Count: min(n, creatureCountMax)})
	}
	return outside
}

// ── o que a cena escreve ─────────────────────────────────────────────────────

// encounterSignals: o rascunho inteiro vive aqui, e é isso que faz o clique
// não mexer no histórico.
func encounterSignals(v encountersView) string {
	rows := make([]encounterRow, 0, len(v.Rows))
	for _, l := range v.Rows {
		rows = append(rows, encounterRow{ID: l.Entry.ID, Count: l.Count})
	}
	encounter, _ := json.Marshal(rows)
	search, _ := json.Marshal(v.Term)
	return fmt.Sprintf(`{party_level: %d, party_size: %d, encounter_rows: %s, creature_search: %s, copied: false}`,
		v.Level, v.Group, encounter, search)
}

// roundedCR é o que a tela mostra: duas casas, porque o log2 da regra da
// dobra produz dízima e "ND 4.999999999999999" não é um número que se lê.
func roundedCR(nd float64) string {
	return book.CRWritten(math.Round(nd*100) / 100)
}

// difficultyTone é o tom do selo. A cor sai do TOM, nunca do rótulo: o texto é o que o
// leitor de tela anuncia, e a cor é enfeite por cima dele.
func difficultyTone(tom string) ds.SealTone {
	switch tom {
	case "calmo":
		return ds.SealGood
	case "duro":
		return ds.SealWarn
	case "mortal":
		return ds.SealDanger
	}
	return ds.SealNeutral
}

// creaturesWritten concorda em número: "1 criatura" e "6 criaturas".
func creaturesWritten(n int) string {
	if n == 1 {
		return "1 criatura"
	}
	return fmt.Sprintf("%d criaturas", n)
}

// rowWorthWritten é a meta da linha: o ND da criatura e o que o grupo dela vale. Uma
// criatura só vale o próprio ND, e dizer "vale" repetiria o número.
func rowWorthWritten(l encounterParty) string {
	written := "ND " + book.CRWritten(l.Entry.ND)
	if l.Count == 1 {
		return written
	}
	return fmt.Sprintf("%s · os %d valem ND %s", written, l.Count, roundedCR(l.ND))
}

// xpWritten com separador de milhar pt-BR: 1000 vira "1.000".
func xpWritten(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	return strings.Join(append([]string{s}, parts...), ".")
}

// stepLabel escreve o nome acessível do botão de quantidade.
func stepLabel(step, name string) string {
	if step == "mais" {
		return "Mais um " + name
	}
	return "Menos um " + name
}
