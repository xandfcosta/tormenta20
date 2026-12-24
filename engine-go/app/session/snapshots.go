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
	// Load devolve a sessão refeita da linha do tempo, que é sobre o que o comando decide. Fora de comando ela sai
	// do pool de leitura; dentro de um, é a mesma para o comando inteiro.
	Load(ctx context.Context, sessionID int64) (*RebuiltSession, error)
	// Record grava os fatos que o comando decidiu sobre `decidedOn`, e a projeção deles, e devolve a mesa gravada.
	// Se a sessão andou desde a decisão, recusa com `journal.ErrTimelineMoved` sem gravar nada. Sem fato, ou com
	// fatos que não mudam a mesa, não grava nada.
	//
	// Ele SÓ se chama de dentro de uma transação de gesto (`Store.DecideWith`), que é quem põe as duas gravações no mesmo
	// commit.
	Record(ctx context.Context, sessionID int64, decidedOn *RebuiltSession,
		facts []live.SessionFact) (*live.SessionRuntimeState, error)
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

func (sn storedSnapshots) write(ctx context.Context, sessionID int64, blob []byte) error {
	if err := sn.gestureTx.Queries(ctx).ResetSessionTracker(ctx, sqlcgen.ResetSessionTrackerParams{
		RuntimeState: string(blob), UpdatedAt: dbvalue.NowISO(), ID: sessionID,
	}); err != nil {
		return fmt.Errorf("gravar a mesa da sessão %d: %w", sessionID, err)
	}
	return nil
}

func (sn storedSnapshots) Load(ctx context.Context, sessionID int64) (*RebuiltSession, error) {
	return sessionRecorder.Load(ctx, sn.gestureTx.Queries(ctx), sessionID)
}

func (sn storedSnapshots) Record(ctx context.Context, sessionID int64, decidedOn *RebuiltSession,
	facts []live.SessionFact) (*live.SessionRuntimeState, error) {
	after := live.DetachedState(decidedOn.Live)
	if err := live.AppliedTo(after)(facts, nil); err != nil {
		return nil, err
	}
	// O GESTO QUE NÃO MUDOU NADA NÃO GRAVA NADA, nem quando a regra decidiu um fato: marcar de novo a linha com a
	// mesma magia decide a mesma marca.
	same, err := sameTable(decidedOn.Live, after)
	if err != nil {
		return nil, err
	}
	if same {
		// Mas ele pode ter mudado o que se grava ao lado — a pancada na ficha de quem está na fila —, decidido sobre
		// esta mesa: se ela andou, o gesto decide de novo.
		return after, sessionRecorder.ConfirmUnmoved(ctx, sn.gestureTx.Queries(ctx), decidedOn)
	}
	written, err := json.Marshal(after)
	if err != nil {
		return nil, fmt.Errorf("serializar a mesa da sessão %d: %w", sessionID, err)
	}
	recorded := make([]journal.Fact, len(facts))
	for i, fact := range facts {
		recorded[i] = fact
	}
	if err := sessionRecorder.Record(ctx, sn.gestureTx.Queries(ctx), decidedOn, recorded...); err != nil {
		return nil, err
	}
	if err := sn.write(ctx, sessionID, written); err != nil {
		return nil, err
	}
	return after, nil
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
	parsed.LeaveVitalsToTheSheets()
	return &parsed
}
