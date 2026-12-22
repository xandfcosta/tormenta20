package sheetui

import (
	"net/http"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// keepsChosenExpertises recusa o gesto que tiraria a ficha de uma escolha que nomeia perícia, pela regra do
// `sheet.KeepsChosenExpertises`. Passa por aqui o gesto que ainda decide na tela e mexe no N ou no treino: o
// atributo de raça. O item que se veste, guarda ou tira é do `sheet.Decision`, que confere o mesmo.
func (s Scene) keepsChosenExpertises(r *http.Request, row sqlcgen.Character, change func(*sheet.CharacterDTO)) error {
	dto, err := s.deps.LoadRebuilt(r.Context(), row)
	if err != nil {
		return err
	}
	return sheet.KeepsChosenExpertises(dto, change)
}
