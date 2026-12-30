package table

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"t20engine/app"
	"t20engine/app/boards"
	"t20engine/domain/book"
	"t20engine/domain/engine"

	"github.com/starfederation/datastar-go/datastar"

	"t20engine/domain/board"
	"t20engine/domain/live"
)

// PÔR NO MAPA — ver a linha do GLOSSARY.
//
// O NOME não é `bringParty` porque esse já existe neste pacote e leva o grupo
// para a FILA. Mesmo verbo, destinos diferentes: é a colisão que a linha do
// glossário nasceu para prender.

// candidatoAoMapa é uma linha do diálogo — um combatente da fila e o que a tela
// precisa saber sobre ele.
type candidatoAoMapa struct {
	ID   string
	Name string
	// Sheet responde "é ficha de jogador ou é NPC?" (`type == "character"`), que
	// é o predicado com que o SERVIDOR escolhe o lado do mapa. Usar o mesmo aqui
	// é o que faz o atalho pôr as peças exatamente na fileira do grupo — ver a
	// colisão C4 do GLOSSARY.
	Sheet bool
	// OnBoard: já tem peça. A linha continua aparecendo, marcada e travada, em vez
	// de sumir: esconder faria o mestre procurar um nome que ele acabou de ver na
	// fila, e trazer de novo não faria nada de qualquer forma.
	OnBoard bool
}

// MapCandidates lista a fila com quem já está no mapa marcado.
//
// A ordem é a da FILA e não alfabética: é a ordem em que o mestre acabou de ler
// os nomes na tela ao lado, e reordenar aqui faria ele procurar duas vezes.
func MapCandidates(b *board.BoardState, st *live.SessionRuntimeState) []candidatoAoMapa {
	if b == nil || st == nil {
		return nil
	}
	hasToken := map[string]bool{}
	for i := range b.Tokens {
		if id := b.Tokens[i].EntryID; id != nil {
			hasToken[*id] = true
		}
	}
	list := make([]candidatoAoMapa, 0, len(st.Initiative))
	for _, entry := range st.Initiative {
		list = append(list, candidatoAoMapa{
			ID:      entry.ID,
			Name:    entry.Label,
			Sheet:   entry.Type == "character",
			OnBoard: hasToken[entry.ID],
		})
	}
	return list
}

