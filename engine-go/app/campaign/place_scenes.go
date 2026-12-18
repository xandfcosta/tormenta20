package campaign

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"t20engine/domain/board"
	"t20engine/infra/db/sqlcgen"
)

// AS LEITURAS DO ACERVO: a lista de lugares, a cena de um deles e quais estão abertos numa mesa agora.

// Places lista os lugares da campanha, sem as cenas.
func (reads Reads) Places(ctx context.Context, campaignID int64) []board.Place {
	rows, err := reads.gestureTx.Queries(ctx).ListCampaignPlaces(ctx, campaignID)
	if err != nil {
		log.Printf("campaign %d: falha ao listar lugares (%v)", campaignID, err)
		return []board.Place{}
	}
	places := make([]board.Place, 0, len(rows))
	for _, row := range rows {
		places = append(places, board.Place{
			ID:        row.ID,
			Name:      row.Name,
			Tokens:    countTokens(row.State),
			UpdatedAt: row.Updatedat,
		})
	}
	return places
}

// PlaceScene devolve a cena INTEIRA de um lugar guardado — é o que o mestre
// monta sem pôr nada na mesa.
//
// A lista de lugares viaja sem as cenas de propósito (só nome e contagem), e é
// por isso que existe esta segunda pergunta: baixar o acervo inteiro para
// desenhar um menu seria pagar caro por um número, mas para EDITAR é a cena que
// se precisa.
func (reads Reads) PlaceScene(ctx context.Context, campaignID, placeID int64) (*board.BoardState, error) {
	row, err := reads.placeIn(ctx, campaignID, placeID)
	if err != nil {
		return nil, err
	}
	return sceneOf(row)
}

// sceneOf é a cena guardada na linha do lugar, para montar.
func sceneOf(row sqlcgen.CampaignPlace) (*board.BoardState, error) {
	var scene board.BoardState
	if err := json.Unmarshal([]byte(row.State), &scene); err != nil {
		return nil, err
	}
	scene.FillEmptyTokens()
	// O nome vem da COLUNA, como no reabrir: ele é o que a lista mostra, e ter
	// duas verdades sobre como o lugar se chama é como elas divergem.
	scene.Place = row.Name
	scene.Pending = nil
	return &scene, nil
}

// StoredScene é a cena de um lugar pronta para entrar na mesa: é o que reabrir um lugar numa aba nova
// (`boards.OpenPlace`) põe no tabuleiro.
//
// As três decisões abaixo moram aqui e não em quem chama: copiadas, uma cena
// reaberta por um caminho voltaria com o movimento proposto da semana passada e
// a do outro não.
func (reads Reads) StoredScene(ctx context.Context, campaignID, placeID int64) (*board.BoardState, error) {
	row, err := reads.placeIn(ctx, campaignID, placeID)
	if err != nil {
		return nil, err
	}
	var scene board.BoardState
	if err := json.Unmarshal([]byte(row.State), &scene); err != nil {
		return nil, err
	}
	// Fatia VAZIA e não nula: `null` no JSON derruba quem indexa `tokens.length`.
	scene.FillEmptyTokens()
	// O provisório não volta: ele é de uma cena que já acabou, e a mesa que
	// reabre a taverna não deve nada a um movimento proposto na semana passada.
	scene.Pending = nil
	// NEM O VÍNCULO COM A FILA, e aqui ele é a rede para o que JÁ ESTÁ GRAVADO:
	// o corte na ida (o `Archive`) só vale para o que for arquivado de agora em
	// diante, e este é o gargalo por onde todo leitor do acervo passa (ALE-377).
	board.UnbindOrphanTokens(&scene, nil)
	// O nome vem da COLUNA e não do JSON: renomear o lugar mexeria em dois
	// lugares, e o de fora é o que a lista mostra.
	scene.Place = row.Name
	return &scene, nil
}

// placeIn é o lugar do acervo desta campanha; o de outra é recusado, porque o id vem do cliente.
func (reads Reads) placeIn(ctx context.Context, campaignID, placeID int64) (sqlcgen.CampaignPlace, error) {
	row, err := reads.gestureTx.Queries(ctx).GetCampaignPlace(ctx, placeID)
	if err != nil {
		return sqlcgen.CampaignPlace{}, err
	}
	if row.Campaignid != campaignID {
		return sqlcgen.CampaignPlace{}, ErrPlaceFromAnotherCampaign
	}
	return row, nil
}

