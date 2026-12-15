package table

import (
	"fmt"
	"net/http"
	"strings"

	"t20engine/app"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/serve/web/ui"
)

// A RÉGUA e o GABARITO da mesa: "dá para acertar daqui?" e "se eu soltar aqui,
// quem pega?".
//
// As duas NÃO MUTAM NADA, e é essa a diferença que desenha estes dois caminhos.
// A resposta é do tamanho de dois SINAIS, e não das regiões que o `respondGm`
// reescreve: uma medição que remendasse o mapa trocaria a peça debaixo do dedo
// de quem está arrastando.
//
// E é por isso que a régua NÃO é estado do tabuleiro, ao contrário do movimento
// proposto: o provisório é estado porque a mesa inteira decide sobre ele; a
// régua de um jogador não é assunto de ninguém.
//
// A CONTA é do motor Go — `engine.Measure` e `engine.AreaSquares`. O que vem do
// navegador são os cliques; o que volta é o desenho e a frase, e nenhuma das
// duas é recalculada na tela.

func (s Scene) RulerRoutes(r chi.Router) {
	base := sessionPattern + "/tabuleiro"
	r.Post(base+"/regua", s.handleRulerTable)
	r.Post(base+"/gabarito", s.handleTemplateTable)
}

// handleRulerTable devolve a leitura de CADA PERNA e o total da polilinha.
//
// As paradas chegam nos SINAIS e não no caminho: o número delas é variável, e um
// caminho com número variável de segmentos seria uma rota que muda de forma.
func (s Scene) handleRulerTable(w http.ResponseWriter, r *http.Request) {
	if _, _, _, ok := s.whoMeasuresTheTable(w, r); !ok {
		return
	}
	stops, err := rulerStops(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeSignals(w, r, polylineReading(stops))
}

// stopsMax é o teto da polilinha.
//
// Doze paradas são onze pernas, e onze é mais do que qualquer movimento de um
// turno precisa contornar. O teto não é zelo com memória: é o tamanho da RESERVA
// de rótulos que o `.templ` desenha, e os dois números têm de ser o mesmo — um
// rótulo sem nó é um número que ninguém vê.
const stopsMax = 12

// rulerStops lê as paradas dos sinais, com a MIRA no fim.
//
// A mira — o quadrado sob o ponteiro — entra como se fosse a última parada, e é
// isso que faz a perna viva ter medida antes de alguém clicar. Ela só entra
// enquanto a régua está MEDINDO: congelada, o ponteiro passeia e a medida fica.
func rulerStops(r *http.Request) ([]engine.Square, error) {
	var signals struct {
		Points [][]int `json:"ruler_points"`
		MiraX  int     `json:"ruler_aim_x"`
		MiraY  int     `json:"ruler_aim_y"`
		Phase  int     `json:"ruler_phase"`
	}
	if err := datastar.ReadSignals(r, &signals); err != nil {
		return nil, fmt.Errorf("as paradas da régua não vieram: %w", err)
	}
	stops := make([]engine.Square, 0, len(signals.Points)+1)
	for _, p := range signals.Points {
		if len(p) != 2 {
			return nil, fmt.Errorf("parada %v não é um par de números", p)
		}
		stops = append(stops, engine.Square{X: p[0], Y: p[1]})
	}
	if signals.Phase == reguaMedindo {
		stops = append(stops, engine.Square{X: signals.MiraX, Y: signals.MiraY})
	}
	if len(stops) > stopsMax {
		return nil, fmt.Errorf("a régua tem %d paradas e o teto é %d", len(stops), stopsMax)
	}
	return stops, nil
}

// polylineReading escreve o rótulo de cada perna e a frase do TOTAL.
//
// Por que o rótulo da perna NÃO diz a faixa: faixa é sobre ALCANCE (p224), e
// alcance é linha reta — a perna de um caminho não é o alcance de nada. Dizer
// "alcance curto" sobre a segunda perna de um contorno seria uma resposta certa
// para uma pergunta que ninguém fez.
//
// E por que o TOTAL diz: com DUAS paradas a polilinha é uma reta, que é
// exatamente a régua de sempre, e a mesa pergunta "dá para acertar daqui?". Com
// mais paradas o total é o custo do CAMINHO, e a faixa continua sendo a leitura
// certa do número — só que da pergunta "cabe no meu deslocamento?".
func polylineReading(stops []engine.Square) ui.SignalPatch {
	labels := make([]string, 0, stopsMax)
	total := 0
	for i := 1; i < len(stops); i++ {
		leg := engine.Measure(stops[i-1], stops[i])
		total += leg.Squares
		labels = append(labels, metersLeg(leg))
	}
	if len(stops) < 2 {
		return ui.SignalPatch{}.List("ruler_labels", labels).Text("ruler_text", emptyRulerHint).
			Text("ruler_distance", emptyRulerHint).Text("ruler_band", "")
	}
	m := engine.Measurement{
		Squares: total,
		Metres:  float64(total) * engine.SquareMetres,
		Band:    engine.BandFor(total),
	}
	// A FRASE INTEIRA é a da régua do mestre; as duas partes são a da sessão do
	// jogador, que escreve a faixa embaixo da distância (`tabuleiro.html`).
	return ui.SignalPatch{}.
		List("ruler_labels", labels).
		Text("ruler_text", rulerReading(m)).
		Text("ruler_distance", rulerDistance(m)).
		Text("ruler_band", rulerBand(m))
}

// rulerReading escreve a medida em QUADRADOS, em metros e na faixa do livro.
//
// Quadrado é a unidade da regra (p236) e metro é a unidade da conversa na mesa —
// dizer só um dos dois manda alguém converter de cabeça no meio do turno.
//
// @example rulerReading(engine.Measure(a, b)) // "3 quadrados (4,5m) · alcance curto"
func rulerReading(m engine.Measurement) string {
	return rulerDistance(m) + " · " + rulerBand(m)
}

// rulerDistance é a distância em quadrados e em metros: "3 quadrados (4,5m)".
func rulerDistance(m engine.Measurement) string {
	return fmt.Sprintf("%d %s (%sm)", m.Squares, quadradosEmPortugues(m.Squares), meters(m.Metres))
}

// rulerBand é a faixa do livro (p224): "alcance curto", ou "além do alcance
// longo", que não é uma faixa com nome.
func rulerBand(m engine.Measurement) string {
	if m.Band == engine.RangeBeyond {
		return "além do alcance longo"
	}
	return "alcance " + string(m.Band)
}

// metersLeg é o rótulo que pousa sobre a linha entre duas paradas (pedido
// do dono).
//
// METRO e não quadrado, ao contrário da frase do total: sobre a linha cabe UMA
// unidade, e a que a mesa fala em voz alta é o metro — "ele está a nove metros"
// é a frase do turno, e "seis quadrados" obriga a converter de cabeça. A frase
// do total continua trazendo as duas, porque lá cabe.
//
// A PERNA DE ZERO devolve VAZIO, e é o que apaga o rótulo: o instante logo depois
// de um clique tem a mira em cima da parada que acabou de nascer, e um "0,0m"
// piscando sob o dedo é ruído sobre o gesto que a pessoa está fazendo.
func metersLeg(m engine.Measurement) string {
	if m.Squares == 0 {
		return ""
	}
	return meters(m.Metres) + "m"
}

// emptyRulerHint é o que a barra diz com uma ponta só posta.
//
// Uma ponta não é distância nenhuma, e uma frase em branco ali faria a régua
// parecer quebrada justamente no instante em que ela acabou de começar.
const emptyRulerHint = "Clique para acrescentar paradas · duplo clique fecha · botão direito apaga"

// handleTemplateTable desenha o gabarito e diz QUEM está dentro.
//
// A lista de nomes é o que ela tem de maior, e não o desenho: o desenho mostra
// onde, mas é o nome que resolve a dúvida e é o nome que a mesa fala em voz alta.
func (s Scene) handleTemplateTable(w http.ResponseWriter, r *http.Request) {
	role, sessionID, boardID, ok := s.whoMeasuresTheTable(w, r)
	if !ok {
		return
	}
	requested, origin, mira, err := pointsFromBody(r)
	if err != nil {
		http.Error(w, "a origem e a mira do gabarito precisam ser dois pares de números", http.StatusBadRequest)
		return
	}
	kind, err := urlTemplate(requested.Shape)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	area := engine.Area{
		Kind:      kind,
		Size:      templateSize(requested.Size),
		Direction: templateDirection(origin, mira),
	}
	// A mira AINDA NÃO FOI DADA quando ela é a própria origem: o cone e a linha
	// precisam apontar para algum lado, e desenhá-los para um lado escolhido pelo
	// servidor seria inventar a decisão que falta.
	if pointsTemplate(kind) && mira == origin {
		writeSignals(w, r, ui.SignalPatch{}.Text("template_path", "").Text("template_text", "Clique de novo para apontar."))
		return
	}
	squares := engine.AreaSquares(origin, area)
	// O tabuleiro passa pelo MESMO gargalo por papel do resto da Mesa: quem
	// pergunta quem o cone pega não pode descobrir por aí a peça que a cortina e
	// o `Hidden` escondem dele.
	onBoard, err := s.deps.Boards().Get(r.Context(), sessionID, boardID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	b := board.BoardForRole(role, onBoard)
	writeSignals(w, r, ui.SignalPatch{}.
		Text("template_path", squaresPath(squares)).
		Text("template_text", takesTemplateWho(b, squares)))
}

// whoMeasuresTheTable é a mesma leitura de acesso dos comandos, sem o papel de
// mestre.
//
// Medir é de TODO MUNDO — "dá para acertar daqui?" é pergunta de quem ataca —, e
// a trava que sobra é a de sempre: quem não está na mesa não mede a cena dela.
//
// Devolve a ABA junto com o papel porque medir é sempre sobre UMA cena: a régua
// que perguntasse "o tabuleiro da sessão" mediria a distância na taverna para
// quem está olhando a cripta, e o número sairia certo sobre o mapa errado — sem
// nada na tela dizendo que ele é de outro lugar.
func (s Scene) whoMeasuresTheTable(w http.ResponseWriter, r *http.Request) (role string, sessionID int64, boardID string, ok bool) {
	campaignID, sessionID, ok := tableParams(w, r)
	if !ok {
		return "", 0, "", false
	}
	userID := s.deps.CurrentUserID(r)
	_, role, err := s.access.Session(r.Context(), app.Caller{ID: userID}, campaignID, sessionID)
	status := statusOf(err)
	if err != nil {
		http.Error(w, err.Error(), status)
		return "", 0, "", false
	}
	aba, err := s.chosenTabOf(r.Context(), sessionID, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return "", 0, "", false
	}
	return role, sessionID, aba, true
}

// writeSignals responde SÓ com sinais, e é o que separa medir de comandar.
//
// O `respondGm` reescreve as regiões porque responde a uma MUTAÇÃO, e quem
// clicou precisa ver a cena nova. Aqui não há cena nova: a resposta são duas
// cordas, e mandar o mapa junto seria remendar o nó que a pessoa está usando
// para medir.
func writeSignals(w http.ResponseWriter, r *http.Request, signals ui.SignalPatch) {
	sse := datastar.NewSSE(w, r)
	_ = sse.MarshalAndPatchSignals(signals)
}

// squaresPath vira UM `<path>` e não um nó por quadrado.
//
// Não é economia de bytes: é o que faz o desenho caber num SINAL. Um nó por
// casa teria de ser HTML remendado DENTRO da região do mapa, e o próximo quadro
// do stream — que não sabe do gabarito de ninguém — apagaria o desenho sem erro
// nenhum. Com um `d` só, o gabarito mora num sinal, e sinal sobrevive ao remendo.
//
// As coordenadas são as do PLANO, com sinal; quem tira a quina da moldura é o
// `transform` do grupo, que o servidor redesenha quando a moldura cresce.
//
// @example squaresPath([]engine.Square{{X: -1, Y: 2}}) // "M -1 2 h 1 v 1 h -1 Z"
func squaresPath(squares []engine.Square) string {
	if len(squares) == 0 {
		return ""
	}
	var b strings.Builder
	for i, q := range squares {
		if i > 0 {
			b.WriteString(" ")
		}
		fmt.Fprintf(&b, "M %d %d h 1 v 1 h -1 Z", q.X, q.Y)
	}
	return b.String()
}

// takesTemplateWho cruza a área com as peças da cena.
//
// A peça entra se QUALQUER quadrado do corpo dela cair na área — uma Colossal
// ocupa 6×6 (p107), e exigir que ela caiba inteira deixaria o dragão de fora do
// próprio incêndio.
func takesTemplateWho(b *board.BoardState, squares []engine.Square) string {
	if len(squares) == 0 {
		return "Clique numa casa para pôr o gabarito."
	}
	inside := map[engine.Square]bool{}
	for _, q := range squares {
		inside[q] = true
	}
	var names []string
	if b != nil {
		for i := range b.Tokens {
			if t := &b.Tokens[i]; tokenTakes(inside, t) {
				names = append(names, t.Label)
			}
		}
	}
	if len(names) == 0 {
		return "Ninguém dentro."
	}
	return fmt.Sprintf("Pega %s: %s", ui.TokenCount(len(names)), strings.Join(names, ", "))
}

func tokenTakes(inside map[engine.Square]bool, t *board.BoardToken) bool {
	side := t.Footprint
	if side < 1 {
		side = 1
	}
	for dx := 0; dx < side; dx++ {
		for dy := 0; dy < side; dy++ {
			if inside[engine.Square{X: t.X + dx, Y: t.Y + dy}] {
				return true
			}
		}
	}
	return false
}

// templateDirection é o passo unitário do segundo clique, com ZONA MORTA.
//
// Um clique quase em linha vira ortogonal e um clique perto de 45° vira
// diagonal, porque o livro desenha o cone nessas duas formas e não numa terceira
// (p225): sem a zona morta, um pixel de diferença no clique trocaria a forma
// inteira do gabarito debaixo do dedo.
//
// Isto é decisão de TELA e não regra do livro — o que o livro dá é a figura, e
// ela é transcrita em `engine.AreaSquares`. O que mora aqui é o arredondamento
// do gesto, e por isso ele fica no caminho HTTP e não no motor.
func templateDirection(origin, mira engine.Square) engine.Square {
	dx, dy := mira.X-origin.X, mira.Y-origin.Y
	if dx == 0 && dy == 0 {
		return engine.Square{X: 1}
	}
	if moduloDe(dx) > 2*moduloDe(dy) {
		return engine.Square{X: direction(dx)}
	}
	if moduloDe(dy) > 2*moduloDe(dx) {
		return engine.Square{Y: direction(dy)}
	}
	return engine.Square{X: orDirection(dx), Y: orDirection(dy)}
}

func moduloDe(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func direction(n int) int {
	if n < 0 {
		return -1
	}
	if n > 0 {
		return 1
	}
	return 0
}

// orDirection nunca devolve zero: uma diagonal com um eixo parado não é diagonal,
// e um passo (0,0) faria o cone nascer sem direção nenhuma.
func orDirection(n int) int {
	if s := direction(n); s != 0 {
		return s
	}
	return 1
}

// pointsTemplate diz quais formas precisam de um segundo clique. A esfera vai
// para todos os lados e o quadrado não aponta para lugar nenhum (p225).
func pointsTemplate(k engine.AreaKind) bool {
	return k == engine.AreaCone || k == engine.AreaLine
}

// shapeStartsAtIntersection diz onde a ORIGEM da forma pousa, e isso é REGRA do
// livro e não escolha de tela (p225, conferido no PDF p231):
//
//	"Esfera. Surge na INTERSEÇÃO DE QUATRO QUADRADOS, estendendo-se em todas as
//	 direções até o limite de seu raio."
//	"Quadrado. Surge NO QUADRADO ou quadrados escolhidos, afetando o piso."
//	"Cone/Linha. Surge ADJACENTE A VOCÊ e se afasta de você…"
//
// Não há escolha de "esfera centralizada": ela é SEMPRE da interseção. O
// `engine.sphereSquares` recebe a origem como CANTO, e a tela tem de mandar o
// canto — mandar o quadrado do `floor` do clique e desenhar o pingo no centro
// dele põe meio quadrado entre onde a pessoa clicou e onde a bola caiu.
func shapeStartsAtIntersection(k engine.AreaKind) bool {
	return k == engine.AreaSphere
}

// urlTemplate recusa forma que o livro não tem, e a mensagem diz o valor
// recebido e a lista do que existe.
func urlTemplate(raw string) (engine.AreaKind, error) {
	switch k := engine.AreaKind(raw); k {
	case engine.AreaSphere, engine.AreaCone, engine.AreaLine, engine.AreaSquare:
		return k, nil
	default:
		return "", fmt.Errorf("gabarito %q não existe; são esfera, cone, linha e quadrado (p225)", raw)
	}
}

// templateSize trava a caixa de digitação em vez de recusar.
//
// Zero e negativo não desenham nada, e a recusa cairia numa frase enquanto a
// pessoa ainda está digitando o número — 60 quadrados é o alcance longo do livro
// (p224), que é o maior gabarito que cabe numa mesa.
func templateSize(raw string) int {
	n, err := intDoCaminho(raw)
	if err != nil || n < 1 {
		return 1
	}
	if n > engine.LongRangeSquares {
		return engine.LongRangeSquares
	}
	return n
}

// meters escreve o metro com VÍRGULA, que é como o livro e a mesa o leem.
func meters(m float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", m), ".", ",", 1)
}

func quadradosEmPortugues(n int) string {
	if n == 1 {
		return "quadrado"
	}
	return "quadrados"
}
