package ui

import (
	"bytes"
	"encoding/json"
)

// SignalPatch é o remendo de sinais que um gesto escreve no Datastar: o nome do sinal e o JSON do valor, já
// escrito.
//
// É um MAPA e não um struct por gesto porque o remendo é parcial: o sinal AUSENTE é "não mexa", e o que se
// escreve vazio é "limpe". Uma mutação da Mesa escreve as chaves dela num remendo que o comando compartilha,
// e há sinal de nome calculado (um par por condição no editor de regra da mesa). Um struct precisaria de um
// ponteiro com `omitempty` por chave, e não teria campo para o nome calculado.
//
// Os valores entram pelos setters, que dizem o tipo de cada sinal. O de LISTA troca nil por `[]`: ver
// "Sinal de LISTA nunca recebe null" no datastar.md.
//
//	patch := ui.SignalPatch{}.Text("notes_error", "").List("delivery_improvements", chosen)
//	_ = sse.MarshalAndPatchSignals(patch)
type SignalPatch map[string]json.RawMessage

// Text escreve um sinal de texto. `""` limpa o sinal.
func (p SignalPatch) Text(name, value string) SignalPatch { return setSimple(p, name, value) }

// Number escreve um sinal numérico.
func (p SignalPatch) Number(name string, value int) SignalPatch { return setSimple(p, name, value) }

// Flag escreve um sinal booleano.
func (p SignalPatch) Flag(name string, value bool) SignalPatch { return setSimple(p, name, value) }

// List escreve um sinal de lista de texto, e nunca `null`.
func (p SignalPatch) List(name string, values []string) SignalPatch {
	if values == nil {
		values = []string{}
	}
	return setSimple(p, name, values)
}

// simpleSignal são os tipos cujo `json.Marshal` não tem como falhar: texto, número, booleano e lista de
// texto não têm valor que o JSON recuse. É por isso que o erro dele se descarta aqui, e só aqui.
type simpleSignal interface {
	string | int | bool | []string
}

func setSimple[T simpleSignal](p SignalPatch, name string, value T) SignalPatch {
	written, _ := json.Marshal(value)
	p[name] = written
	return p
}

// SetComposite escreve um sinal de forma composta — um struct, uma lista de structs —, e devolve o erro do
// JSON, que aqui pode acontecer.
//
// É função, e não método, porque método em Go não tem parâmetro de tipo.
func SetComposite[T any](p SignalPatch, name string, value T) error {
	written, err := json.Marshal(value)
	if err != nil {
		return err
	}
	p[name] = written
	return nil
}

// ChangedFrom é o que este remendo escreve de diferente do `before`: só os sinais que o servidor mudou.
//
// A comparação é pelo JSON escrito, e ela é exata quando os dois lados saem do mesmo tipo pelo mesmo
// caminho, como o rascunho antes e depois de o servidor acertá-lo.
func (p SignalPatch) ChangedFrom(before SignalPatch) SignalPatch {
	moved := SignalPatch{}
	for name, value := range p {
		if !bytes.Equal(before[name], value) {
			moved[name] = value
		}
	}
	return moved
}

// Merge escreve no remendo os sinais do `extra`, por cima dos que ele já tinha.
func (p SignalPatch) Merge(extra SignalPatch) SignalPatch {
	for name, value := range extra {
		p[name] = value
	}
	return p
}