// MapOutsideSheets são os ids que o atalho e a abertura do diálogo escolhem.
//
// Devolve uma LISTA e não um conjunto porque ela vai virar texto numa expressão
// do navegador — e a ordem estável é o que faz duas aberturas seguidas do
// diálogo desenharem a mesma coisa.
func MapOutsideSheets(candidates []candidatoAoMapa) []string {
	var ids []string
	for _, c := range candidates {
		if c.Sheet && !c.OnBoard {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

// putsOnTheMap faz nascer as peças escolhidas, já com o tamanho e o deslocamento de cada uma (`Gestures.Populate`).
func putsOnTheMap(st Scene, c commandCtx) (*board.BoardState, error) {
	chosen, err := escolhidosDosSinais(c.R)
	if err != nil {
		return nil, err
	}
	return st.gestures.Populate(c.R.Context(), c.SessionID, c.BoardID, chosen,
		func(ctx context.Context, row live.InitiativeEntry) board.TokenMeasure {
			measure, err := st.measureOf(ctx, st.callerOf(c.R), c.CampaignID, row)
			if err != nil {
				// Só se anota: derrubar o gesto por causa de uma medida deixaria o mestre sem as outras peças.
				log.Printf("tabuleiro: %s nasce sem medida (%v)", row.Label, err)
			}
			return measure
		})
}

// escolhidosDosSinais lê a escolha do diálogo.
//
// O sinal é UMA string com os ids separados por vírgula, e ela é segura porque
// id de combatente é UUID (`live.NewUUID`) — não há vírgula dentro de um id
// para partir a lista no meio. Um sinal por candidato seria um sinal por nome na
// fila, criados e destruídos a cada remendo da cena.
//
// VAZIO É ERRO, e a distinção importa: `EntrySelection` nil significa TODAS. Se
// a leitura falha ou ninguém foi escolhido, o comando recusa em vez de cair no
// "traz todo mundo" — o vilão do terceiro turno não vai para o mapa por causa de
// um sinal perdido.
func escolhidosDosSinais(r *http.Request) (board.EntrySelection, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	var signals struct {
		Chosen string `json:"map_selection"`
	}
	if err := datastar.ReadSignals(r, &signals); err != nil {
		return nil, fmt.Errorf("não entendi quem pôr no mapa: %v", err)
	}
	choice := board.EntrySelection{}
	for _, id := range strings.Split(signals.Chosen, ",") {
		if id = strings.TrimSpace(id); id != "" {
			choice[id] = true
		}
	}
	if len(choice) == 0 {
		return nil, errors.New("escolha ao menos um combatente para pôr no mapa")
	}
	return choice, nil
}

// ---------------------------------------------------------------------------
// As expressões que o navegador roda. Elas moram aqui e não no `.templ` para o
// desenho ficar legível — é a mesma divisão do `takesBrush`.

// dialogSheets lê no DOM os ids das fichas que ainda não têm peça.
//
// LER O DIÁLOGO em vez de escrever os ids no botão não é preferência de estilo:
// o botão mora na região do MAPA, e id de combatente é dado da FILA. Embutido
// ali, qualquer mudança na fila mudaria o HTML do mapa e o remendo trocaria a
// peça debaixo do dedo do mestre no meio do arrasto — é o que o
// `TestATrackerChangeDoesNotPatchTheMap` prende.
const dialogSheets = "[...document.querySelectorAll('#populate [data-ficha]')]" +
	".map((e) => e.dataset.id).join(',')"

// openMap recomeça a escolha no padrão SEGURO e abre o diálogo.
//
// Cada abertura reescreve o sinal em vez de continuar de onde parou, e isso não
// é limpeza: o rascunho da vez anterior pode ter o vilão marcado, e um diálogo
// que lembra a escolha de dois minutos atrás põe a emboscada no mapa com um
// clique em "Pôr no mapa" que o mestre acha que está confirmando outra coisa.
func openMap() string {
	return "$map_selection = " + dialogSheets +
		"; document.getElementById('populate').showModal()"
}

// toggleMap liga ou desliga um id na escolha.
//
// O `filter(Boolean)` é o que impede a vírgula solta: sem ele, desmarcar o único
// escolhido deixaria a string `""` virar `[""]` ao voltar, e o servidor receberia
// um id vazio.
func toggleMap(id string) string {
	return fmt.Sprintf(
		"$map_selection = ($map_selection.split(',').filter(Boolean).includes(%q)"+
			" ? $map_selection.split(',').filter((v) => v && v !== %q)"+
			" : [...$map_selection.split(',').filter(Boolean), %q]).join(',')",
		id, id, id,
	)
}

// estaEscolhido é a pergunta que pinta o crachá.
func estaEscolhido(id string) string {
	return fmt.Sprintf("$map_selection.split(',').includes(%q)", id)
}

// mapCommand posta a escolha.
func mapCommand(v BoardView) string {
	return sceneBoardCommand(v, "pecas")
}

// sheetsShortcut é o clique DIREITO: põe só as fichas, sem diálogo.
//
// O gesto nunca é o único caminho — abrir o diálogo e confirmar faz exatamente
// isto, porque a abertura marca as mesmas fichas. O `preventDefault` é pelo menu
// do navegador.
//
// Sem ficha fora do mapa ele NÃO posta: o servidor recusaria com "escolha ao
// menos um", e uma recusa no rodapé em resposta a um clique direito parece
// defeito. Silêncio é a resposta certa para "não há o que trazer".
func sheetsShortcut(v BoardView) string {
	return "evt.preventDefault(); $map_selection = " + dialogSheets +
		"; $map_selection && (" + mapCommand(v) + ")"
}

// A PEÇA AVULSA — a porta, o baú, o barril.
//
// É o outro caminho de criar peça: o `putsOnTheMap` ITERA A INICIATIVA, então por
// ele só nasce peça para quem já é combatente, e o GLOSSARY promete na linha de
// `peça` que "uma peça pode existir sem linha na fila".
//
// A POSIÇÃO VEM DO CORPO, junto com os sinais do desenho, e não do CAMINHO: o
// `loosePieceSignals` logo abaixo lê os dois do mesmo corpo, porque o
// `ReadSignals` o consome inteiro e não há segunda leitura.
func newLoosePiece(st Scene, c commandCtx) (*board.BoardState, error) {
	piece, err := st.askedLoosePiece(c.R, c.User)
	if err != nil {
		return nil, err
	}
	return st.deps.Boards().AddToken(c.R.Context(), c.SessionID, c.BoardID, piece)
}

// askedLoosePiece é a peça que o pedido descreve, na casa dele e com a imagem conferida.
func (s Scene) askedLoosePiece(r *http.Request, userID int64) (board.BoardToken, error) {
	drawing, square, err := loosePieceSignals(r)
	if err != nil {
		return board.BoardToken{}, err
	}
	piece := tokenFromLooseDraft(drawing, square)
	piece.Image, err = s.askedTokenImage(r.Context(), userID, drawing.Image)
	return piece, err
}

// tokenFromLooseDraft monta a peça a partir do que a tira disse.
//
// Ela é UMA porque os dois caminhos que criam peça avulsa — a mesa ao vivo e o
// RASCUNHO de um lugar — leem a mesma tira e tinham a mesma montagem escrita
// duas vezes. Um campo novo acrescentado num só produziria uma porta com PV na
// sessão e sem PV no rascunho da mesma cena.
//
// O FOOTPRINT NÃO É ESCRITO AQUI: quem o deriva do tamanho é o domínio, no
// `keepTheFootprintDerivedFromSize`, e escrevê-lo também aqui foi uma repetição
// que a sabotagem flagrou — trocá-lo por `Footprint: 1` não deixava nada
// vermelho, porque o invariante corrigia em seguida.
func tokenFromLooseDraft(drawing loosePieceDraft, square engine.Square) board.BoardToken {
	peca := board.BoardToken{
		Label: drawing.Name, Kind: drawing.Appearance, Size: drawing.Size,
		X: square.X, Y: square.Y,
	}
	// SÓ O OBJETO leva material e PV: um NPC não é feito de madeira, e gravá-los
	// nele daria uma peça que o `HasObjectStats` aceitaria como alvo da p239.
	if drawing.Appearance == "object" {
		peca.Material = drawing.Material
		peca.HpMax = drawing.HitPoints
		peca.HpCurrent = drawing.HitPoints
	}
	return peca
}

// loosePieceDraft é o que o mestre escolhe na tira: o nome, o tamanho e a
// aparência.
type loosePieceDraft struct {
	Name       string
	Size       string
	Appearance string
	Material   string
	HitPoints  int
	// Image é a imagem pedida, ainda por conferir (`askedTokenImage`).
	Image string
}

// loosePieceSignals lê a tira e RECUSA o que não serve.
//
// O nome é obrigatório porque a peça inteira se identifica por ele: o monogram
// sai dele, o `aria-label` sai dele, e "eu ataco o quê?" não tem resposta sem
// ele. Uma peça sem nome nasceria muda no mapa e no leitor de tela.
//
// O tamanho é o do livro (p107, Tab. 1-21): 1 é Médio, 2 é Grande, 3 é Enorme, 6
// é Colossal. Fora dessa lista não é tamanho de criatura nenhuma, e um 40
// digitado encheria a tela de uma peça só.
func loosePieceSignals(r *http.Request) (loosePieceDraft, engine.Square, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	// UMA leitura e um struct só, porque o CORPO NÃO SE LÊ DUAS VEZES: o
	// `ReadSignals` do datastar-go copia `r.Body` inteiro num buffer, e um
	// segundo leitor pega vazio.
	var signals struct {
		Name       string             `json:"new_token_name"`
		Size       string             `json:"new_token_size"`
		Appearance string             `json:"new_token_look"`
		Material   string             `json:"new_token_material"`
		HitPoints  int                `json:"new_token_hp"`
		Image      string             `json:"new_token_image"`
		Square     struct{ X, Y int } `json:"from"`
	}
	if err := datastar.ReadSignals(r, &signals); err != nil {
		return loosePieceDraft{}, engine.Square{}, fmt.Errorf("não entendi a peça: %v", err)
	}
	square := engine.Square{X: signals.Square.X, Y: signals.Square.Y}
	name := strings.TrimSpace(signals.Name)
	if name == "" {
		return loosePieceDraft{}, square, errors.New("dê um nome à peça: é ele que aparece no mapa e no laço")
	}
	// O TAMANHO é a CATEGORIA, e quem a conhece é a escada da p239 — perguntar a
	// ela é o que impede uma segunda lista de seis nomes aqui. A recusa carrega o
	// valor ofensor, que é o que serve a quem está no meio de uma sessão.
	if _, err := engine.ObjectDefense(signals.Size); err != nil {
		return loosePieceDraft{}, square, err
	}
	if !aparenciasDaPeca[signals.Appearance] {
		return loosePieceDraft{}, square, fmt.Errorf(
			"aparência %q não existe; a peça avulsa é objeto ou cenário", signals.Appearance)
	}
	rascunho := loosePieceDraft{Name: name, Size: signals.Size, Appearance: signals.Appearance, Image: signals.Image}
	if signals.Appearance != "object" {
		return rascunho, square, nil
	}
	// PV ZERO É LEGÍTIMO e quer dizer "cenário que não se ataca" — a mancha de
	// musgo, a marca no chão. Nesse caso o material não é perguntado, e exigi-lo
	// obrigaria o mestre a dizer de que é feita uma sombra.
	if signals.HitPoints <= 0 {
		return rascunho, square, nil
	}
	if _, err := engine.ObjectDamageReduction(signals.Material); err != nil {
		return loosePieceDraft{}, square, err
	}
	rascunho.Material = signals.Material
	rascunho.HitPoints = signals.HitPoints
	return rascunho, square, nil
}

// aparenciasDaPeca são as duas que a peça avulsa pode ter.
//
// `character` fica de FORA de propósito: a peça de ficha nasce ligada a um
// personagem pelo `Populate`, e deixar o mestre desenhar uma "ficha" solta
// criaria uma peça que PARECE de jogador e não tem ninguém atrás dela.
var aparenciasDaPeca = map[string]bool{"object": true, "npc": true}

// measureOf é o que a peça lê de quem ela representa: a ficha do personagem, o verbete do livro ou o bloco que o mestre
// escreveu. O combatente digitado à mão não tem nenhum dos três, e a medida sai vazia.
func (s Scene) measureOf(
	ctx context.Context, who app.Caller, campaignID int64, row live.InitiativeEntry,
) (board.TokenMeasure, error) {
	switch {
	case row.CharacterID != nil:
		return boards.MeasureOf(ctx, s.sheetReads, *row.CharacterID)
	case row.MonsterID != nil:
		entry := book.EntryByID(*row.MonsterID)
		if entry == nil {
			return board.TokenMeasure{}, fmt.Errorf("criatura %q não está no bestiário", *row.MonsterID)
		}
		return board.TokenMeasure{Size: book.SizeName(entry.Size)}, nil
	case row.CreatureID != nil:
		_, block, err := s.campaignReads.NPCBlock(ctx, who, campaignID, *row.CreatureID)
		if err != nil {
			return board.TokenMeasure{}, err
		}
		return board.TokenMeasure{Size: book.SizeName(block.Size)}, nil
	}
	return board.TokenMeasure{}, nil
}
