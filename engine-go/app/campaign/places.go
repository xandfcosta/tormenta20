package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"t20engine/domain/board"
	"t20engine/infra/db"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// Places é o ACERVO de lugares da campanha: as cenas guardadas que o mestre monta fora da sessão e reabre numa
// aba. O lugar é da CAMPANHA, e não da sessão nem do tabuleiro, e por isso mora aqui e grava o fato dele
// (`PlaceCreated`, `PlaceSceneSaved`, `PlaceRemoved`); o tabuleiro aberto numa aba é outra coisa, do
// `app/boards`.
//
// O NOME é a identidade do lugar dentro da campanha: encerrar uma aba sobrescreve o lugar de mesmo nome, e criar
// um lugar com um nome que já existe devolve o que existe. Quem decide se o nome ou o id é desta campanha é a
// campanha REFEITA da linha do tempo.
type Places struct {
	gestureTx journal.GestureTx
	// newID cunha o id da peça que chega ao acervo sem um, com o mesmo cunho da mesa: a cena montada aqui vai para
	// a mesa, e duas políticas de identidade sobre as mesmas peças se encontrariam lá.
	newID func() string
	// bus leva a mudança do acervo a quem está na Mesa: o mestre desenha o acervo, e só se redesenha quando um
	// evento avisa.
	bus *events.Bus
}

func NewPlaces(gestureTx journal.GestureTx, newID func() string, bus *events.Bus) Places {
	return Places{gestureTx: gestureTx, newID: newID, bus: bus}
}

// MaxPlaceNameLength é o teto do nome de um lugar, em LETRAS e não em bytes:
// "Câmara Mortuária de Thwor" tem acento, e contar bytes cortaria um nome mais
// curto do que o número promete.
//
// O teto existe porque o nome é a IDENTIDADE do lugar e ele é lido em coluna,
// numa lista — um nome de mil letras não é um lugar, é um parágrafo colado no
// campo errado, e ele quebra a linha de todos os vizinhos. Sessenta é o mesmo
// teto que o nome da peça já usa no diálogo de editar.
const MaxPlaceNameLength = 60

// ErrPlaceFromAnotherCampaign é o lugar que não está no acervo desta campanha: o id vem do cliente, e sem a
// conferência um mestre apagaria, montaria ou reabriria o lugar de OUTRA campanha.
var ErrPlaceFromAnotherCampaign = errors.New("este lugar é de outra crônica")

// Archive guarda a cena como lugar da campanha. Roda DENTRO do comando que encerra a aba (`boards.EndScene`).
//
// Sobrescreve o lugar de MESMO NOME: quem reabre a taverna, move duas peças e encerra de novo espera uma taverna
// — não uma pilha de tavernas quase iguais. É memória do que importa, não histórico de tudo.
func (p Places) Archive(ctx context.Context, campaignID int64, state *board.BoardState) error {
	// O VÍNCULO COM A FILA FICA NA SESSÃO (ALE-377). Sobre uma CÓPIA, porque o
	// que entra aqui é o tabuleiro VIVO da mesa: desamarrar o original tiraria
	// as barras de PV da tela no instante em que o mestre arquiva.
	archived := *state
	archived.Tokens = append([]board.BoardToken(nil), state.Tokens...)
	board.UnbindOrphanTokens(&archived, nil)
	scene, err := json.Marshal(&archived)
	if err != nil {
		return err
	}
	err = p.gestureTx.Do(ctx, "guardar o lugar", func(ctx context.Context) error {
		q := p.gestureTx.Queries(ctx)
		campaign, err := loadCampaignState(ctx, q, campaignID)
		if err != nil {
			return err
		}
		existing, found, err := campaign.placeNamed(state.Place)
		if err != nil {
			return err
		}
		if found {
			return recordCampaignFacts(ctx, q, campaignID, PlaceSceneSaved{ID: existing.ID, Scene: scene})
		}
		id, err := db.CampaignRows.NextID(ctx, p.gestureTx.Conn(ctx), "campaign_places")
		if err != nil {
			return err
		}
		return recordCampaignFacts(ctx, q, campaignID, PlaceCreated{ID: id, Name: state.Place, Scene: scene})
	})
	return p.changed(ctx, err, campaignID)
}

// changed publica que o acervo da campanha mudou quando a gravação deu certo, e devolve o erro dela.
func (p Places) changed(ctx context.Context, err error, campaignID int64) error {
	if err == nil {
		journal.Publish(ctx, p.bus, events.PlacesChanged{CampaignID: campaignID})
	}
	return err
}

