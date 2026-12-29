package initiative

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/app/session"
	"t20engine/domain/live"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// Combatant resolve os números de UM personagem para uma linha de fila,
// cobrando as regras da campanha.
//
// A ORDEM da checagem é personagem → campanha → filiação → autorização, e ela
// importa: perguntar a filiação antes de a campanha existir não distingue
// "campanha que não existe" de "personagem que não é dela".
//
// Quem pede tem de ser o DONO do personagem ou o mestre da campanha. É mais
// estreito que a trava da ficha (que aceita o admin): pôr alguém na fila é um
// gesto de mesa, e a mesa tem dono.
func (r Roster) Combatant(
	ctx context.Context, who app.Caller, campaignID, characterID int64,
) (Combatant, error) {
	sheet, err := r.gestureTx.Queries(ctx).GetCharacter(ctx, characterID)
	if errors.Is(err, sql.ErrNoRows) {
		return Combatant{}, fmt.Errorf("o personagem %d não existe: %w", characterID, app.ErrNotFound)
	}
	if err != nil {
		return Combatant{}, fmt.Errorf("carregar o personagem %d: %w", characterID, err)
	}
	campaign, err := r.gestureTx.Queries(ctx).GetCampaign(ctx, campaignID)
	if errors.Is(err, sql.ErrNoRows) {
		return Combatant{}, fmt.Errorf("a campanha %d não existe: %w", campaignID, app.ErrNotFound)
	}
	if err != nil {
		return Combatant{}, fmt.Errorf("carregar a campanha %d: %w", campaignID, err)
	}
	member, err := r.gestureTx.Queries(ctx).IsCharacterMember(ctx, sqlcgen.IsCharacterMemberParams{
		Campaignid: campaignID, Characterid: characterID,
	})
	if err != nil {
		return Combatant{}, fmt.Errorf("conferir a filiação do personagem %d: %w", characterID, err)
	}
	if !member {
		return Combatant{}, fmt.Errorf(
			"o personagem %d não é membro da campanha %d: %w", characterID, campaignID, app.ErrRefused)
	}
	if who.ID != sheet.Ownerid && who.ID != campaign.Ownerid {
		return Combatant{}, fmt.Errorf(
			"%d não mestra a campanha %d nem é dono do personagem %d: %w",
			who.ID, campaignID, characterID, app.ErrForbidden)
	}
	return Combatant{CharacterID: characterID, Name: sheet.Name}, nil
}

// Aqui morava o clone do bloco de criatura, e ele não existe mais neste pacote:
// escreve `campaign_creatures`, que é acervo da CAMPANHA, e este é o pacote da
// FILA. Ele carregava a segunda cópia da trava de campanha — a primeira estava
// na cena da Mesa, com um comentário avisando contra exatamente isso. Hoje é o
// `campaign.Commands.CloneNPC` (ALE-353).

// PartyCombatants é todo personagem da campanha — o "pôr o
// grupo na fila" de um clique do mestre.
//
// SEM filtro de papel, e isso é a regra e não um esquecimento: o mestre não tem
// personagem próprio na maioria das mesas, os NPCs dele não são membros da
// campanha, e a coluna `role` foi substituída pelo `ownerId` na ALE-287.
// Filtrar aqui esconderia da fila o bardo que o mestre também joga.
func (r Roster) PartyCombatants(ctx context.Context, campaignID int64) ([]Combatant, error) {
	rows, err := r.gestureTx.Queries(ctx).ListMembers(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("listar os membros da campanha %d: %w", campaignID, err)
	}
	group := make([]Combatant, 0, len(rows))
	for _, m := range rows {
		group = append(group, Combatant{CharacterID: m.Characterid, Name: m.Charname})
	}
	return group, nil
}

// Queue é a fila de uma sessão, com o store por trás.
type Queue struct {
	roster   Roster
	sessions *session.Store
}

func NewQueue(gestureTx journal.GestureTx, sheets character.Reads, sessions *session.Store) Queue {
	return Queue{roster: NewRoster(gestureTx, sheets), sessions: sessions}
}

// Roster é o montador de linhas, exposto para quem precisa só dele.
func (q Queue) Roster() Roster { return q.roster }

// MaxCopies é o teto de cópias num gesto.
//
// Não é regra do livro: é o que separa "quatro goblins" de um zero a mais que
// enche a fila e o mestre tem de desfazer linha por linha.
const MaxCopies = 12

// JoinCreature põe na fila `copies` linhas sem ficha — o capanga digitado na hora, o NPC do elenco, o verbete do
// bestiário —, todas ou nenhuma.
//
// UMA ENTRADA POR CÓPIA, e quem numera os repetidos é a regra da fila: a tela não pode adivinhar um número que outro
// cliente acabou de usar. Todas entram com a MESMA iniciativa — é o que a mesa faz com um bando.
//
//	state, err := queue.JoinCreature(ctx, 9, initiative.EntryRequest{Label: "Goblin", Initiative: &d20, Kind: "npc"}, 4)
func (q Queue) JoinCreature(
	ctx context.Context, sessionID int64, requested EntryRequest, copies int,
) (*live.SessionRuntimeState, error) {
	if copies < 1 || copies > MaxCopies {
		return nil, fmt.Errorf("quantas %d está fora da faixa de 1 a %d", copies, MaxCopies)
	}
	row, err := q.CreatureRow(requested)
	if err != nil {
		return nil, err
	}
	return q.sessions.JoinQueue(ctx, sessionID, slices.Repeat([]live.InitiativeEntry{row}, copies)...)
}

// CreatureRow é a linha sem ficha conferida e montada, sem entrar em lugar nenhum: é de quem a grava junto de outra
// coisa, como a criatura solta no mapa (`boards.Gestures.JoinOnMap`).
//
//	row, err := queue.CreatureRow(initiative.EntryRequest{Label: "Goblin", Initiative: &d20, Kind: "npc"})
func (q Queue) CreatureRow(requested EntryRequest) (live.InitiativeEntry, error) {
	draft := live.CombatantDraft{Label: requested.Label, Kind: requested.Kind}
	if requested.Initiative != nil {
		draft.Initiative = int(*requested.Initiative)
	}
	if requested.HpMax != nil {
		draft.HP = *requested.HpMax
	}
	if err := live.ValidateCombatantDraft(draft); err != nil {
		return live.InitiativeEntry{}, err
	}
	return q.roster.npcEntry(requested)
}

// BringParty põe na fila, com iniciativa 0, cada combatente que ainda não está lá: todos, ou nenhum
// (`session.Store.BringToQueue`).
func (q Queue) BringParty(
	ctx context.Context, sessionID int64, who []Combatant,
) (*live.SessionRuntimeState, error) {
	entries := make([]live.InitiativeEntry, 0, len(who))
	for _, c := range who {
		entries = append(entries, live.InitiativeEntry{
			Label: c.Name, Initiative: 0, Type: "character", CharacterID: &c.CharacterID,
		})
	}
	return q.sessions.BringToQueue(ctx, sessionID, entries)
}
