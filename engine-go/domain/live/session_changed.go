package live

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// SessionChanged é o RESULTADO de um gesto da sessão: cada parte do estado que ele mudou, como ficou depois
// (decisão do dono: o fato carrega o resultado, e o `applyTo` só atribui).
//
// A parte é uma chave do JSON do estado (`scene`, `round`, `initiative`…), e não um campo escolhido à mão: o
// `DiffSession` compara as chaves, e um campo novo do estado entra no diário sem ninguém lembrar dele. A regra
// que produziu o resultado roda UMA vez, no gesto; refazer a linha do tempo não a chama, e por isso mudar a regra
// amanhã não reescreve o passado.
//
// Gesture é o nome do gesto, para quem LÊ a linha do tempo; refazê-la não o usa.
type SessionChanged struct {
	Gesture string                     `json:"gesture"`
	Parts   map[string]json.RawMessage `json:"parts"`
}

func (SessionChanged) FactKind() string { return "session-changed" }

// applyTo escreve cada parte por cima do estado. A parte que o gesto tirou vem `null`, e some.
func (f SessionChanged) applyTo(st *SessionRuntimeState) error {
	parts, err := stateParts(st)
	if err != nil {
		return err
	}
	for key, value := range f.Parts {
		parts[key] = value
	}
	next, err := stateFromParts(parts)
	if err != nil {
		return fmt.Errorf("o gesto %s deixou partes que não formam uma sessão: %w", f.Gesture, err)
	}
	next.Seq = st.Seq
	*st = *next
	return nil
}

// DiffSession é o fato que leva `before` a `after`, com as partes que mudaram; o segundo valor é falso quando
// nada mudou, e aí não há fato a gravar.
//
//	after := live.DetachedState(before)
//	live.StartScene(after, live.SceneAction)
//	fact, changed, err := live.DiffSession("start-scene", before, after)
func DiffSession(gesture string, before, after *SessionRuntimeState) (SessionChanged, bool, error) {
	was, err := stateParts(before)
	if err != nil {
		return SessionChanged{}, false, err
	}
	is, err := stateParts(after)
	if err != nil {
		return SessionChanged{}, false, err
	}
	changed := map[string]json.RawMessage{}
	for key, value := range is {
		if !bytes.Equal(was[key], value) {
			changed[key] = value
		}
	}
	for key := range was {
		if _, kept := is[key]; !kept {
			changed[key] = json.RawMessage("null")
		}
	}
	if len(changed) == 0 {
		return SessionChanged{}, false, nil
	}
	return SessionChanged{Gesture: gesture, Parts: changed}, true, nil
}

// DetachedState é uma cópia que não divide NADA com o original. O `CloneState` copia só a fila, e a cena, o
// ataque pendente e as listas continuam apontando para o mesmo lugar: mudar a cópia mudaria o "antes" que o
// `DiffSession` compara, e a gênese que o diário grava.
func DetachedState(st *SessionRuntimeState) *SessionRuntimeState {
	raw, err := json.Marshal(st)
	if err != nil {
		panic(fmt.Sprintf("a sessão deixou de virar JSON: %v", err))
	}
	var out SessionRuntimeState
	if err := json.Unmarshal(raw, &out); err != nil {
		panic(fmt.Sprintf("a sessão deixou de voltar do JSON: %v", err))
	}
	if out.Initiative == nil {
		out.Initiative = []InitiativeEntry{}
	}
	out.Seq = st.Seq
	return &out
}

func stateParts(st *SessionRuntimeState) (map[string]json.RawMessage, error) {
	raw, err := json.Marshal(st)
	if err != nil {
		return nil, fmt.Errorf("serializar a sessão: %w", err)
	}
	parts := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return nil, fmt.Errorf("separar as partes da sessão: %w", err)
	}
	return parts, nil
}

func stateFromParts(parts map[string]json.RawMessage) (*SessionRuntimeState, error) {
	raw, err := json.Marshal(parts)
	if err != nil {
		return nil, err
	}
	var next SessionRuntimeState
	if err := json.Unmarshal(raw, &next); err != nil {
		return nil, err
	}
	if next.Initiative == nil {
		next.Initiative = []InitiativeEntry{}
	}
	return &next, nil
}
