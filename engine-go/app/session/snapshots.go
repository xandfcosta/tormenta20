package session

import (
	"context"
	"encoding/json"
	"fmt"

	"t20engine/domain/live"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O RETRATO DA MESA NO BANCO, e o banco é a FONTE DA VERDADE (ALE-371).
//
// Aqui morava um `Persist` best-effort: a mutação mudava a memória, a mesa via
// a rodada avançar, e a gravação saía numa goroutine que podia falhar depois —
// daí existirem uma marca de sujeira e um aviso na tela. Agora a gravação mora
// DENTRO da mutação: o que não pôde ser gravado não aconteceu, e quem clicou
// recebe a recusa em vez de ver na tela um turno que o disco recusou.

// SessionSnapshots é a porta do retrato. Ela fala tipo de DOMÍNIO, não blob: o
// formato gravado é problema de quem implementa.
type SessionSnapshots interface {
	// Read devolve a mesa gravada. Sessão que não existe é erro — inventar uma
	// vazia foi o defeito da ALE-369.
	Read(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error)
	// LiveWithCharacter devolve as sessões não encerradas com este personagem na fila.
	LiveWithCharacter(ctx context.Context, characterID int64) ([]int64, error)
	// Record lê a sessão, deixa `decide` decidir os fatos contra ela, aplica-os e grava a projeção e os
	// fatos. Sem fato, não grava nada: o gesto não mudou a sessão.
	//
	// Ele SÓ se chama de dentro do gesto da Mesa (`Store.lockedGesture`), que é quem põe as duas gravações no
	// mesmo commit. E o `decide` só pode escrever pela transação dele: o do `NextTurn` expira efeitos, paga manutenção e abre o teste de
	// sangramento na ficha, e a ficha escrita por outra conexão bate na trava da transação aberta e espera o
	// `busy_timeout` inteiro (o tempo da falha segue o limite, medido).
	//
	// O que serializa os gestos é a trava do store, que é do PROCESSO — e o app é um processo só. Ler aqui, e
	// não de um cache, é o que garante que a decisão parta do que está gravado.
	Record(ctx context.Context, sessionID int64,
		decide func(*live.SessionRuntimeState) ([]live.SessionFact, error)) (*live.SessionRuntimeState, error)
}

// NewSnapshots é o retrato no SQLite deste app.
func NewSnapshots(gestureTx journal.GestureTx) SessionSnapshots {
	return storedSnapshots{gestureTx: gestureTx}
}

type storedSnapshots struct {
	gestureTx journal.GestureTx
}

func (sn storedSnapshots) Read(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	blob, err := sn.readBlob(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return parseRuntimeBlob(blob), nil
}

func (sn storedSnapshots) readBlob(ctx context.Context, sessionID int64) (string, error) {
	row, err := sn.gestureTx.Queries(ctx).GetSession(ctx, sessionID)
	if err != nil {
		return "", fmt.Errorf("ler do banco a mesa da sessão %d: %w", sessionID, err)
	}
	return row.Runtimestate, nil
}

// LiveWithCharacter lê a fila de cada sessão NÃO ENCERRADA e devolve as que têm o personagem. Uma vez
// só por sessão, mesmo com ele duas vezes na fila (o mestre pôs a ficha e o jogador entrou sozinho).
func (sn storedSnapshots) LiveWithCharacter(ctx context.Context, characterID int64) ([]int64, error) {
	rows, err := sn.gestureTx.Queries(ctx).ListLiveSessionStates(ctx)
	if err != nil {
		return nil, fmt.Errorf("ler as sessões em andamento: %w", err)
	}
	var found []int64
	for _, row := range rows {
		for _, entry := range parseRuntimeBlob(row.Runtimestate).Initiative {
			if entry.CharacterID != nil && *entry.CharacterID == characterID {
				found = append(found, row.ID)
				break
			}
		}
	}
	return found, nil
}

func (sn storedSnapshots) write(ctx context.Context, sessionID int64, blob []byte) error {
	if err := sn.gestureTx.Queries(ctx).ResetSessionTracker(ctx, sqlcgen.ResetSessionTrackerParams{
		RuntimeState: string(blob), UpdatedAt: dbvalue.NowISO(), ID: sessionID,
	}); err != nil {
		return fmt.Errorf("gravar a mesa da sessão %d: %w", sessionID, err)
	}
	return nil
}

func (sn storedSnapshots) Record(ctx context.Context, sessionID int64,
	decide func(*live.SessionRuntimeState) ([]live.SessionFact, error)) (*live.SessionRuntimeState, error) {
	// O "antes" fica no texto lido, e não numa cópia: ele só serve à gênese, que é a primeira gravação da linha
	// do tempo e não o caso comum, e copiar a sessão a cada gesto era o maior custo medido do Record.
	blob, err := sn.readBlob(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	state := parseRuntimeBlob(blob)
	facts, err := decide(state)
	if err != nil {
		return nil, err
	}
	if len(facts) == 0 {
		return state, nil
	}
	for _, fact := range facts {
		if err := live.ApplySessionFact(state, fact); err != nil {
			return nil, err
		}
	}
	written, err := json.Marshal(state)
	if err != nil {
		return nil, fmt.Errorf("serializar a mesa da sessão %d: %w", sessionID, err)
	}
	// O GESTO QUE NÃO MUDOU NADA NÃO GRAVA NADA, nem quando a regra decidiu um fato: marcar de novo a linha com a
	// mesma magia decide a mesma marca. O texto gravado sai deste mesmo `json.Marshal`, e por isso a sessão igual
	// dá o mesmo texto; a gravada num formato antigo difere uma vez, e é regravada.
	if string(written) == blob {
		return state, nil
	}
	if err := sn.write(ctx, sessionID, written); err != nil {
		return nil, err
	}
	recorded := make([]journal.Fact, len(facts))
	for i, fact := range facts {
		recorded[i] = fact
	}
	if err := journal.Append(ctx, sn.gestureTx.Queries(ctx), journal.SessionTimeline(sessionID),
		func() (journal.Fact, error) { return live.SessionGenesis{State: *parseRuntimeBlob(blob)}, nil },
		recorded...); err != nil {
		return nil, err
	}
	return state, nil
}

// parseRuntimeBlob lê um blob gravado e cai para um rastreador vazio quando ele
// vem malformado. Os blobs são sempre completos (o nosso Marshal e o default da
// coluna carregam rodada e turno), então não há campo parcial a preencher.
func parseRuntimeBlob(blob string) *live.SessionRuntimeState {
	if blob == "" {
		return live.EmptyRuntimeState()
	}
	var parsed live.SessionRuntimeState
	if err := json.Unmarshal([]byte(blob), &parsed); err != nil {
		return live.EmptyRuntimeState()
	}
	parsed.FillEmptyQueue()
	parsed.AdoptLegacyExtendedTest()
	return &parsed
}
