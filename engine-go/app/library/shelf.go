// Package library apaga e põe em pé as imagens da conta do mestre. O gesto atravessa a conta, as mesas e as campanhas dele, e por isso não
// mora em nenhuma das três.
package library

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/app/accounts"
	"t20engine/app/boards"
	"t20engine/app/campaign"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// Shelf é a prateleira das imagens de quem mestra.
type Shelf struct {
	gestureTx journal.GestureTx
	accounts  accounts.Commands
	boards    *boards.Store
	campaigns campaign.Commands
	bus       *events.Bus
}

func NewShelf(gestureTx journal.GestureTx, accountCommands accounts.Commands, store *boards.Store, campaigns campaign.Commands, bus *events.Bus) Shelf {
	return Shelf{gestureTx: gestureTx, accounts: accountCommands, boards: store, campaigns: campaigns, bus: bus}
}

// uses é onde a imagem aparece, nas campanhas do dono dela.
type uses struct {
	tables []sqlcgen.ListOpenBoardsCitingRow
	places []sqlcgen.ListPlacesCitingRow
}

func (s Shelf) usesOf(ctx context.Context, ownerID int64, pictureID string) (uses, error) {
	q := s.gestureTx.Queries(ctx)
	tables, err := q.ListOpenBoardsCiting(ctx, sqlcgen.ListOpenBoardsCitingParams{Ownerid: ownerID, Pictureid: pictureID})
	if err != nil {
		return uses{}, fmt.Errorf("procurar a imagem %q nos tabuleiros: %w", pictureID, err)
	}
	places, err := q.ListPlacesCiting(ctx, sqlcgen.ListPlacesCitingParams{Ownerid: ownerID, Pictureid: pictureID})
	if err != nil {
		return uses{}, fmt.Errorf("procurar a imagem %q nos lugares: %w", pictureID, err)
	}
	return uses{tables: tables, places: places}, nil
}

// WhereShown diz, em português, cada tabuleiro aberto e cada lugar guardado que mostra a imagem: é o que o mestre lê antes de
// apagá-la.
//
//	["Ponte de Vectora (mesa da sessão 4, Vectora)", "Cripta (lugar, Vectora)"]
func (s Shelf) WhereShown(ctx context.Context, ownerID int64, pictureID string) ([]string, error) {
	shown, err := s.usesOf(ctx, ownerID, pictureID)
	if err != nil {
		return nil, err
	}
	var where []string
	for _, table := range shown.tables {
		where = append(where, fmt.Sprintf("%s (mesa da sessão %d, %s)", table.Place, table.Sessionnumber, table.Campaign))
	}
	for _, place := range shown.places {
		where = append(where, fmt.Sprintf("%s (lugar, %s)", place.Name, place.Campaign))
	}
	return where, nil
}

// Stand põe em pé toda peça que mostra a imagem, ou devolve a borda com `height` nula, e acorda as mesas abertas que a mostram: a
// borda é da conta, e por isso nenhum tabuleiro ganha fato.
func (s Shelf) Stand(ctx context.Context, ownerID int64, pictureID string, height *float64) error {
	shown, err := s.usesOf(ctx, ownerID, pictureID)
	if err != nil {
		return err
	}
	if err := s.accounts.StandPicture(ctx, ownerID, pictureID, height); err != nil {
		return err
	}
	for _, table := range shown.tables {
		journal.Publish(ctx, s.bus, events.BoardChanged{SessionID: table.Sessionid})
	}
	return nil
}

// Erase tira a imagem dos tabuleiros e dos lugares do dono e, por último, da conta. A ordem é o que torna a falha no meio
// inofensiva: a imagem continua na conta, e apagar de novo termina o serviço.
func (s Shelf) Erase(ctx context.Context, who app.Caller, pictureID string) error {
	shown, err := s.usesOf(ctx, who.ID, pictureID)
	if err != nil {
		return err
	}
	for _, table := range shown.tables {
		if _, err := s.boards.DropPicture(ctx, table.Sessionid, table.Boardid, pictureID); err != nil {
			return fmt.Errorf("tirar a imagem do tabuleiro %s: %w", table.Place, err)
		}
	}
	cleaned := map[int64]bool{}
	for _, place := range shown.places {
		if cleaned[place.Campaignid] {
			continue
		}
		cleaned[place.Campaignid] = true
		if err := s.campaigns.DropPictureFromPlaces(ctx, who, place.Campaignid, pictureID); err != nil {
			return fmt.Errorf("tirar a imagem dos lugares de %s: %w", place.Campaign, err)
		}
	}
	return s.accounts.ForgetPicture(ctx, who.ID, pictureID)
}
