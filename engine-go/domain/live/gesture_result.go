package live

import (
	"encoding/json"
	"fmt"

	"t20engine/infra/parts"
)

// GestureResult é o RESULTADO de um gesto da sessão: cada parte do estado que ele mudou, como ficou depois
// (decisão do dono: o fato carrega o resultado, e o `applyTo` só atribui).
//
// A parte é um campo do estado com o nome que o JSON lhe dá (`scene`, `round`…), e a tabela das partes sai do
// próprio tipo: um campo novo do estado entra no diário sem ninguém lembrar dele. A fila é a exceção: quando a
// ordem dela não muda, vão só as linhas mudadas (`entries`). A regra que produziu o resultado roda UMA vez, no
// gesto; refazer a linha do tempo não a chama, e por isso mudar a regra amanhã não reescreve o passado.
//
// Gesture é o nome do gesto (o método do `Store`, em kebab-case), para quem LÊ a linha do tempo; refazê-la não o
// usa.
type GestureResult struct {
	Gesture string                     `json:"gesture"`
	Parts   map[string]json.RawMessage `json:"parts"`
}

func (GestureResult) FactKind() string { return "gesture-result" }

// sessionShape é a tabela das partes da sessão; a fila vai só nas linhas mudadas (`entries`) quando a ordem
// dela não muda.
var sessionShape = parts.ShapeOf[SessionRuntimeState](parts.Rows{List: "initiative", Changed: "entries"})

// applyTo escreve cada parte por cima do estado (ver `parts.Shape.Apply`).
func (f GestureResult) applyTo(st *SessionRuntimeState) error {
	if err := sessionShape.Apply(st, f.Parts); err != nil {
		return fmt.Errorf("o gesto %s: %w", f.Gesture, err)
	}
	st.FillEmptyQueue()
	return nil
}

// DiffSession é o fato que leva `before` a `after`, com as partes que mudaram; o segundo valor é falso quando
// nada mudou, e aí não há fato a gravar.
//
//	after := live.DetachedState(before)
//	err := live.PatchEntryVitals(after, entryID, hp, mp, 0)
//	fact, changed, err := live.DiffSession("patch-vitals", before, after)
func DiffSession(gesture string, before, after *SessionRuntimeState) (GestureResult, bool, error) {
	changed, err := sessionShape.Diff(before, after)
	if err != nil || len(changed) == 0 {
		return GestureResult{}, false, err
	}
	return GestureResult{Gesture: gesture, Parts: changed}, true, nil
}

// DetachedState é uma cópia que não divide NADA com o original. O `CloneState` copia só a fila, e a cena, o
// ataque pendente e as listas continuam apontando para o mesmo lugar: mudar a cópia mudaria o "antes" que o
// `DiffSession` compara, e a gênese que o diário grava.
func DetachedState(st *SessionRuntimeState) *SessionRuntimeState {
	out := parts.Detached(st)
	out.FillEmptyQueue()
	out.Seq = st.Seq
	return out
}