// countTokens conta as peças sem desserializar a cena inteira num tipo — a
// lista de lugares só quer o número, e um `board.Place` inteiro por linha seria ler o
// acervo do mestre para desenhar um menu.
func countTokens(state string) int {
	var tokensOnly struct {
		Tokens []json.RawMessage `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(state), &tokensOnly); err != nil {
		return 0
	}
	return len(tokensOnly.Tokens)
}

// refusesIfOnATable recusa o rascunho do lugar que está ABERTO numa mesa.
//
// Seriam duas verdades sobre onde as peças estão, e a de fora perderia em
// SILÊNCIO: encerrar a aba chama o `Archive`, que sobrescreve o lugar de mesmo
// nome — a noite de trabalho no rascunho sumiria sem uma linha na tela.
//
// EM QUALQUER SESSÃO DA CAMPANHA, e não só na que está ativa: uma sessão
// ENCERRADA guarda os tabuleiros dela — o `EndSession` não toca em `open_boards`
// —, e reabri-la os traz de volta. Fechar um deles depois chamaria o `Archive`
// sobre um lugar montado semanas antes.
//
// Pelo NOME e não pelo id, porque é o nome que identifica o lugar dentro da
// campanha — é assim que o `Archive` decide se sobrescreve, e é a mesma conta
// que o acervo já faz para escrever "nesta mesa agora".
func (cmds Commands) refusesIfOnATable(ctx context.Context, campaignID int64, name string) error {
	open, err := cmds.gestureTx.Queries(ctx).ListOpenBoardsOfCampaign(ctx, campaignID)
	if err != nil {
		// RECUSA em vez de deixar passar: o que está em jogo é o trabalho do
		// mestre, e o modo de falha do "deixa passar" é ele montar uma cripta
		// inteira que o `Archive` apaga depois. Um erro na tela custa um clique;
		// o silêncio custa a noite.
		return fmt.Errorf("não consegui conferir se %q está aberto numa mesa: %v", name, err)
	}
	for _, isOpen := range open {
		var scene board.BoardState
		if err := json.Unmarshal([]byte(isOpen.State), &scene); err != nil {
			// Um blob quebrado não pode virar "pode montar": ele é justamente o
			// tabuleiro sobre o qual não se sabe nada.
			return fmt.Errorf("o tabuleiro %s da sessão %d está ilegível; não dá para saber se é %q",
				isOpen.Boardid, isOpen.Sessionid, name)
		}
		if scene.Place == name {
			return fmt.Errorf(
				"%q está aberto numa mesa agora: encerre a aba antes de montar o rascunho, senão o que você montar aqui some quando ela for encerrada",
				name)
		}
	}
	return nil
}

// PlacesOnATable diz, para cada NOME de lugar aberto numa mesa da campanha, a
// sessão que o mostra.
//
// Ela é a irmã de leitura do `refusesIfOnATable`, e as duas leem a MESMA fonte
// pela mesma razão: a lista da crônica escreve "nesta mesa agora" ao lado do
// lugar, e ela tem de dizer a mesma coisa que a trava vai aplicar. Duas
// varreduras diferentes é a tela oferecendo "Montar" num lugar que o servidor
// recusa — o clique que não faz nada e não diz nada.
func (reads Reads) PlacesOnATable(ctx context.Context, campaignID int64) map[string]int64 {
	onTable := map[string]int64{}
	open, err := reads.gestureTx.Queries(ctx).ListOpenBoardsOfCampaign(ctx, campaignID)
	if err != nil {
		// A LISTA SEGUE sem a marca, ao contrário da trava, e a assimetria é
		// deliberada: aqui o custo do erro é oferecer um botão que o servidor
		// recusa com uma frase; lá é o mestre perder a noite de trabalho. A trava
		// erra para o lado seguro, a tela erra para o lado que fala.
		log.Printf("campaign %d: falha ao listar os tabuleiros abertos (%v)", campaignID, err)
	}
	for _, isOpen := range open {
		var scene board.BoardState
		if err := json.Unmarshal([]byte(isOpen.State), &scene); err != nil {
			continue
		}
		if scene.Place != "" {
			onTable[scene.Place] = isOpen.Sessionid
		}
	}
	return onTable
}
