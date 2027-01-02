package master

import (
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// O que a cena escreve nos sinais volta igual no pedido seguinte: um campo que só fosse escrito, ou só lido, voltaria ao
// valor da cena nova no meio da mesa.
func TestWhatTheImprovSceneWritesComesBackInTheNextRequest(t *testing.T) {
	sent := improvView{
		Rolls: tableRolls{}, Reward: []roll{{Roll: 3, Text: "Um aliado", Detail: "Recompensa"}}, SearchSuccesses: 0,
		TravelSpeed: 4.5, TravelDistance: 12.25, DifficultTerrain: true, BadWeather: true, ForcedMarch: true, Rooms: 9, Weather: "neve", TemperatureTests: 3,
	}
	for _, table := range improvTables {
		sent.Rolls[table.Signal] = []roll{{Roll: 7, Text: table.Title}}
	}
	request := httptest.NewRequest("POST", "/mestre/improviso", strings.NewReader(improvSignals(sent)))
	if got := improvFromRequest(request); !reflect.DeepEqual(got, sent) {
		t.Errorf("a cena escreveu\n%+v\ne o pedido seguinte leu\n%+v", sent, got)
	}
}
