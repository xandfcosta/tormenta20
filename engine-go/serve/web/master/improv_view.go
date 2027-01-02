package master

import (
	"encoding/json"
	"fmt"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/serve/web/bookui"
)

// O IMPROVISO: as tabelas do Cap 6 e o esqueleto de masmorra na hora, numa tela
// só — a ideia de masmorra em d20 é uma tabela do Cap 6, e um lugar só é um
// lugar só para procurar.
//
// O dado rola no SERVIDOR (ver `engine/improvisation.go`), e o HISTÓRICO viaja
// nos sinais: o mestre rola várias vezes seguidas, e cada rolagem não pode
// virar uma entrada no histórico do navegador.

// ── o que a tela guarda ──────────────────────────────────────────────────────

// sorteio é uma rolagem já resolvida na linha dela. O NÚMERO viaja junto porque
// o mestre quer vê-lo: "saiu 4" é parte da resposta, e sem ele a tabela vira um
// oráculo que ninguém confere.
type roll struct {
	Roll int    `json:"r"`
	Text string `json:"t"`
	// Detail é a segunda linha, quando a tabela tem uma — o teste e a CD do
	// evento de perseguição, ou se a linha é uma recompensa ou um castigo.
	Detail string `json:"d,omitempty"`
}

// O histórico guarda mais que "o último": o mestre que rola na mesma tabela
// duas vezes na cena quer COMPARAR, e guardar só o último joga a comparação
// fora no instante da segunda rolagem.
const historyDepth = 5

// improvView é a cena inteira. O campo com nome de sinal é o que a tela guarda entre um pedido e outro: a leitura e a
// escrita saem dessa marca, e campo novo é uma linha aqui. O marcado com "-" é a resposta, refeita a cada pedido.
type improvView struct {
	// Book é o endereço do PDF servido, para a página de cada tabela ser um elo. Zero
	// valor é não ter livro configurado, e aí a página sai em texto.
	Book bookui.BookAddress `json:"-"`
	// Group é o grupo aberto no módulo da mesa, e vazio na cena, que mostra todos. Ele só é lido: quem o escreve é o
	// módulo, e a resposta de uma rolagem devolveria o grupo de antes a quem trocou no meio.
	Group string     `json:"tables_group,omitempty"`
	Rolls tableRolls `json:"table_rolls"`
	// SearchSuccesses é quantos sucessos o mestre disse por último, e Reward o que eles renderam: nenhuma, uma ou duas
	// rolagens. Não é histórico, porque a busca se resolve uma vez.
	SearchSuccesses int    `json:"search_successes"`
	Reward          []roll `json:"reward_rolls"`
	// O deslocamento em metros, a distância em quilômetros e as condições do caminho; e o que o cartão responde: a
	// duração, a velocidade e os testes da marcha forçada.
	TravelSpeed      float64 `json:"travel_speed"`
	TravelDistance   float64 `json:"travel_distance"`
	DifficultTerrain bool    `json:"travel_difficult_terrain"`
	BadWeather       bool    `json:"travel_bad_weather"`
	ForcedMarch      bool    `json:"travel_forced_march"`
	Trip             string  `json:"-"`
	Pace             string  `json:"-"`
	March            string  `json:"-"`
	// Weather é o clima que o mestre escolheu, e vazio antes da escolha.
	Weather string `json:"weather"`
	// TemperatureTests é quantos testes de calor e frio já foram feitos, e TemperatureDC a CD do próximo.
	TemperatureTests int `json:"temperature_tests"`
	TemperatureDC    int `json:"-"`
	// A masmorra não é sorteio: é uma conta sobre o número de salas.
	Rooms   int               `json:"rooms"`
	Size    *book.DungeonSize `json:"-"`
	Threats int               `json:"-"`
	// OverCeiling diz que o número de salas passou do maior tamanho do livro.
	// Não é erro: é o livro recomendando parar, e a tela diz isso em vez de
	// esconder o campo.
	OverCeiling bool `json:"-"`
}

const (
	roomsMin     = 1
	roomsMax     = 200
	roomsDefault = 6
	// O teto só barra o número que ninguém quis digitar.
	temperatureTestsMax = 1000
)

// freshImprov é a cena de quem ainda não rolou nem digitou nada.
func freshImprov() improvView {
	return improvView{Rooms: roomsDefault, SearchSuccesses: noSearchYet, TravelSpeed: travelSpeedDefault, TravelDistance: travelDistanceDefault}
}

// loadImprov monta a cena a partir dos históricos que vieram nos sinais.
func loadImprov(v improvView) improvView {
	_, dungeon := book.ImprovTables()
	v.Rooms = clamp(v.Rooms, roomsMin, roomsMax, roomsDefault)

	for i := range dungeon.SizeTable {
		t := dungeon.SizeTable[i]
		if v.Rooms >= t.MinRooms && v.Rooms <= t.MaxRooms {
			v.Size = &t
			break
		}
	}
	v.OverCeiling = v.Size == nil
	v = answerTrip(v)
	v.TemperatureTests = clamp(v.TemperatureTests, 0, temperatureTestsMax, 0)
	v.TemperatureDC = engine.TemperatureDC(v.TemperatureTests)
	if n, err := engine.PlannedThreats(v.Rooms, dungeon.RoomsPerThreat); err == nil {
		v.Threats = n
	}
	return v
}

// empilha põe o sorteio novo na frente e corta o excesso.
func push(history []roll, next roll) []roll {
	outside := append([]roll{next}, history...)
	if len(outside) > historyDepth {
		outside = outside[:historyDepth]
	}
	return outside
}

// ── as rolagens ────────────────────────────────────────────────────────

