package ui

import (
	"encoding/json"
	"testing"
)

// O remendo escreve cada sinal com o tipo dele, e a LISTA nunca sai `null`: o Datastar manda um sinal
// `null` como `""`, e o `[]string` do struct que o lê recusa o corpo inteiro (ver datastar.md).
func TestTheSignalPatchWritesEachKindAndNeverANullList(t *testing.T) {
	patch := SignalPatch{}.
		Text("notes", "a ponte").
		Number("new_hp", 0).
		Flag("draft_open", false).
		List("delivery_improvements", nil)
	written, err := json.Marshal(patch)
	if err != nil {
		t.Fatalf("o remendo não se escreveu: %v", err)
	}
	want := `{"delivery_improvements":[],"draft_open":false,"new_hp":0,"notes":"a ponte"}`
	if string(written) != want {
		t.Errorf("o remendo saiu %s; want %s", written, want)
	}
}

// O sinal composto (um struct, uma lista de structs) vai com a forma do JSON dele.
func TestTheSignalPatchWritesACompositeSignal(t *testing.T) {
	type label struct {
		Text string `json:"t"`
		X    int    `json:"x"`
	}
	patch := SignalPatch{}
	if err := SetComposite(patch, "preview_labels", []label{{"3m", 2}}); err != nil {
		t.Fatalf("o sinal composto não se escreveu: %v", err)
	}
	if got := string(patch["preview_labels"]); got != `[{"t":"3m","x":2}]` {
		t.Errorf("os rótulos saíram %s", got)
	}
}

// Volta ao navegador só o que o servidor MUDOU: devolver o pedido inteiro desfaria o que a pessoa
// escreveu enquanto a resposta vinha.
func TestTheSignalPatchKeepsOnlyWhatMoved(t *testing.T) {
	asked := SignalPatch{}.Text("table_rule_name", "Fúria").Number("table_rule_amount", 2).Text("table_rule_god", "")
	answered := SignalPatch{}.Text("table_rule_name", "Fúria").Number("table_rule_amount", 3).Text("table_rule_god", "")
	moved := answered.ChangedFrom(asked)
	if len(moved) != 1 || string(moved["table_rule_amount"]) != "3" {
		t.Errorf("voltou %v; want só o table_rule_amount em 3", moved)
	}
}
