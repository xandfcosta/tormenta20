package live

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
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

// applyTo escreve cada parte por cima do estado, campo a campo. A parte que o gesto tirou vem `null`, e o campo
// volta a vazio. As `entries` trocam só as linhas que vieram, pelo id.
func (f GestureResult) applyTo(st *SessionRuntimeState) error {
	target := reflect.ValueOf(st).Elem()
	for key, raw := range f.Parts {
		if key == changedEntriesKey {
			if err := replaceEntries(st, raw); err != nil {
				return fmt.Errorf("o gesto %s: %w", f.Gesture, err)
			}
			continue
		}
		part, known := sessionPartByKey[key]
		if !known {
			return fmt.Errorf("o gesto %s mudou a parte %q, que a sessão não tem (as partes vêm do JSON de "+
				"SessionRuntimeState)", f.Gesture, key)
		}
		field := target.FieldByIndex(part.index)
		value := reflect.New(field.Type())
		if err := json.Unmarshal(raw, value.Interface()); err != nil {
			return fmt.Errorf("o gesto %s deixou a parte %q ilegível: %w", f.Gesture, key, err)
		}
		field.Set(value.Elem())
	}
	st.FillEmptyQueue()
	return nil
}

// changedEntriesKey é a parte das LINHAS mudadas da fila, quando a ordem dela não mudou: o PV de uma linha não
// leva a fila inteira para o diário.
const changedEntriesKey = "entries"

func replaceEntries(st *SessionRuntimeState, raw json.RawMessage) error {
	var changed map[string]InitiativeEntry
	if err := json.Unmarshal(raw, &changed); err != nil {
		return fmt.Errorf("as linhas mudadas estão ilegíveis: %w", err)
	}
	queue := slices.Clone(st.Initiative)
	for id, entry := range changed {
		at := slices.IndexFunc(queue, func(e InitiativeEntry) bool { return e.ID == id })
		if at < 0 {
			return fmt.Errorf("a linha %s mudou, e ela não está na fila", id)
		}
		queue[at] = entry
	}
	st.Initiative = queue
	return nil
}

// DiffSession é o fato que leva `before` a `after`, com as partes que mudaram; o segundo valor é falso quando
// nada mudou, e aí não há fato a gravar.
//
//	after := live.DetachedState(before)
//	live.StartScene(after, live.SceneAction)
//	fact, changed, err := live.DiffSession("start-scene", before, after)
func DiffSession(gesture string, before, after *SessionRuntimeState) (GestureResult, bool, error) {
	was, is := reflect.ValueOf(before).Elem(), reflect.ValueOf(after).Elem()
	changed := map[string]json.RawMessage{}
	for _, part := range sessionParts {
		// A IGUALDADE PROFUNDA vem antes do JSON, e é só custo: o campo igual por dentro tem o mesmo JSON, e
		// serializar os dois lados de toda parte a cada gesto era metade do custo do DiffSession. O diferente por
		// dentro ainda passa pelo JSON, porque um `[]` e um `nil` diferem por dentro e não na coluna.
		if reflect.DeepEqual(was.FieldByIndex(part.index).Interface(), is.FieldByIndex(part.index).Interface()) {
			continue
		}
		old, err := part.encode(was)
		if err != nil {
			return GestureResult{}, false, err
		}
		now, err := part.encode(is)
		if err != nil {
			return GestureResult{}, false, err
		}
		if bytes.Equal(old, now) {
			continue
		}
		if part.key == "initiative" {
			entries, sameOrder, err := changedEntries(before.Initiative, after.Initiative)
			if err != nil {
				return GestureResult{}, false, err
			}
			if sameOrder {
				changed[changedEntriesKey] = entries
				continue
			}
		}
		changed[part.key] = now
	}
	if len(changed) == 0 {
		return GestureResult{}, false, nil
	}
	return GestureResult{Gesture: gesture, Parts: changed}, true, nil
}

// changedEntries são as linhas que mudaram, pelo id, quando a fila tem as MESMAS linhas na mesma ordem; quando a
// ordem ou quem está nela mudou, o segundo valor é falso e a fila vai inteira.
func changedEntries(before, after []InitiativeEntry) (json.RawMessage, bool, error) {
	if len(before) != len(after) {
		return nil, false, nil
	}
	changed := map[string]InitiativeEntry{}
	for i := range after {
		if before[i].ID != after[i].ID {
			return nil, false, nil
		}
		if reflect.DeepEqual(before[i], after[i]) {
			continue
		}
		old, err := json.Marshal(before[i])
		if err != nil {
			return nil, false, fmt.Errorf("serializar a linha %s de antes: %w", before[i].ID, err)
		}
		now, err := json.Marshal(after[i])
		if err != nil {
			return nil, false, fmt.Errorf("serializar a linha %s de depois: %w", after[i].ID, err)
		}
		if !bytes.Equal(old, now) {
			changed[after[i].ID] = after[i]
		}
	}
	raw, err := json.Marshal(changed)
	if err != nil {
		return nil, false, fmt.Errorf("serializar as linhas mudadas: %w", err)
	}
	return raw, true, nil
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
	out.FillEmptyQueue()
	out.Seq = st.Seq
	return &out
}

// sessionPart é um campo do estado como o JSON o chama. A tabela se monta uma vez, do próprio tipo: um campo
// novo do estado entra no diário sem ninguém lembrar dele.
type sessionPart struct {
	key       string
	index     []int
	omitEmpty bool
}

// encode é o JSON do campo, com o vazio de `omitempty` lido como ausente: um `[]` que vira `nil` não muda a
// sessão gravada, e não pode virar fato.
func (p sessionPart) encode(state reflect.Value) (json.RawMessage, error) {
	field := state.FieldByIndex(p.index)
	if p.omitEmpty && omittedWhenEmpty(field) {
		return json.RawMessage("null"), nil
	}
	raw, err := json.Marshal(field.Interface())
	if err != nil {
		return nil, fmt.Errorf("serializar a parte %q da sessão: %w", p.key, err)
	}
	return raw, nil
}

// omittedWhenEmpty é o vazio que o `omitempty` do encoding/json tira do JSON: o zero, e a lista ou o mapa sem
// nada, mesmo não-nil.
func omittedWhenEmpty(field reflect.Value) bool {
	if field.Kind() == reflect.Slice || field.Kind() == reflect.Map {
		return field.Len() == 0
	}
	return field.IsZero()
}

var sessionParts = partsOf(reflect.TypeOf(SessionRuntimeState{}), nil)

var sessionPartByKey = func() map[string]sessionPart {
	byKey := map[string]sessionPart{}
	for _, part := range sessionParts {
		byKey[part.key] = part
	}
	return byKey
}()

func partsOf(t reflect.Type, prefix []int) []sessionPart {
	var parts []sessionPart
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		index := append(slices.Clone(prefix), i)
		tag := field.Tag.Get("json")
		if tag == "-" || !field.IsExported() {
			continue
		}
		if field.Anonymous && tag == "" {
			parts = append(parts, partsOf(field.Type, index)...)
			continue
		}
		name, options, _ := strings.Cut(tag, ",")
		if name == "" {
			name = field.Name
		}
		parts = append(parts, sessionPart{key: name, index: index, omitEmpty: strings.Contains(options, "omitempty")})
	}
	return parts
}
