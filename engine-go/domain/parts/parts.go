// Package parts compara dois estados e devolve as PARTES que mudaram, e escreve partes por cima de um estado. É
// a máquina do fato de resultado do tabuleiro (ver "fato" no GLOSSARY.md): ele grava no diário o que um gesto
// mudou, e não o pedido, e refazer a linha do tempo só atribui. A sessão usa daqui só a cópia sem nada
// compartilhado (`Detached`): o fato dela tem nome de jogo.
//
// A parte é um campo do estado com o nome que o JSON lhe dá. A tabela das partes sai do próprio tipo, por
// reflexão: um campo novo do estado entra no diário sem ninguém lembrar dele. Uma LISTA COM ID (as peças do
// tabuleiro) vai só nas linhas que mudaram quando a ordem dela não muda.
package parts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// Rows marca uma lista de structs com um campo `ID string` cujas linhas mudadas viajam sozinhas: `List` é a
// parte da lista inteira, e `Changed` a das linhas mudadas, um mapa do id para a linha.
type Rows struct {
	List, Changed string
}

// Shape é a tabela das partes de um tipo de estado.
//
//	var boardShape = parts.ShapeOf[BoardState](parts.Rows{List: "tokens", Changed: "changedTokens"})
//	changed, err := boardShape.Diff(before, after)
type Shape struct {
	stateType reflect.Type
	parts     []part
	byKey     map[string]part
	rows      map[string]Rows // pela parte da lista inteira
	changed   map[string]part // pela parte das linhas mudadas, apontando a lista
}

type part struct {
	key       string
	index     []int
	omitEmpty bool
}

// ShapeOf monta a tabela de `S`. Uma `Rows` que não nomeia uma lista com `ID` é defeito de quem declara, e
// estoura na subida.
func ShapeOf[S any](rows ...Rows) Shape {
	t := reflect.TypeOf((*S)(nil)).Elem()
	sh := Shape{stateType: t, parts: partsOf(t, nil), byKey: map[string]part{}, rows: map[string]Rows{},
		changed: map[string]part{}}
	for _, p := range sh.parts {
		sh.byKey[p.key] = p
	}
	for _, r := range rows {
		list, known := sh.byKey[r.List]
		if !known {
			panic(fmt.Sprintf("parts: %s não tem a parte %q", t, r.List))
		}
		field := t.FieldByIndex(list.index)
		if field.Type.Kind() != reflect.Slice || field.Type.Elem().Kind() != reflect.Struct {
			panic(fmt.Sprintf("parts: a parte %q de %s não é uma lista de structs", r.List, t))
		}
		if id, has := field.Type.Elem().FieldByName("ID"); !has || id.Type.Kind() != reflect.String {
			panic(fmt.Sprintf("parts: as linhas de %q em %s não têm um `ID string`", r.List, t))
		}
		sh.rows[r.List] = r
		sh.changed[r.Changed] = list
	}
	return sh
}

// Keys são todas as partes que um fato pode trazer, com as de linhas mudadas.
func (sh Shape) Keys() []string {
	keys := make([]string, 0, len(sh.parts)+len(sh.changed))
	for _, p := range sh.parts {
		keys = append(keys, p.key)
	}
	for key := range sh.changed {
		keys = append(keys, key)
	}
	return keys
}

// Diff são as partes que levam `before` a `after`, os dois ponteiros para o tipo da tabela; vazio quando nada
// mudou.
func (sh Shape) Diff(before, after any) (map[string]json.RawMessage, error) {
	was, is := sh.state(before), sh.state(after)
	changed := map[string]json.RawMessage{}
	for _, p := range sh.parts {
		// A IGUALDADE PROFUNDA vem antes do JSON, e é só custo: o campo igual por dentro tem o mesmo JSON, e
		// serializar os dois lados de toda parte a cada gesto era metade do custo da comparação. O diferente por
		// dentro ainda passa pelo JSON, porque um `[]` e um `nil` diferem por dentro e não na coluna.
		if reflect.DeepEqual(was.FieldByIndex(p.index).Interface(), is.FieldByIndex(p.index).Interface()) {
			continue
		}
		old, err := p.encode(was)
		if err != nil {
			return nil, err
		}
		now, err := p.encode(is)
		if err != nil {
			return nil, err
		}
		if bytes.Equal(old, now) {
			continue
		}
		if r, keyed := sh.rows[p.key]; keyed {
			rows, sameOrder, err := changedRows(was.FieldByIndex(p.index), is.FieldByIndex(p.index))
			if err != nil {
				return nil, fmt.Errorf("as linhas de %q: %w", p.key, err)
			}
			if sameOrder {
				changed[r.Changed] = rows
				continue
			}
		}
		changed[p.key] = now
	}
	return changed, nil
}

