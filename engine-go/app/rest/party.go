package rest

import (
	"context"
	"fmt"

	"t20engine/infra/events"
	"t20engine/infra/journal"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/app/session"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
)

// Party são os mesmos gestos, aplicados ao GRUPO INTEIRO pelo mestre.
//
// # Tudo-ou-nada, e a recusa diz qual ficha
//
// Todas as fichas e a sessão entram num commit só (decisão do dono, ADR 0002). Aqui era melhor-esforço contado: a
// ficha que falhava não impedia as outras, e o ack dizia "3 de 5". Só que descansar SOMA ao PV atual, então o
// segundo clique, dado para alcançar as duas que faltavam, curava de novo as três que já tinham dormido.
type Party struct {
	gestureTx journal.GestureTx
	sessions  *session.Store
	catalogs  *engine.Catalogs
	access    session.Access
	// sheetChanged avisa cada ficha que o gesto mudou, pelo mesmo caminho dos comandos da ficha: a ficha aberta, a
	// mesa e a medida das peças dela.
	sheetChanged func(context.Context, int64)
}

func NewParty(
	gestureTx journal.GestureTx, sessions *session.Store, catalogs *engine.Catalogs,
	sheetChanged func(context.Context, int64),
) Party {
	return Party{
		gestureTx: gestureTx, sessions: sessions, catalogs: catalogs,
		access: session.NewAccess(gestureTx), sheetChanged: sheetChanged,
	}
}

// StartScene é o gesto "Iniciar cena" INTEIRO: a cena abre E o grupo recebe o que COMEÇA com ela. Com outra em curso,
// ela a encerra (p252), e o que durava por aquela acaba antes na ficha.
func (p Party) StartScene(
	ctx context.Context, who app.Caller, campaignID, sessionID int64, kind live.SceneKind,
) (*live.SessionRuntimeState, error) {
	return p.decide(ctx, who, campaignID, sessionID, partyGesture{
		event: events.SceneStarted{SessionID: sessionID}, verb: "começar a cena",
		onSheet: func(s *live.SessionRuntimeState, d *sheet.Decision) error {
			if s.InScene() {
				if err := d.EndScene(p.catalogs); err != nil {
					return err
				}
			}
			return d.BeginScene()
		},
		onSession: func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return live.StartScene(s, kind) },
	})
}

// EndScene é o gesto "Encerrar cena" INTEIRO: a duração "cena" acaba para o grupo E a fila volta ao começo.
//
// Os dois moram no mesmo gesto porque um sem o outro é o defeito: a fila zerada com as bênçãos vivas na ficha, e o
// botão parecendo ter funcionado.
func (p Party) EndScene(
	ctx context.Context, who app.Caller, campaignID, sessionID int64,
) (*live.SessionRuntimeState, error) {
	return p.decide(ctx, who, campaignID, sessionID, partyGesture{
		event: events.SceneEnded{SessionID: sessionID}, verb: "encerrar a cena",
		onSheet:   p.endsTheScene,
		onSession: live.EndScene,
	})
}

// ExpireScene é a MESMA expiração, sem mexer na fila — o botão "Expirar efeitos · cena" do rodapé.
func (p Party) ExpireScene(
	ctx context.Context, who app.Caller, campaignID, sessionID int64,
) (*live.SessionRuntimeState, error) {
	return p.decide(ctx, who, campaignID, sessionID, partyGesture{
		event: events.VitalsChanged{SessionID: sessionID}, verb: "expirar os efeitos de cena",
		onSheet: p.endsTheScene,
	})
}

func (p Party) endsTheScene(_ *live.SessionRuntimeState, d *sheet.Decision) error {
	return d.EndScene(p.catalogs)
}

// RestForTheDay encerra o dia de cada ficha e dá a noite de sono. A sessão não muda: o PV e o PM moram na ficha, e a
// fila os busca lá.
func (p Party) RestForTheDay(
	ctx context.Context, who app.Caller, campaignID, sessionID int64, condition string,
) (*live.SessionRuntimeState, error) {
	return p.decide(ctx, who, campaignID, sessionID, partyGesture{
		event: events.VitalsChanged{SessionID: sessionID}, verb: "descansar",
		onSheet: func(_ *live.SessionRuntimeState, d *sheet.Decision) error {
			if err := d.EndDay(p.catalogs); err != nil {
				return err
			}
			return d.NightRest(condition)
		},
	})
}

// partyGesture é um gesto do grupo: o que ele faz com cada ficha e, depois de todas, com a sessão. O `verb` completa
// a recusa: "Ladino não pôde descansar".
type partyGesture struct {
	event     events.Event
	verb      string
	onSheet   func(*live.SessionRuntimeState, *sheet.Decision) error
	onSession func(*live.SessionRuntimeState) ([]live.SessionFact, error)
}

// decide confere que quem pede mestra a mesa, decide sobre a ficha de cada membro e sobre a sessão, e grava tudo num
// commit.
func (p Party) decide(
	ctx context.Context, who app.Caller, campaignID, sessionID int64, gesture partyGesture,
) (*live.SessionRuntimeState, error) {
	if _, err := p.access.GM(ctx, who, campaignID, sessionID); err != nil {
		return nil, err
	}
	return p.sessions.DecideWith(ctx, sessionID, gesture.event,
		func(s *live.SessionRuntimeState) ([]live.SessionFact, session.Beside, error) {
			members, err := p.members(ctx, campaignID)
			if err != nil {
				return nil, nil, err
			}
			sheets := character.NewOpenSheets(p.gestureTx, p.catalogs, p.sheetChanged)
			for _, member := range members {
				decision, err := sheets.Decision(ctx, member.characterID)
				if err == nil {
					err = gesture.onSheet(s, decision)
				}
				if err != nil {
					return nil, nil, fmt.Errorf("%s não pôde %s, e nada mudou para ninguém: %w", member.name, gesture.verb, err)
				}
			}
			if gesture.onSession == nil {
				return nil, sheets.Record, nil
			}
			facts, err := gesture.onSession(s)
			return facts, sheets.Record, err
		})
}

// partyMember é a ficha de um membro da campanha, com o nome que a recusa diz.
type partyMember struct {
	characterID int64
	name        string
}

// members são as fichas dos membros da campanha — o conjunto que um gesto do grupo percorre.
//
// SEM filtro de papel: o mestre não tem personagem próprio na maioria das
// mesas, os NPCs dele não são membros da campanha, e a coluna `role` foi
// substituída pelo `ownerId` na ALE-287.
func (p Party) members(ctx context.Context, campaignID int64) ([]partyMember, error) {
	rows, err := p.gestureTx.Queries(ctx).ListMembers(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("listar os membros da campanha %d: %w", campaignID, err)
	}
	members := make([]partyMember, 0, len(rows))
	for _, m := range rows {
		members = append(members, partyMember{characterID: m.Characterid, name: m.Charname})
	}
	return members, nil
}