// NewPlace devolve o lugar em que o mestre vai montar a cena, criando-o vazio
// quando ele ainda não existe.
//
// DEVOLVE O EXISTENTE em vez de recusar o nome repetido, e não é conveniência: o
// nome É a identidade do lugar dentro da campanha (ver o `Archive`, que
// sobrescreve por nome). Recusar diria que há dois conceitos onde há um, e criar
// um segundo deixaria duas tavernas quase iguais no acervo — que é exatamente o
// que o `Archive` existe para não fazer.
//
// O `terrain` só vale para o lugar que NASCE: pedi-lo de novo sobre uma cena
// montada repintaria o chão dela por baixo do pano, e quem quer trocar o chão
// tem o comando do próprio rascunho para isso.
func (p Places) NewPlace(ctx context.Context, campaignID int64, name, terrain string) (board.Place, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return board.Place{}, errors.New("dê um nome ao lugar: é ele que identifica a cena no acervo, e é por ele que encerrar o tabuleiro reconhece qual lugar sobrescrever")
	}
	if len([]rune(name)) > MaxPlaceNameLength {
		return board.Place{}, fmt.Errorf("o nome do lugar tem %d letras (máximo %d)", len([]rune(name)), MaxPlaceNameLength)
	}
	// A cena nasce com a versão em 1 e as peças em fatia VAZIA, como a do
	// `Open`: `null` no JSON derruba quem indexa `tokens.length`, e é o mesmo
	// cuidado que o `StoredScene` toma na volta.
	scene, err := json.Marshal(&board.BoardState{
		// O chão passa pelo catálogo ANTES de ser gravado: quem cria era a porta
		// sem guarda, e um id que a folha não pinta vira mapa sem textura.
		Version: 1, Place: name, Terrain: board.KnownGround(terrain), Tokens: []board.BoardToken{},
	})
	if err != nil {
		return board.Place{}, err
	}
	var place board.Place
	created := false
	err = p.gestureTx.Do(ctx, "criar o lugar", func(ctx context.Context) error {
		q := p.gestureTx.Queries(ctx)
		campaign, err := loadCampaignState(ctx, q, campaignID)
		if err != nil {
			return err
		}
		existing, found, err := campaign.placeNamed(name)
		if err != nil {
			return err
		}
		if found {
			place = board.Place{ID: existing.ID, Name: existing.Name, Tokens: countTokens(existing.State),
				UpdatedAt: existing.Updatedat}
			return nil
		}
		id, err := db.CampaignRows.NextID(ctx, p.gestureTx.Conn(ctx), "campaign_places")
		if err != nil {
			return err
		}
		if err := recordCampaignFacts(ctx, q, campaignID, PlaceCreated{ID: id, Name: name, Scene: scene}); err != nil {
			return err
		}
		row, err := q.GetCampaignPlace(ctx, id)
		if err != nil {
			return err
		}
		place, created = board.Place{ID: row.ID, Name: row.Name, Tokens: 0, UpdatedAt: row.Updatedat}, true
		return nil
	})
	if err != nil || !created {
		return place, err
	}
	return place, p.changed(ctx, nil, campaignID)
}

// EditPlace roda uma mutação sobre a cena guardada de um lugar, num comando só: lê a cena, recusa o lugar que
// está aberto numa mesa, aplica a mutação e grava.
//
// O RASCUNHO DE LUGAR é montar a próxima cena FORA da sessão — preparar a sessão de sábado na quinta-feira, sem
// ninguém conectado. Não há um estado dele em memória, porque não há o que guardar entre dois comandos: cada um
// LÊ a cena guardada, aplica a MESMA função pura que a mesa aplica (`board.AddToken`, `board.PaintTerrain`,
// `board.RemoveMarker`…) e grava de volta. A gravação passa pelo `sanitizeScene`, então a conferência dele vale
// para toda mutação; uma recusa deixa o acervo INTACTO.
func (p Places) EditPlace(
	ctx context.Context, campaignID, placeID int64, fn func(*board.BoardState) error,
) (*board.BoardState, error) {
	var scene *board.BoardState
	err := p.gestureTx.Do(ctx, "montar o lugar", func(ctx context.Context) error {
		campaign, err := loadCampaignState(ctx, p.gestureTx.Queries(ctx), campaignID)
		if err != nil {
			return err
		}
		row, found, err := campaign.place(placeID)
		if err != nil {
			return err
		}
		if !found {
			return ErrPlaceFromAnotherCampaign
		}
		if scene, err = sceneOf(row); err != nil {
			return err
		}
		if err := p.refusesIfOnATable(ctx, campaignID, scene.Place); err != nil {
			return err
		}
		if err := fn(scene); err != nil {
			return err
		}
		return p.savePlaceScene(ctx, campaignID, placeID, scene)
	})
	if err != nil {
		return nil, err
	}
	return scene, p.changed(ctx, nil, campaignID)
}

