package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"t20engine/app"
	"t20engine/domain/board"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// O ACERVO de lugares da campanha: as cenas guardadas que o mestre monta fora da sessão e reabre numa
// aba. O lugar é da CAMPANHA, e não da sessão nem do tabuleiro, e por isso mora aqui e grava o fato dele
// (`PlaceCreated`, `PlaceSceneSaved`, `PlaceRemoved`); o tabuleiro aberto numa aba é outra coisa, do
// `app/boards`.
//
// O NOME é a identidade do lugar dentro da campanha: encerrar uma aba sobrescreve o lugar de mesmo nome, e criar
// um lugar com um nome que já existe devolve o que existe. Quem decide se o nome ou o id é desta campanha é a
// campanha REFEITA da linha do tempo.
//
// Só o mestre da campanha grava, e a trava (`ownedCampaign`) é o primeiro passo de cada comando; depois vêm a
// validação e a decisão sobre a campanha refeita, e a transação só grava (ADR 0014). A cena que confere o dono
// antes de chamar decide a RESPOSTA, e não a gravação.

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

// ArchivePlace decide guardar a cena como lugar da campanha e devolve a gravação, sem gravar: quem encerra a aba
// (`boards.EndScene`) a faz no mesmo commit em que a fecha. Se a campanha andar entre as duas, a gravação recusa com
// `journal.ErrTimelineMoved`, e quem encerra decide de novo.
//
// Sobrescreve o lugar de MESMO NOME: quem reabre a taverna, move duas peças e encerra de novo espera uma taverna
// — não uma pilha de tavernas quase iguais. É memória do que importa, não histórico de tudo.
//
//	record, err := cmds.ArchivePlace(ctx, app.Caller{ID: gm}, 3, scene)
//	err = gestureTx.Do(ctx, "fechar o tabuleiro", record)
func (cmds Commands) ArchivePlace(
	ctx context.Context, who app.Caller, campaignID int64, state *board.BoardState,
) (record func(context.Context) error, err error) {
	campaign, err := cmds.ownedCampaign(ctx, who, campaignID)
	if err != nil {
		return nil, err
	}
	// O VÍNCULO COM A FILA FICA NA SESSÃO (ALE-377). Sobre uma CÓPIA, porque a cena que entra aqui é de quem chama.
	archived := board.DetachedBoard(state)
	board.UnbindOrphanTokens(archived, nil)
	scene, err := json.Marshal(archived)
	if err != nil {
		return nil, err
	}
	existing, found, err := campaign.placeNamed(state.Place)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context) error {
		q := cmds.gestureTx.Queries(ctx)
		if found {
			return cmds.changed(ctx, recordCampaignFacts(ctx, q, campaign, PlaceSceneSaved{ID: existing.ID, Scene: scene}), campaignID)
		}
		id, err := db.CampaignRows.NextID(ctx, cmds.gestureTx.Conn(ctx), "campaign_places")
		if err != nil {
			return err
		}
		return cmds.changed(ctx, recordCampaignFacts(ctx, q, campaign,
			PlaceCreated{ID: id, Name: state.Place, Scene: scene}), campaignID)
	}, nil
}

// changed publica que o acervo da campanha mudou quando a gravação deu certo, e devolve o erro dela.
func (cmds Commands) changed(ctx context.Context, err error, campaignID int64) error {
	if err == nil {
		journal.Publish(ctx, cmds.bus, events.PlacesChanged{CampaignID: campaignID})
	}
	return err
}

// CreatePlace devolve o lugar em que o mestre vai montar a cena, criando-o vazio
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
func (cmds Commands) CreatePlace(
	ctx context.Context, who app.Caller, campaignID int64, name, terrain string,
) (board.Place, error) {
	name = strings.TrimSpace(name)
	var existing *sqlcgen.CampaignPlace
	var id int64
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
		if name == "" {
			return errors.New("dê um nome ao lugar: é ele que identifica a cena no acervo, e é por ele que encerrar o tabuleiro reconhece qual lugar sobrescrever")
		}
		if len([]rune(name)) > MaxPlaceNameLength {
			return fmt.Errorf("o nome do lugar tem %d letras (máximo %d)", len([]rune(name)), MaxPlaceNameLength)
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
			return err
		}
		named, found, err := campaign.placeNamed(name)
		if err != nil {
			return err
		}
		if found {
			existing = &named
			return nil
		}
		return cmds.gestureTx.Do(ctx, "criar o lugar", func(ctx context.Context) (err error) {
			if id, err = db.CampaignRows.NextID(ctx, cmds.gestureTx.Conn(ctx), "campaign_places"); err != nil {
				return err
			}
			return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign,
				PlaceCreated{ID: id, Name: name, Scene: scene})
		})
	})
	if err != nil {
		return board.Place{}, err
	}
	if existing != nil {
		return board.Place{ID: existing.ID, Name: existing.Name, Tokens: countTokens(existing.State),
			UpdatedAt: existing.Updatedat}, nil
	}
	// O carimbo é o que a transação gravou, lido depois dela.
	row, err := cmds.gestureTx.Queries(ctx).GetCampaignPlace(ctx, id)
	if err != nil {
		return board.Place{}, err
	}
	return board.Place{ID: row.ID, Name: row.Name, Tokens: 0, UpdatedAt: row.Updatedat}, cmds.changed(ctx, nil, campaignID)
}

