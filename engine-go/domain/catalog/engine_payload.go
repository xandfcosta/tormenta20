package catalog

import (
	"encoding/json"
	"fmt"
	"sync"
)

// EnginePayload monta, a partir dos arquivos embutidos, o JSON que o
// `engine.PrimeEngineCatalogs` lê.
//
// O motor calculava a ficha de um despejo em disco (`parity/_catalogs.json`)
// mantido à mão ao lado destes arquivos; as duas cópias carregavam a mesma
// coisa e só um teste as comparava, e não em todas as chaves (ALE-494). Montar
// aqui faz do embutido a única fonte. A função devolve BYTES, e não os tipos do
// motor, porque `catalog` e `engine` não se conhecem — quem junta os dois é o
// `book.EngineCatalogs`.
//
//	catalogs, err := engine.PrimeEngineCatalogs(catalog.EnginePayload())
func EnginePayload() []byte {
	payloadOnce.Do(func() {
		payloadBytes, payloadErr = assembleEnginePayload()
	})
	if payloadErr != nil {
		// Recurso embutido que não lê é binário quebrado, e não há ficha certa
		// a servir a partir dele.
		panic(payloadErr)
	}
	return payloadBytes
}

var (
	payloadOnce  sync.Once
	payloadBytes []byte
	payloadErr   error
)

// enginePayloadKeys liga cada chave da entrada do motor ao recurso embutido
// que ela é. `races` é `race-defs` (as habilidades) e `racas` é `races` (a
// tabela de atributo por raça): os nomes cruzados vêm do despejo que existia e são a forma
// que o motor desserializa.
var enginePayloadKeys = map[string]string{
	"items":         "items",
	"races":         "race-defs",
	"origins":       "origins",
	"classPowers":   "class-powers",
	"generalPowers": "general-powers",
	"racas":         "races",
}

func assembleEnginePayload() ([]byte, error) {
	out := make(map[string]json.RawMessage, len(enginePayloadKeys)+1)
	for key, resource := range enginePayloadKeys {
		raw, err := resourceJSON(resource)
		if err != nil {
			return nil, fmt.Errorf("catalog.EnginePayload: recurso %q (chave %q): %w", resource, key, err)
		}
		out[key] = raw
	}
	favored, err := favoredWeaponsPayload()
	if err != nil {
		return nil, fmt.Errorf("catalog.EnginePayload: %w", err)
	}
	out["favoredWeapons"] = favored
	return json.Marshal(out)
}

// favoredWeaponsPayload é a arma preferida de cada divindade, pelo id do item (`favoredWeapons`).
func favoredWeaponsPayload() (json.RawMessage, error) {
	gods, err := resourceJSON("gods")
	if err != nil {
		return nil, fmt.Errorf("recurso \"gods\": %w", err)
	}
	items, err := resourceJSON("items")
	if err != nil {
		return nil, fmt.Errorf("recurso \"items\": %w", err)
	}
	byGod, err := favoredWeapons(gods, items)
	if err != nil {
		return nil, err
	}
	return json.Marshal(byGod)
}
