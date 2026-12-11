// Package web guarda o REGISTRO DE APARÊNCIA: os endereços que o spec de aparência do e2e abre e mede.
//
// O registro é um JSON, e não código, porque dois lados o leem: o e2e (`support/measured-scenes.ts`) e
// os testes de Go. Este pacote é o leitor dos de Go — o guarda que cobra uma visita por cena, na
// `convention`, e a gramática do teclado, no `serve/api` —, para que um campo novo do registro mude um
// lugar só. Nenhum código de produção o importa, então o binário não embute o arquivo.
package web

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed appearance_scenes.json
var appearanceScenesJSON []byte

// AppearanceScene é uma cena do registro. As visitas são PLURAL porque uma cena desenha telas diferentes
// e, em duas delas, para PAPÉIS diferentes: na Mesa, o mestre e o jogador recebem metades distintas do
// mesmo endereço, e medir só uma é medir metade.
type AppearanceScene struct {
	Visits []AppearanceVisit `json:"visits"`
}

// AppearanceVisit é um endereço aberto por um papel.
type AppearanceVisit struct {
	Address string `json:"address"`
	// Session é quem entra: `gm`, `player` ou `none`, que é a porta, aberta sem sessão.
	Session string `json:"session"`
	// ColorScheme mede a visita num modo: vazio é o claro, e `dark` é o escuro.
	ColorScheme string `json:"colorScheme,omitempty"`
	// GeometryMeasuredBy é o endereço da visita irmã que mede esta mesma geometria no celular, quando
	// esta só troca a COR (o modo escuro, o tom do selo). A visita roda só no desktop.
	GeometryMeasuredBy string `json:"geometryMeasuredBy,omitempty"`
}

// AppearanceScenes lê o registro, recusando campo que ele não conhece: um nome trocado no JSON seria
// ignorado em silêncio pelo e2e, e a visita mediria outra coisa sem ninguém saber.
//
//	scenes, err := web.AppearanceScenes()
func AppearanceScenes() (map[string]AppearanceScene, error) {
	decoder := json.NewDecoder(bytes.NewReader(appearanceScenesJSON))
	decoder.DisallowUnknownFields()
	var scenes map[string]AppearanceScene
	if err := decoder.Decode(&scenes); err != nil {
		return nil, fmt.Errorf("o registro appearance_scenes.json não tem a forma "+
			"{cena: {visits: [{address, session, colorScheme?, geometryMeasuredBy?}]}}: %w", err)
	}
	return scenes, nil
}