// rollRuin: a Ruína, d6, p269.
func rollRuin() (roll, error) {
	t, _ := book.ImprovTables()
	d, err := engine.RollDie(6)
	if err != nil {
		return roll{}, err
	}
	row, err := engine.RowForRoll(t.Ruin, d.Value, "ruina")
	if err != nil {
		return roll{}, err
	}
	return roll{Roll: d.Value, Text: row.Label}, nil
}

// rollChase: Tabela 6-5, d20, p274.
//
// O TIPO é a manchete, e não o exemplo. A primeira pergunta numa perseguição é
// "isto atrapalha ou ajuda?", e é o `kind` que responde. Trocar os dois perde o
// tipo inteiro na faixa "nenhum evento", onde o exemplo do livro é um travessão
// — a rolagem sai como "4 —".
//
// A CD e o exemplo entram no DETALHE: o mestre no meio da cena quer o número
// contra o qual rolar e uma frase para narrar, e os dois estão no dado.
//
// O `nil` do teste é significativo: na faixa 1-6 não há o que rolar, e um
// "CD 0" diria que existe um teste trivial em vez de nenhum.
func rollChase() (roll, error) {
	t, _ := book.ImprovTables()
	d, err := engine.RollDie(20)
	if err != nil {
		return roll{}, err
	}
	row, err := engine.RowForRoll(t.ChaseEvents, d.Value, "chaseEvents")
	if err != nil {
		return roll{}, err
	}
	s := roll{Roll: d.Value, Text: eventName(row.Kind)}
	var parts []string
	if row.Test != nil && row.DC != nil {
		parts = append(parts, fmt.Sprintf("%s (CD %d)", *row.Test, *row.DC))
	}
	// O travessão é como o livro escreve "não há exemplo", e repeti-lo na tela
	// só ocuparia a linha com um traço.
	if row.Example != "" && row.Example != "—" {
		parts = append(parts, row.Example)
	}
	s.Detail = strings.Join(parts, " · ")
	return s, nil
}

// Os tipos de evento de perseguição, como se lê. O dado vem em caixa baixa e
// sem acento, e mostrar o valor CRU ("obstaculo") obrigaria a olhar a tabela ao
// lado — mesma decisão do `book.ConditionName`.
var eventLabel = book.TableLabels{
	{Key: "nenhum", Value: "Nenhum evento"},
	{Key: "obstaculo", Value: "Obstáculo"},
	{Key: "atalho", Value: "Atalho"},
}

func eventName(k string) string { return labelOrRaw(eventLabel, k) }

// rollIdea: Tabela 6-2, d20, p263.
func rollIdea() (roll, error) {
	_, m := book.ImprovTables()
	d, err := engine.RollDie(20)
	if err != nil {
		return roll{}, err
	}
	row, err := engine.RowForRoll(m.Ideas, d.Value, "ideias de masmorra")
	if err != nil {
		return roll{}, err
	}
	return roll{Roll: d.Value, Text: row.Label}, nil
}

// rollChaosCard: o Baralho do Caos, 1d%, p347.
//
// É a única tabela desta cena que não é do Capítulo 6 — ela é a regra própria de
// um ARTEFATO (ALE-455). Ela está aqui porque o livro manda rolar 1d% numa
// tabela de 22 faixas, uma por carta, e achar a faixa à mão é exatamente o
// atrito que esta cena existe para remover.
//
// A CARTA é a manchete e o EFEITO é o detalhe, pela mesma razão da perseguição:
// a primeira pergunta do mestre é "qual carta saiu?", porque é o nome dela que
// a mesa reconhece. O efeito é o parágrafo do livro, inteiro — metade das
// cartas muda a ficha para sempre, e um resumo de cinco palavras mandaria o
// mestre abrir o livro no meio da cena, que é o oposto do que a cena faz.
func rollChaosCard() (roll, error) {
	t, _ := book.ImprovTables()
	d, err := engine.RollDie(100)
	if err != nil {
		return roll{}, err
	}
	row, err := engine.RowForRoll(t.ChaosDeck, d.Value, "chaosDeck")
	if err != nil {
		return roll{}, err
	}
	return roll{Roll: d.Value, Text: row.Card, Detail: row.Effect}, nil
}

func labelOrRaw(board book.TableLabels, key string) string {
	if r, ok := board.Get(key); ok {
		return r
	}
	return key
}

// ── a escrita da masmorra ────────────────────────────────────────────────────

var pacingLabel = book.TableLabels{
	{Key: "parte-de-sessao", Value: "Parte de uma sessão"},
	{Key: "sessao-inteira", Value: "Sessão inteira"},
	{Key: "aventura-inteira", Value: "Aventura inteira"},
}

func pacingName(p string) string { return labelOrRaw(pacingLabel, p) }

// improvSignals são os sinais que a cena escreve. Nada mais: o que se vê chega desenhado.
func improvSignals(v improvView) string {
	v.Group = ""
	// Toda tabela vai, a vazia também: o remendo de sinal não apaga o que não veio, e o histórico limpo voltaria.
	histories := make(tableRolls, len(improvTables))
	for _, t := range improvTables {
		histories[t.Signal] = listed(v.Rolls.of(t))
	}
	v.Rolls, v.Reward = histories, listed(v.Reward)
	written, err := json.Marshal(v)
	if err != nil {
		// Só um número infinito chega aqui, e o pedido não traz nenhum: o JSON não o escreve.
		return "{}"
	}
	return string(written)
}

// listed troca a lista nula pela vazia, que no JSON são coisas diferentes: `null` apagaria o sinal.
func listed(rolls []roll) []roll {
	if rolls == nil {
		return []roll{}
	}
	return rolls
}
