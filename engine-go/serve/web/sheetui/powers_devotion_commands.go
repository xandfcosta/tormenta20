package sheetui

import (
	"net/http"

	"t20engine/infra/db/sqlcgen"
)

// OS GESTOS DA DEVOÇÃO, no passo do Escolher: o deus da ficha e os poderes concedidos. A regra deles é a
// da devoção (p96), e não a dos poderes da classe, e por isso eles moram fora do powers_commands.go.

// noDevotion é o valor do gesto de ficar sem deus.
const noDevotion = "nenhum"

// pickDevotion grava o deus da ficha, que é a fonte única da devoção, e tira os poderes que ele não concede, por
// decisão do dono (`sheet.Decision.PickDevotion`). O passo avisa disso antes de chegar aqui.
func pickDevotion(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	god := pathParam(r, "deus")
	if god == noDevotion {
		god = ""
	}
	return s.commands.PickDevotion(r.Context(), s.caller(r), row.ID, god)
}

// pickGrantedPower marca ou desmarca um poder concedido (`sheet.Decision.PickGrantedPower`).
func pickGrantedPower(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.PickGrantedPower(r.Context(), s.caller(r), row.ID, pathParam(r, "poder"))
}
