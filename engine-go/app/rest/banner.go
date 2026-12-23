package rest

import (
	"context"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/app/session"
	"t20engine/domain/book"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/events"
)

// GiveBanner entrega o Estandarte (p54) do cavaleiro a UM aliado que o mestre diz que
// vê o estandarte: PM temporários iguais ao Carisma do cavaleiro (mínimo 1), até o fim
// da cena.
//
// O MESTRE DECIDE quem vê, e por isso é um gesto dele, aliado por aliado; o cavaleiro
// já recebeu sozinho no início da cena. A recusa é da regra: fora de cena, o poder do
// cavaleiro que não o tem, o aliado que não é do grupo, e a segunda entrega na mesma
// cena, que reescreveria a mesma reserva sem dar nada.
//
//	party.GiveBanner(ctx, gm, campaignID, sessionID, 47, 8) // o Porta-Estandarte dá ao bardo
func (p Party) GiveBanner(
	ctx context.Context, who app.Caller, campaignID, sessionID, knightID, allyID int64,
) (*live.SessionRuntimeState, error) {
	if _, err := p.access.GM(ctx, who, campaignID, sessionID); err != nil {
		return nil, err
	}
	spec := book.ActivationOf(book.BannerPowerID, "")
	if spec == nil || spec.Grant == nil {
		return nil, fmt.Errorf("o Estandarte não está no catálogo")
	}
	return p.sessions.DecideWith(ctx, sessionID, events.VitalsChanged{SessionID: sessionID, CharacterID: allyID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, session.Beside, error) {
			if !s.InScene() {
				return nil, nil, fmt.Errorf("o Estandarte vale a partir do início da cena, e não há cena aberta: %w", app.ErrRefused)
			}
			members, err := p.members(ctx, campaignID)
			if err != nil {
				return nil, nil, err
			}
			inParty := func(id int64) bool {
				return slices.ContainsFunc(members, func(m partyMember) bool { return m.characterID == id })
			}
			if knightID == allyID || !inParty(knightID) || !inParty(allyID) {
				return nil, nil, fmt.Errorf("o Estandarte vai do cavaleiro a um ALIADO do grupo (personagens %d e %d): %w",
					knightID, allyID, app.ErrRefused)
			}
			sheets := character.NewOpenSheets(p.gestureTx, p.catalogs, p.sheetChanged)
			_, knight, err := sheets.Sheet(ctx, knightID)
			if err != nil {
				return nil, nil, err
			}
			if !sheet.OwnsActivation(knight, *spec) {
				return nil, nil, fmt.Errorf("%s não tem o Estandarte: %w", knight.Name, app.ErrRefused)
			}
			receiving, ally, err := sheets.Sheet(ctx, allyID)
			if err != nil {
				return nil, nil, err
			}
			if sheet.ReceivedFrom(ally, book.BannerPowerID) {
				return nil, nil, fmt.Errorf("%s já recebeu o Estandarte nesta cena: %w", ally.Name, app.ErrRefused)
			}
			howMuch, err := sheet.GrantAmount(knight, *spec.Grant)
			if err != nil {
				return nil, nil, err
			}
			return nil, sheets.Record, receiving.ReceiveTempPool("power", book.BannerPowerID, *spec.Grant, howMuch)
		})
}

// DismissBanner é o "Pronto" da faixa: o mestre disse quem vê o estandarte, e a faixa do
// cavaleiro some até a próxima cena (decisão do dono).
func (p Party) DismissBanner(
	ctx context.Context, who app.Caller, campaignID, sessionID, knightID int64,
) (*live.SessionRuntimeState, error) {
	if _, err := p.access.GM(ctx, who, campaignID, sessionID); err != nil {
		return nil, err
	}
	return p.sessions.DismissBanner(ctx, sessionID, knightID)
}