// Apply escreve as partes por cima de `target`, um ponteiro para o tipo da tabela. A parte tirada vem `null`, e
// o campo volta a vazio; as linhas mudadas trocam só as que vieram, pelo id.
func (sh Shape) Apply(target any, changed map[string]json.RawMessage) error {
	state := sh.state(target)
	for key, raw := range changed {
		if list, rows := sh.changed[key]; rows {
			if err := replaceRows(state.FieldByIndex(list.index), raw); err != nil {
				return fmt.Errorf("as linhas mudadas de %q: %w", list.key, err)
			}
			continue
		}
		p, known := sh.byKey[key]
		if !known {
			return fmt.Errorf("a parte %q não existe em %s (as partes vêm do JSON do tipo)", key, sh.stateType)
		}
		field := state.FieldByIndex(p.index)
		value := reflect.New(field.Type())
		if err := json.Unmarshal(raw, value.Interface()); err != nil {
			return fmt.Errorf("a parte %q está ilegível: %w", key, err)
		}
		field.Set(value.Elem())
	}
	return nil
}

// Detached é uma cópia que não divide NADA com o original, pelo JSON. Campo `json:"-"` não vem junto: quem
// tem um copia à mão.
func Detached[S any](st *S) *S {
	raw, err := json.Marshal(st)
	if err != nil {
		panic(fmt.Sprintf("parts: o estado deixou de virar JSON: %v", err))
	}
	var out S
	if err := json.Unmarshal(raw, &out); err != nil {
		panic(fmt.Sprintf("parts: o estado deixou de voltar do JSON: %v", err))
	}
	return &out
}

func (sh Shape) state(ptr any) reflect.Value {
	v := reflect.ValueOf(ptr)
	if v.Kind() != reflect.Pointer || v.Elem().Type() != sh.stateType {
		panic(fmt.Sprintf("parts: esperava *%s, e veio %T", sh.stateType, ptr))
	}
	return v.Elem()
}

// changedRows são as linhas que mudaram, pelo id, quando a lista tem as MESMAS linhas na mesma ordem; quando a
// ordem ou quem está nela mudou, o segundo valor é falso e a lista vai inteira.
func changedRows(before, after reflect.Value) (json.RawMessage, bool, error) {
	if before.Len() != after.Len() {
		return nil, false, nil
	}
	changed := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(""), after.Type().Elem()))
	for i := 0; i < after.Len(); i++ {
		id := after.Index(i).FieldByName("ID")
		if before.Index(i).FieldByName("ID").String() != id.String() {
			return nil, false, nil
		}
		if reflect.DeepEqual(before.Index(i).Interface(), after.Index(i).Interface()) {
			continue
		}
		old, err := json.Marshal(before.Index(i).Interface())
		if err != nil {
			return nil, false, fmt.Errorf("serializar a linha %s de antes: %w", id, err)
		}
		now, err := json.Marshal(after.Index(i).Interface())
		if err != nil {
			return nil, false, fmt.Errorf("serializar a linha %s de depois: %w", id, err)
		}
		if !bytes.Equal(old, now) {
			changed.SetMapIndex(id, after.Index(i))
		}
	}
	raw, err := json.Marshal(changed.Interface())
	if err != nil {
		return nil, false, fmt.Errorf("serializar as linhas mudadas: %w", err)
	}
	return raw, true, nil
}

func replaceRows(list reflect.Value, raw json.RawMessage) error {
	changed := reflect.New(reflect.MapOf(reflect.TypeOf(""), list.Type().Elem()))
	if err := json.Unmarshal(raw, changed.Interface()); err != nil {
		return fmt.Errorf("ilegíveis: %w", err)
	}
	rows := reflect.MakeSlice(list.Type(), list.Len(), list.Len())
	reflect.Copy(rows, list)
	iter := changed.Elem().MapRange()
	for iter.Next() {
		id := iter.Key().String()
		at := -1
		for i := 0; i < rows.Len(); i++ {
			if rows.Index(i).FieldByName("ID").String() == id {
				at = i
				break
			}
		}
		if at < 0 {
			return fmt.Errorf("a linha %s mudou, e ela não está na lista", id)
		}
		rows.Index(at).Set(iter.Value())
	}
	list.Set(rows)
	return nil
}

// encode é o JSON do campo, com o vazio de `omitempty` lido como ausente: um `[]` que vira `nil` não muda o
// estado gravado, e não pode virar fato.
func (p part) encode(state reflect.Value) (json.RawMessage, error) {
	field := state.FieldByIndex(p.index)
	if p.omitEmpty && omittedWhenEmpty(field) {
		return json.RawMessage("null"), nil
	}
	raw, err := json.Marshal(field.Interface())
	if err != nil {
		return nil, fmt.Errorf("serializar a parte %q: %w", p.key, err)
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

func partsOf(t reflect.Type, prefix []int) []part {
	var found []part
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		index := append(slices.Clone(prefix), i)
		tag := field.Tag.Get("json")
		if tag == "-" || !field.IsExported() {
			continue
		}
		if field.Anonymous && tag == "" {
			found = append(found, partsOf(field.Type, index)...)
			continue
		}
		name, options, _ := strings.Cut(tag, ",")
		if name == "" {
			name = field.Name
		}
		found = append(found, part{key: name, index: index, omitEmpty: strings.Contains(options, "omitempty")})
	}
	return found
}
