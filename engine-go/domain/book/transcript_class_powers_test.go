package book

import (
	"encoding/json"
	"reflect"
	"testing"

	"t20engine/domain/catalog"
	"t20engine/domain/catalog/transcript"
)

// OS PODERES DE CLASSE RESOLVIDOS EM GO SÃO OS MESMOS DA RESOLUÇÃO PELO JSON. O oráculo é a resolução que o book
// fazia antes de ler o livro em Go: cada concessão fundida sobre o verbete que ela aponta, chave por chave, com a
// chave da concessão vencendo. Ele compara a lista inteira e aponta o primeiro verbete que difere.
func TestTheClassPowersResolvedInGoMatchTheJSONResolution(t *testing.T) {
	want := classPowersResolvedFromJSON(t)
	if len(want) == 0 {
		t.Fatal("a resolução pelo JSON veio vazia: o oráculo não compararia nada")
	}
	if got := classPowersFromTranscript(); !reflect.DeepEqual(got, want) {
		t.Errorf("os poderes de classe resolvidos em Go diferem da resolução pelo JSON — %s", transcript.FirstDifference(got, want))
	}
}

func classPowersResolvedFromJSON(t *testing.T) []ClassPower {
	t.Helper()
	raw, ok := catalog.Resource("class-powers")
	if !ok {
		t.Fatal("o recurso class-powers não existe")
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatalf("ler o class-powers: %v", err)
	}
	entryByUID := map[string]map[string]json.RawMessage{}
	for _, row := range rows {
		if _, isGrant := row["className"]; isGrant {
			continue
		}
		if uid := textOf(row["uid"]); uid != "" {
			entryByUID[uid] = row
		}
	}
	var merged []map[string]json.RawMessage
	for _, row := range rows {
		if _, isGrant := row["className"]; !isGrant {
			continue
		}
		entry := entryByUID[textOf(row["powerUid"])]
		if entry == nil {
			merged = append(merged, row)
			continue
		}
		both := make(map[string]json.RawMessage, len(entry)+len(row))
		for k, v := range entry {
			both[k] = v
		}
		for k, v := range row {
			both[k] = v
		}
		merged = append(merged, both)
	}
	resolved, err := json.Marshal(merged)
	if err != nil {
		t.Fatalf("serializar a resolução: %v", err)
	}
	var powers []ClassPower
	if err := json.Unmarshal(resolved, &powers); err != nil {
		t.Fatalf("a resolução não cabe na book.ClassPower: %v", err)
	}
	return powers
}

func textOf(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}