// SavePlaceScene grava a cena que o mestre montou, sem tocar na mesa.
func (p Places) SavePlaceScene(ctx context.Context, campaignID, placeID int64, scene *board.BoardState) error {
	err := p.gestureTx.Do(ctx, "gravar o lugar", func(ctx context.Context) error {
		return p.savePlaceScene(ctx, campaignID, placeID, scene)
	})
	return p.changed(ctx, err, campaignID)
}

// savePlaceScene é a gravação do acervo, dentro do comando de quem chama.
//
// A CONFERÊNCIA mora aqui porque este é o único lugar por onde o acervo é
// escrito. Ela não é a fronteira contra um cliente quebrado: é o guarda contra
// uma mutação pura que produza coordenada absurda ou estoure o teto de peças —
// as puras não sabem de nenhum dos dois. Sem ela o lixo só apareceria quando a
// cena chegasse à mesa.
func (p Places) savePlaceScene(ctx context.Context, campaignID, placeID int64, scene *board.BoardState) error {
	q := p.gestureTx.Queries(ctx)
	campaign, err := loadCampaignState(ctx, q, campaignID)
	if err != nil {
		return err
	}
	row, found, err := campaign.place(placeID)
	if err != nil {
		return err
	}
	if !found {
		return ErrPlaceFromAnotherCampaign
	}
	if err := sanitizeScene(scene, p.newID); err != nil {
		return err
	}
	scene.Place = row.Name
	blob, err := json.Marshal(scene)
	if err != nil {
		return err
	}
	return recordCampaignFacts(ctx, q, campaignID, PlaceSceneSaved{ID: placeID, Scene: blob})
}

// sanitizeScene aplica à cena que chegou do cliente as MESMAS regras que o
// tabuleiro vivo aplica peça a peça: teto de peças, coordenada sã e tamanho
// mínimo. Recusa em vez de corrigir o que não dá para corrigir sem inventar —
// uma peça em (10^9, 0) não tem posição "quase certa".
//
// A peça nova nasce sem id (o cliente não cunha id de servidor) e ganha um
// aqui; o provisório não existe em acervo, porque ele é de uma cena que está
// acontecendo.
func sanitizeScene(scene *board.BoardState, newID func() string) error {
	if len(scene.Tokens) > board.MaxTokens {
		return fmt.Errorf("a cena tem %d peças (teto %d)", len(scene.Tokens), board.MaxTokens)
	}
	for i := range scene.Tokens {
		token := &scene.Tokens[i]
		if token.Footprint <= 0 {
			token.Footprint = 1
		}
		if err := board.AssertSaneCoords(*token); err != nil {
			return err
		}
		if token.ID == "" {
			token.ID = newID()
		}
	}
	scene.Pending = nil
	// O VÍNCULO COM A FILA NÃO ATRAVESSA PARA O ACERVO (ALE-377).
	//
	// O `EntryID` é um id de LINHA DA FILA, e fila é da SESSÃO; o acervo é da
	// CAMPANHA e não tem fila nenhuma. Sem esta linha ele era gravado no blob e
	// voltava intacto ao reabrir o lugar — MEDIDO: numa sessão B, a peça
	// ressuscitava apontando para uma linha da sessão A, numa fila com zero
	// linhas.
	//
	// `nil` como fila porque é a verdade: aqui não existe nenhuma linha viva, e
	// a mesma primitiva que reconcilia a sessão responde ao acervo.
	board.UnbindOrphanTokens(scene, nil)
	return nil
}

// RemovePlace apaga um lugar do acervo da campanha. O lugar que não está no acervo dela é recusado: o id vem do
// cliente, e sem a checagem um mestre apagaria o lugar de OUTRA mesa mandando um id que não é dele.
func (p Places) RemovePlace(ctx context.Context, campaignID, placeID int64) error {
	err := p.gestureTx.Do(ctx, "apagar o lugar", func(ctx context.Context) error {
		q := p.gestureTx.Queries(ctx)
		campaign, err := loadCampaignState(ctx, q, campaignID)
		if err != nil {
			return err
		}
		if !campaign.hasPlace(placeID) {
			return ErrPlaceFromAnotherCampaign
		}
		return recordCampaignFacts(ctx, q, campaignID, PlaceRemoved{ID: placeID})
	})
	return p.changed(ctx, err, campaignID)
}