// EditPlace roda uma mutação sobre a cena guardada de um lugar: lê a cena, recusa o lugar que está aberto numa
// mesa e aplica a mutação antes da transação, e a transação só grava a cena montada.
//
// O RASCUNHO DE LUGAR é montar a próxima cena FORA da sessão — preparar a sessão de sábado na quinta-feira, sem
// ninguém conectado. Não há um estado dele em memória, porque não há o que guardar entre dois comandos: cada um
// LÊ a cena guardada, aplica a MESMA função pura que a mesa aplica (`board.AddToken`, `board.PaintTerrain`,
// `board.RemoveMarker`…) e grava de volta. A gravação passa pelo `sanitizeScene`, então a conferência dele vale
// para toda mutação; uma recusa deixa o acervo INTACTO.
//
// A MUTAÇÃO PODE RODAR MAIS DE UMA VEZ: se outra aba gravar na campanha entre a leitura e a gravação, o comando
// relê a cena e aplica `fn` de novo, até `journal.MovedTimelineAttempts` vezes (ADR 0015). Por isso ela tem de
// ser pura sobre a cena que recebe — o que ela fizer fora dela se repetiria a cada tentativa.
func (cmds Commands) EditPlace(
	ctx context.Context, who app.Caller, campaignID, placeID int64, fn func(*board.BoardState) error,
) (*board.BoardState, error) {
	var scene *board.BoardState
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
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
		if err := cmds.refusesIfOnATable(ctx, campaignID, scene.Place); err != nil {
			return err
		}
		if err := fn(scene); err != nil {
			return err
		}
		blob, err := placeSceneBlob(row, scene, cmds.newID)
		if err != nil {
			return err
		}
		return cmds.gestureTx.Do(ctx, "montar o lugar", func(ctx context.Context) error {
			return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign,
				PlaceSceneSaved{ID: placeID, Scene: blob})
		})
	})
	if err != nil {
		return nil, err
	}
	return scene, cmds.changed(ctx, nil, campaignID)
}

// DropPictureFromPlaces tira a imagem da conta de todo lugar guardado da campanha, numa gravação só.
//
// O lugar que está ABERTO numa mesa também, ao contrário do `EditPlace`: aqui nada é montado que o encerrar da aba apagaria.
func (cmds Commands) DropPictureFromPlaces(ctx context.Context, who app.Caller, campaignID int64, pictureID string) error {
	recorded := false
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
		saved, err := placesWithoutPicture(campaign, pictureID, cmds.newID)
		if err != nil || len(saved) == 0 {
			return err
		}
		recorded = true
		return cmds.gestureTx.Do(ctx, "tirar a imagem dos lugares", func(ctx context.Context) error {
			return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign, saved...)
		})
	})
	if err != nil || !recorded {
		return err
	}
	return cmds.changed(ctx, nil, campaignID)
}

func placesWithoutPicture(campaign *CampaignState, pictureID string, newID func() string) ([]campaignFact, error) {
	rows, err := db.RowsOf[sqlcgen.CampaignPlace](&campaign.RowState, "campaign_places")
	if err != nil {
		return nil, err
	}
	var saved []campaignFact
	for _, row := range rows {
		scene, err := sceneOf(row)
		if err != nil {
			return nil, fmt.Errorf("ler o lugar %q: %w", row.Name, err)
		}
		if !board.ShowsPicture(scene, pictureID) {
			continue
		}
		board.DropPicture(scene, pictureID)
		blob, err := placeSceneBlob(row, scene, newID)
		if err != nil {
			return nil, err
		}
		saved = append(saved, PlaceSceneSaved{ID: row.ID, Scene: blob})
	}
	return saved, nil
}

// placeSceneBlob é a cena montada como o acervo a grava: conferida, com o nome do lugar, serializada.
//
// A CONFERÊNCIA mora aqui porque este é o único caminho por onde uma cena montada chega ao acervo. Ela não é a
// fronteira contra um cliente quebrado: é o guarda contra uma mutação pura que produza coordenada absurda ou
// estoure o teto de peças — as puras não sabem de nenhum dos dois. Sem ela o lixo só apareceria quando a cena
// chegasse à mesa. O NOME é o da coluna: o rascunho não renomeia o lugar por baixo do pano.
func placeSceneBlob(row sqlcgen.CampaignPlace, scene *board.BoardState, newID func() string) ([]byte, error) {
	if err := sanitizeScene(scene, newID); err != nil {
		return nil, err
	}
	scene.Place = row.Name
	return json.Marshal(scene)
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
func (cmds Commands) RemovePlace(ctx context.Context, who app.Caller, campaignID, placeID int64) error {
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
		if !campaign.hasPlace(placeID) {
			return ErrPlaceFromAnotherCampaign
		}
		return cmds.gestureTx.Do(ctx, "apagar o lugar", func(ctx context.Context) error {
			return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign, PlaceRemoved{ID: placeID})
		})
	})
	return cmds.changed(ctx, err, campaignID)
}
